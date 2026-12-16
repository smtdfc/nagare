package conversation

import (
	"context"
	"strings"

	"github.com/smtdfc/nagare/core/agent"
	"github.com/smtdfc/nagare/core/cronjob"
	"github.com/smtdfc/nagare/core/datastore/database/repositories"
	"github.com/smtdfc/nagare/core/domains"
	apperrors "github.com/smtdfc/nagare/core/errors"
	"github.com/smtdfc/nagare/core/eventbus"
	"github.com/smtdfc/nagare/core/execution"
	"github.com/smtdfc/nagare/core/hil"
	"github.com/smtdfc/nagare/core/memory"
	"github.com/smtdfc/nagare/core/modelprovider"
	"github.com/smtdfc/nagare/core/notification"
	"github.com/smtdfc/nagare/core/prompt"
	"github.com/smtdfc/nagare/core/queues"
	"github.com/smtdfc/nagare/core/tool"

	"github.com/smtdfc/nagare/pkgs/logger"
	"github.com/smtdfc/nagare/pkgs/message"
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
	agentPool          *agent.Pool

	conversationMessageQueue queues.ConversationMessageQueue
	pluginMessageQueue       queues.PluginMessageQueue
}

func (w *Worker) handleSendConversationEvent(ctx context.Context, _ string, data *eventbus.SendConversationMessage) {
	pluginID := ""

	emit := func(chunk message.Message) {
		chunk.SetInvokeID(data.InvokeID)
		err := w.conversationMessageQueue.Push(ctx, queues.ConversationMessageChunk{
			InvokeID:  data.InvokeID,
			SessionID: data.SessionID,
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

	fail := func(err error) {
		w.logger.Error("error", "err", err, "invoke_id", data.InvokeID)
		w.notifier.Notify(ctx, &domains.Notification{
			Type:      "conversation.failed",
			Title:     "Conversation failed",
			Body:      err.Error(),
			Level:     domains.NotificationLevelError,
			SessionID: data.SessionID,
		})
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
	existingCount := len(state.CurrentMessage)
	a = a.WithState(state)

	invocation, err := w.invocationRegistry.Start(ctx, data.InvokeID, data.SessionID)
	if err != nil {
		fail(apperrors.ErrStartInvocationFailed)
		return
	}
	defer w.invocationRegistry.FinishInvocation(invocation)

	toolCtx := hil.WithManager(invocation.Context, w.hil, data.SessionID, data.InvokeID)
	executeCtx := execution.NewContext(toolCtx).
		WithToolManager(w.toolMgr).
		WithHIL(w.hil).
		WithCronJobManager(w.cronJobMgr).
		WithCronJobNotifier(w.cronJobNotifier).
		WithMemoryManager(w.memoryMgr).
		WithSession(data.SessionID, data.InvokeID)
	for _, input := range data.Message {
		input.SetInvokeID(data.InvokeID)
		emit(input)
	}

	systemPrompt, err := w.buildSystemPrompt(ctx)
	if err != nil {
		fail(err)
		return
	}

	output, err := a.Invoke(executeCtx, adapter, data.Message, &agent.InvokeConfig{
		Model:        conversation.Session.CurrentModel,
		SystemPrompt: systemPrompt,
	})
	if err != nil {
		fail(err)
		return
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
			Type:      "conversation.failed",
			Title:     "Conversation failed",
			Body:      failureMessage,
			Level:     domains.NotificationLevelError,
			SessionID: data.SessionID,
		})
	}

	w.recordTokenUsage(ctx, collectDomainUsage(
		a.State.CaptureUsage(), data.SessionID, data.InvokeID,
		conversation.Session.CurrentProviderID, domains.TokenUsageKindChat,
	))

	allMessages := a.State.Capture()
	var newMessages []message.Message
	if existingCount < len(allMessages) {
		newMessages = allMessages[existingCount:]
	}
	if err := w.conversationMgr.AddBatchMessages(ctx, data.SessionID, newMessages); err != nil {
		fail(err)
		return
	}
}

func toDomainTokenUsage(msg *message.TokenUsageMessage, sessionID, invokeID, providerID, kind string) *domains.TokenUsage {
	if sessionID == "" {
		sessionID = msg.SessionID
	}
	if invokeID == "" {
		invokeID = msg.InvokeID
	}

	return &domains.TokenUsage{
		SessionID:        sessionID,
		InvokeID:         invokeID,
		ProviderID:       providerID,
		Model:            msg.Usage.Model,
		Kind:             kind,
		Status:           msg.Usage.Status,
		InputTokens:      msg.Usage.InputTokens,
		CachedTokens:     msg.Usage.CachedTokens,
		CacheWriteTokens: msg.Usage.CacheWriteTokens,
		OutputTokens:     msg.Usage.OutputTokens,
		ReasoningTokens:  msg.Usage.ReasoningTokens,
		TotalTokens:      msg.Usage.TotalTokens,
	}
}

func collectDomainUsage(messages []*message.TokenUsageMessage, sessionID, invokeID, providerID, kind string) []*domains.TokenUsage {
	usages := make([]*domains.TokenUsage, 0, len(messages))
	for _, msg := range messages {
		usages = append(usages, toDomainTokenUsage(msg, sessionID, invokeID, providerID, kind))
	}

	return usages
}

func (w *Worker) recordTokenUsage(ctx context.Context, usages []*domains.TokenUsage) {
	if w.tokenUsageRepo == nil || len(usages) == 0 {
		return
	}

	if err := w.tokenUsageRepo.CreateBatch(ctx, usages); err != nil {
		w.logger.Warn("record token usage failed", "err", err)
	}
}

func (w *Worker) buildSystemPrompt(_ context.Context) (string, error) {
	categories := w.toolMgr.GetRegistry().AvailableCategories()
	return prompt.BuildSystemPrompt(formatPromptCategories(categories))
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

func (w *Worker) Do() {
	_, err := w.eventBus.Subscribe(eventbus.SendConversationMessageEvent, func(payload any) {
		envelope, ok := payload.(eventbus.Payload)
		if !ok {
			w.logger.Error("invalid send-conversation payload", "type", payload)
			return
		}

		data, err := eventbus.DecodePayload[eventbus.SendConversationMessage](envelope)
		if err != nil {
			w.logger.Error("decode send-conversation payload failed", "err", err)
			return
		}

		go w.handleSendConversationEvent(context.Background(), "", &data)
	})
	if err != nil {
		w.logger.Error("subscribe failed", "err", err)
		return
	}

	w.logger.Info("subscribed", "event", eventbus.SendConversationMessageEvent)

	_, err = w.eventBus.Subscribe(eventbus.CompactConversationEvent, func(payload any) {
		envelope, ok := payload.(eventbus.Payload)
		if !ok {
			w.logger.Error("invalid compact-conversation payload", "type", payload)
			return
		}

		data, err := eventbus.DecodePayload[eventbus.CompactConversation](envelope)
		if err != nil {
			w.logger.Error("decode compact-conversation payload failed", "err", err)
			return
		}

		go w.handleCompactConversationEvent(context.Background(), &data)
	})
	if err != nil {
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
	}
}
