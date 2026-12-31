package conversation

import (
	"context"
	"errors"
	"strings"
	"sync"

	"github.com/nagare-agent/nagare/v2/internal/agent"
	"github.com/nagare-agent/nagare/v2/internal/cronjob"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/eventbus"
	"github.com/nagare-agent/nagare/v2/internal/execution"
	"github.com/nagare-agent/nagare/v2/internal/hil"
	"github.com/nagare-agent/nagare/v2/internal/memory"
	"github.com/nagare-agent/nagare/v2/internal/modelprovider"
	"github.com/nagare-agent/nagare/v2/internal/notification"
	"github.com/nagare-agent/nagare/v2/internal/prompt"
	"github.com/nagare-agent/nagare/v2/internal/queues"
	"github.com/nagare-agent/nagare/v2/internal/resource"
	"github.com/nagare-agent/nagare/v2/internal/tool"

	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
)

type Worker struct {
	logger             *logger.Logger
	eventBus           *eventbus.EventBus
	invocationRegistry *InvocationRegistry
	modelProviderMgr   *modelprovider.Manager
	sessionMgr         *SessionManager
	conversationMgr    *ConversationManager
	toolMgr            *tool.Manager
	hil                *hil.Manager
	cronJobMgr         *cronjob.Manager
	cronJobNotifier    *cronjob.Notifier
	tokenUsageRepo     *repositories.TokenUsageRepository
	memoryMgr          *memory.Manager
	notifier           *notification.Manager
	resourceMgr        *resource.Manager
	agentPool          *agent.Pool

	conversationMessageQueue queues.ConversationMessageQueue
	pluginMessageQueue       queues.PluginMessageQueue
}

