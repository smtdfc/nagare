package host

import (
	"context"
	"log/slog"
	"strings"
	"sync"

	"github.com/google/uuid"
	"github.com/nagare-agent/nagare/v2/internal/conversation"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/nagare-agent/nagare/v2/internal/eventbus"
	"github.com/nagare-agent/nagare/v2/internal/hil"
	"github.com/nagare-agent/nagare/v2/internal/modelprovider"
	"github.com/nagare-agent/nagare/v2/internal/notification"
	pluginManager "github.com/nagare-agent/nagare/v2/internal/plugin/manager"
	"github.com/nagare-agent/nagare/v2/internal/plugin/resource"
	"github.com/nagare-agent/nagare/v2/internal/queues"
	ipcContract "github.com/nagare-agent/nagare/v2/internal/transport/ipc/contract"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	contracts "github.com/nagare-agent/nagare/v2/pkgs/plugin/contracts"
)

type PluginHost struct {
	pluginMgr        *pluginManager.PluginManager
	resourceMgr      *resource.Manager
	sessionMgr       *conversation.SessionManager
	modelProviderMgr *modelprovider.Manager
	approvalMgr      *hil.Manager
	eventBus         *eventbus.EventBus
	pluginQueue      queues.PluginMessageQueue
	notifier         *notification.Manager
	logger           *slog.Logger

	mu            sync.RWMutex
	connections   map[string]*pluginConnection
	chatListeners map[string]*pluginConnection
	subscriptions []*eventbus.Subscription
	chunkCancel   context.CancelFunc
}

func (h *PluginHost) Start() {
	h.subscribeToolCalls()
	h.subscribeConfigUpdates()

	ctx, cancel := context.WithCancel(context.Background())
	h.chunkCancel = cancel
	go h.consumePluginChunks(ctx)
}

func (h *PluginHost) Close() {
	for _, subscription := range h.subscriptions {
		subscription.Unsubscribe()
	}
	h.subscriptions = nil

	if h.chunkCancel != nil {
		h.chunkCancel()
	}
}

func (h *PluginHost) HandleEvent(connection ipcContract.Connection, event ipcContract.Event) bool {
	if !strings.HasPrefix(event.Name, "plugin:") {
		return false
	}

	switch contracts.Event(event.Name) {
	case contracts.HandshakeEvent:
		h.handleHandshake(connection, event)
	case contracts.RegisterPluginToolEvent:
		go h.handleRegisterPluginTool(connection, event)
	case contracts.RegisterToolCategoriesEvent:
		go h.handleRegisterToolCategories(connection, event)
	case contracts.InjectSystemPromptEvent:
		go h.handleInjectSystemPrompt(connection, event)
	case contracts.ClearSystemPromptEvent:
		go h.handleClearSystemPrompt(connection, event)
	case contracts.PluginToolCallResultEvent:
		h.handlePluginToolCallResult(connection, event)
	case contracts.GetModelProvidersEvent:
		h.handleGetModelProviders(connection, event)
	case contracts.PrepareChatChannelEvent:
		go h.handlePrepareChatChannel(connection, event)
	case contracts.RegisterChatListenerEvent:
		go h.handleRegisterChatListener(connection, event)
	case contracts.SendChatMessageEvent:
		go h.handleSendChatMessage(connection, event)
	case contracts.ResetChatChannelEvent:
		go h.handleResetChatChannel(connection, event)
	case contracts.SubmitToolApprovalEvent:
		go h.handleSubmitToolApproval(connection, event)
	case contracts.SendNotificationEvent:
		go h.handleSendNotification(connection, event)
	default:
		h.logger.Warn("unknown plugin event", "event", event.Name, "connection_id", connection.ID)
	}

	return true
}

func (h *PluginHost) HandleDisconnect(connection ipcContract.Connection) {
	h.handleDisconnect(connection)
}

func (h *PluginHost) handleDisconnect(connection ipcContract.Connection) {
	h.mu.Lock()
	var removed *pluginConnection
	for pluginID, pluginConn := range h.connections {
		if pluginConn.connection == connection {
			removed = pluginConn
			delete(h.connections, pluginID)
			break
		}
	}
	if removed != nil {
		for sessionID, listener := range h.chatListeners {
			if listener == removed {
				delete(h.chatListeners, sessionID)
			}
		}
	}
	h.mu.Unlock()

	if removed == nil {
		return
	}

	h.resourceMgr.Release(removed.pluginID)
	h.logger.Info("plugin disconnected", "plugin_id", removed.pluginID, "package_name", removed.packageName)
}