func (w *Worker) handleSendConversationEvent(ctx context.Context, _ string, data *eventbus.SendConversationMessage) {
	pluginID := ""

	var seqCounter int64
	var seqMu sync.Mutex
	seqByID := make(map[string]int64)
	seqOf := func(id string) int64 {
		seqMu.Lock()
		defer seqMu.Unlock()
		return seqByID[id]
	}

	emit := func(chunk message.Message) {
		chunk.SetInvokeID(data.InvokeID)
		err := w.conversationMessageQueue.Push(ctx, queues.ConversationMessageChunk{
			InvokeID:  data.InvokeID,
			SessionID: data.SessionID,
			Seq:       seqOf(chunk.GetID()),
			Role:      data.Role,
			Chunk:     chunk,
		})
		if err != nil {
			w.logger.Warn("queue conversation chunk failed", "err", err, "invoke_id", data.InvokeID)
		}

		err = w.pluginMessageQueue.Push(ctx, queues.PluginConversationChunk{
			InvokeID:  data.InvokeID,
			SessionID: data.SessionID,
			ChannelID: data.ChannelID,
			PluginID:  pluginID,
			Role:      data.Role,
			Chunk:     chunk,
		})
		if err != nil {
			w.logger.Warn("queue plugin chunk failed", "err", err, "invoke_id", data.InvokeID)
		}
	}

	terminalStatus := domains.InvocationStatusSucceeded
	terminalError := ""

	fail := func(err error) {
		w.logger.Error("error", "err", err, "invoke_id", data.InvokeID)
		terminalStatus = domains.InvocationStatusFailed
		terminalError = err.Error()
		emit(message.NewAgentInvocationErrorMessage(err.Error()))
	}

	a, err := w.agentPool.Acquire(ctx)
	if err != nil {
		fail(err)
		return
	}
	defer w.agentPool.Release(a)

	conversation, err := w.sessionMgr.prepareConversation(ctx, data.SessionID)
	if err != nil {
		fail(err)
		return
	}
	pluginID = conversation.Session.PluginID

	if channel, err := w.sessionMgr.GetChannelBySessionID(ctx, data.SessionID); err == nil && channel != nil {
		data.ChannelID = channel.ExternalID
	} else if err != nil && !errors.Is(err, apperrors.ErrChannelNotFound) {
		w.logger.Warn("load channel for conversation failed", "err", err, "session_id", data.SessionID, "invoke_id", data.InvokeID)
	}

	if conversation.Session.CurrentProviderID == "" {
		fail(apperrors.ErrChatModelProviderNotSet)
		return
	}

	if conversation.Session.CurrentModel == "" {
		fail(apperrors.ErrChatModelNotSet)
		return
	}

	adapter, err := w.modelProviderMgr.GetAdapter(ctx, conversation.Session.CurrentProviderID)
	if err != nil {
		fail(err)
		return
	}

	state := agent.NewState()
	state.CurrentMessage = append(state.CurrentMessage, conversation.Messages...)
	a = a.WithState(state)

	kind := domains.InvocationKindChat
	for _, input := range data.Message {
		if _, isCron := input.(*message.CronJobTriggerMessage); isCron {
			kind = domains.InvocationKindCron
			break
		}
	}

	invocation, err := w.invocationRegistry.Start(ctx, InvocationSpec{
		ID:         data.InvokeID,
		SessionID:  data.SessionID,
		Kind:       kind,
		Model:      conversation.Session.CurrentModel,
		ProviderID: conversation.Session.CurrentProviderID,
	})
	if err != nil {
		fail(apperrors.ErrStartInvocationFailed)
		return
	}
	defer func() {
		w.invocationRegistry.Complete(invocation, terminalStatus, terminalError)
	}()

	state.AppendHook = func(msg message.Message) {
		seqMu.Lock()
		seqCounter++
		seq := seqCounter
		seqMu.Unlock()
		msg.SetInvokeID(data.InvokeID)
		if err := w.sessionMgr.messageRepo.AppendMessage(ctx, data.SessionID, data.InvokeID, seq, msg); err != nil {
			w.logger.Warn("persist invocation message failed", "err", err, "invoke_id", data.InvokeID, "seq", seq)
			return
		}
		seqMu.Lock()
		seqByID[msg.GetID()] = seq
		seqMu.Unlock()
	}

	toolCtx := hil.WithManager(invocation.Context, w.hil, data.SessionID, data.InvokeID)
	executeCtx := execution.NewContext(toolCtx).
		WithToolManager(w.toolMgr).
		WithHIL(w.hil).
		WithCronJobManager(w.cronJobMgr).
		WithCronJobNotifier(w.cronJobNotifier).
		WithMemoryManager(w.memoryMgr).
		WithResourceManager(w.resourceMgr).
		WithSession(data.SessionID, data.InvokeID)
	for _, input := range data.Message {
		input.SetInvokeID(data.InvokeID)
	}

	enableToolPromotion := w.agentPool != nil && w.agentPool.ToolPromotionEnabled()
	systemPrompt, err := w.buildSystemPrompt(ctx, enableToolPromotion)
	if err != nil {
		fail(err)
		return
	}

	maxOutputTokens := 0
	if w.sessionMgr != nil && w.sessionMgr.settingMgr != nil {
		if convSettings, err := w.sessionMgr.settingMgr.GetConversationSetting(ctx); err != nil {
			w.logger.Warn("load conversation settings failed", "err", err, "session_id", data.SessionID, "invoke_id", data.InvokeID)
		} else if convSettings.MaxOutputToken != nil {
			maxOutputTokens = *convSettings.MaxOutputToken
		}
	}

	output, err := a.Invoke(executeCtx, adapter, data.Message, &agent.InvokeConfig{
		Model:               conversation.Session.CurrentModel,
		SystemPrompt:        systemPrompt,
		MaxOutputTokens:     maxOutputTokens,
		EnableToolPromotion: enableToolPromotion,
	})
	if err != nil {
		fail(err)
		return
	}

	for _, input := range data.Message {
		emit(input)
	}

	var failureMessage string
	for chunk := range output {
		switch v := chunk.(type) {
		case *message.AgentEndedMessage:
			if !v.IsSuccess && v.Error != "" {
				failureMessage = v.Error
			}
		case *message.ResponseFailedMessage:
			if failureMessage == "" {
				failureMessage = v.Error
			}
		}
		chunk.SetInvokeID(data.InvokeID)
		emit(chunk)
	}
	if failureMessage != "" {
		w.notifier.Notify(ctx, &domains.Notification{
			Type:   "conversation.failed",
			Title:  "Conversation failed",
			Body:   failureMessage,
			Level:  domains.NotificationLevelError,
			Sender: "Nagare",
		})
	}

	w.recordTokenUsage(ctx, collectDomainUsage(
		a.State.CaptureUsage(), data.SessionID, data.InvokeID,
		conversation.Session.CurrentProviderID, domains.TokenUsageKindChat,
	))

	switch {
	case failureMessage != "":
		terminalStatus = domains.InvocationStatusFailed
		terminalError = failureMessage
	case invocation.Context.Err() != nil:
		terminalStatus = domains.InvocationStatusCancelled
	}
}