func (h *PluginHost) pluginConnection(pluginID string) *pluginConnection {
	h.mu.RLock()
	defer h.mu.RUnlock()

	return h.connections[pluginID]
}

func (h *PluginHost) subscribeToolCalls() {
	subscription, err := h.eventBus.Subscribe(eventbus.PluginToolCallEvent, func(payload any) {
		call, ok := payload.(eventbus.PluginToolCallEventPayload)
		if !ok {
			return
		}

		connection := h.pluginConnection(call.PluginID)
		if connection == nil {
			h.publishToolResult(call.RequestID, "", "plugin is not connected")
			return
		}

		err := send(connection.connection, contracts.PluginToolCallEvent, contracts.PluginToolCallEventPayload{
			Name: call.Name,
			Args: call.Args,
		}, call.RequestID)
		if err != nil {
			h.publishToolResult(call.RequestID, "", err.Error())
		}
	})
	if err != nil {
		h.logger.Error("subscribe plugin tool calls failed", "err", err)
		return
	}

	h.subscriptions = append(h.subscriptions, subscription)
}

func (h *PluginHost) subscribeConfigUpdates() {
	subscription, err := h.eventBus.Subscribe(eventbus.PluginConfigUpdatedEvent, func(payload any) {
		update, ok := payload.(eventbus.PluginConfigUpdatedEventPayload)
		if !ok {
			return
		}

		connection := h.pluginConnection(update.PluginID)
		if connection == nil || !connection.hasScope(domains.SettingsFeature.ToString()) {
			return
		}

		err := send(connection.connection, contracts.ConfigUpdatedEvent, contracts.ConfigUpdatedEventPayload{
			Version:           update.Version,
			ChangedKeys:       update.ChangedKeys,
			DeletedSecretKeys: update.DeletedSecretKeys,
			RestartRequired:   update.RestartRequired,
		}, uuid.NewString())
		if err != nil {
			h.logger.Warn("send plugin config updated failed", "plugin_id", update.PluginID, "err", err)
		}
	})
	if err != nil {
		h.logger.Error("subscribe plugin config updates failed", "err", err)
		return
	}

	h.subscriptions = append(h.subscriptions, subscription)
}

func (h *PluginHost) publishToolResult(requestID, result, failure string) {
	_ = h.eventBus.Publish(eventbus.PluginToolCallResultEvent, eventbus.PluginToolCallResultEventPayload{
		RequestID: requestID,
		Result:    result,
		Error:     failure,
	})
}

func (h *PluginHost) consumePluginChunks(ctx context.Context) {
	h.pluginQueue.Consume(ctx, func(chunk queues.PluginConversationChunk) {
		connection := h.chatConnection(chunk.PluginID, chunk.SessionID)
		if connection == nil {
			return
		}

		messageJSON, err := marshalMessage(chunk.Chunk)
		if err != nil {
			return
		}

		_ = send(connection.connection, contracts.ReceivedChatMessageEvent, contracts.ReceivedChatMessageEventPayload{
			ChannelID: chunk.ChannelID,
			Message:   messageJSON,
		}, chunk.InvokeID)
	})
}

func (h *PluginHost) chatConnection(pluginID, sessionID string) *pluginConnection {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if pluginID != "" {
		if connection := h.connections[pluginID]; connection != nil {
			return connection
		}
	}

	return h.chatListeners[sessionID]
}

func (h *PluginHost) newInvokeID() string {
	return uuid.NewString()
}

// @Injectable
func NewPluginHost(
	pluginMgr *pluginManager.PluginManager,
	resourceMgr *resource.Manager,
	sessionMgr *conversation.SessionManager,
	modelProviderMgr *modelprovider.Manager,
	approvalMgr *hil.Manager,
	eventBus *eventbus.EventBus,
	pluginQueue queues.PluginMessageQueue,
	logger *logger.Logger,
	notifier *notification.Manager,
) *PluginHost {
	return &PluginHost{
		pluginMgr:        pluginMgr,
		resourceMgr:      resourceMgr,
		sessionMgr:       sessionMgr,
		modelProviderMgr: modelProviderMgr,
		approvalMgr:      approvalMgr,
		eventBus:         eventBus,
		pluginQueue:      pluginQueue,
		notifier:         notifier,
		logger:           logger.With("module", "plugin-host"),
		connections:      map[string]*pluginConnection{},
		chatListeners:    map[string]*pluginConnection{},
	}
}