func (w *Worker) buildSystemPrompt(_ context.Context, enableToolPromotion bool) (string, error) {
	categories := w.toolMgr.GetRegistry().AvailableCategories()
	return prompt.BuildSystemPromptWithPromotion(formatPromptCategories(categories), enableToolPromotion)
}

func formatPromptCategories(categories []string) string {
	if len(categories) == 0 {
		return "- none"
	}

	lines := make([]string, len(categories))
	for i, category := range categories {
		lines[i] = "- " + category
	}
	return strings.Join(lines, "\n")
}

func subscribeEvent[T any](w *Worker, event string, handler func(context.Context, *T)) error {
	_, err := w.eventBus.Subscribe(event, func(payload any) {
		envelope, ok := payload.(eventbus.Payload)
		if !ok {
			w.logger.Error("invalid event payload", "event", event, "type", payload)
			return
		}

		data, err := eventbus.DecodePayload[T](envelope)
		if err != nil {
			w.logger.Error("decode event payload failed", "event", event, "err", err)
			return
		}

		go handler(context.Background(), &data)
	})
	return err
}

func (w *Worker) Do() {
	if err := subscribeEvent(w, eventbus.SendConversationMessageEvent, func(ctx context.Context, data *eventbus.SendConversationMessage) {
		w.handleSendConversationEvent(ctx, "", data)
	}); err != nil {
		w.logger.Error("subscribe failed", "err", err)
		return
	}

	w.logger.Info("subscribed", "event", eventbus.SendConversationMessageEvent)

	if err := subscribeEvent(w, eventbus.CompactConversationEvent, w.handleCompactConversationEvent); err != nil {
		w.logger.Error("subscribe compact failed", "err", err)
		return
	}

	w.logger.Info("subscribed", "event", eventbus.CompactConversationEvent)
}

// @Injectable
func NewWorker(
	log *logger.Logger,
	eventBus *eventbus.EventBus,
	invocationRegistry *InvocationRegistry,
	agentPool *agent.Pool,
	modelProviderMgr *modelprovider.Manager,
	sessionMgr *SessionManager,
	conversationMgr *ConversationManager,
	conversationMessageQueue queues.ConversationMessageQueue,
	pluginMessageQueue queues.PluginMessageQueue,
	toolMgr *tool.Manager,
	hil *hil.Manager,
	cronJobMgr *cronjob.Manager,
	cronJobNotifier *cronjob.Notifier,
	tokenUsageRepo *repositories.TokenUsageRepository,
	memoryMgr *memory.Manager,
	notifier *notification.Manager,
	resourceMgr *resource.Manager,
) *Worker {
	return &Worker{
		logger:                   log,
		eventBus:                 eventBus,
		invocationRegistry:       invocationRegistry,
		agentPool:                agentPool,
		modelProviderMgr:         modelProviderMgr,
		sessionMgr:               sessionMgr,
		conversationMgr:          conversationMgr,
		conversationMessageQueue: conversationMessageQueue,
		pluginMessageQueue:       pluginMessageQueue,
		toolMgr:                  toolMgr,
		hil:                      hil,
		cronJobMgr:               cronJobMgr,
		cronJobNotifier:          cronJobNotifier,
		tokenUsageRepo:           tokenUsageRepo,
		memoryMgr:                memoryMgr,
		notifier:                 notifier,
		resourceMgr:              resourceMgr,
	}
}
