package conversation

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/smtdfc/nagare/core/domains"
	apperrors "github.com/smtdfc/nagare/core/errors"
	"github.com/smtdfc/nagare/core/eventbus"
	"github.com/smtdfc/nagare/core/modelprovider/adapters"
	"github.com/smtdfc/nagare/core/prompt"
	"github.com/smtdfc/nagare/core/queues"
	"github.com/smtdfc/nagare/pkgs/message"
)

const compactKeepRecentMessages = 10

const summaryPrefix = message.ConversationSummaryPrefix

func (w *Worker) handleCompactConversationEvent(ctx context.Context, data *eventbus.CompactConversation) {
	channelID := ""

	emit := func(chunk message.Message) {
		chunk.SetInvokeID(data.InvokeID)
		err := w.conversationMessageQueue.Push(ctx, queues.ConversationMessageChunk{
			InvokeID:  data.InvokeID,
			SessionID: data.SessionID,
			Chunk:     chunk,
		})
		if err != nil {
			w.logger.Warn("queue compaction chunk failed", "err", err, "invoke_id", data.InvokeID)
		}

		err = w.pluginMessageQueue.Push(ctx, queues.PluginConversationChunk{
			InvokeID:  data.InvokeID,
			SessionID: data.SessionID,
			ChannelID: channelID,
			Role:      eventbus.ConversationRoleUser,
			Chunk:     chunk,
		})
		if err != nil {
			w.logger.Warn("queue plugin compaction chunk failed", "err", err, "invoke_id", data.InvokeID)
		}
	}

	fail := func(err error) {
		w.logger.Error("compact conversation failed", "err", err, "invoke_id", data.InvokeID)
		w.notifier.Notify(ctx, &domains.Notification{
			Type:      "conversation.compact_failed",
			Title:     "Compaction failed",
			Body:      err.Error(),
			Level:     domains.NotificationLevelError,
			SessionID: data.SessionID,
		})
		emit(message.NewAgentInvocationErrorMessage(err.Error()))
	}

	invocation, err := w.invocationRegistry.Start(ctx, data.InvokeID, data.SessionID)
	if err != nil {
		fail(apperrors.ErrStartInvocationFailed)
		return
	}
	defer w.invocationRegistry.FinishInvocation(invocation)
	runCtx := invocation.Context
	start := time.Now()

	emit(message.NewAgentStartedMessage())

	session, messages, err := w.sessionMgr.getSessionWithAllMessages(runCtx, data.SessionID, domains.UserSession)
	if err != nil {
		fail(err)
		return
	}
	if len(messages) <= compactKeepRecentMessages {
		fail(apperrors.ErrNothingToCompact)
		return
	}
	compacted := messages[:len(messages)-compactKeepRecentMessages]

	if channel, err := w.sessionMgr.GetChannelBySessionID(runCtx, data.SessionID); err == nil && channel != nil {
		channelID = channel.ExternalID
	}

	providerID, model := session.CurrentProviderID, session.CurrentModel
	if w.sessionMgr.settingMgr != nil {
		convSettings, err := w.sessionMgr.settingMgr.GetConversationSetting(runCtx)
		if err != nil {
			fail(fmt.Errorf("%s: %w", apperrors.ErrCompactConversationFailed.Error(), err))
			return
		}
		if convSettings.SummaryModelProvider != "" && convSettings.SummaryModel != "" {
			providerID, model = convSettings.SummaryModelProvider, convSettings.SummaryModel
		}
	}
	if providerID == "" {
		fail(apperrors.ErrChatModelProviderNotSet)
		return
	}
	if model == "" {
		fail(apperrors.ErrChatModelNotSet)
		return
	}

	adapter, err := w.modelProviderMgr.GetAdapter(runCtx, providerID)
	if err != nil {
		fail(err)
		return
	}
	if adapter == nil {
		fail(apperrors.ErrGetAdapterFailed)
		return
	}

	instruction, err := prompt.BuildCompactionPrompt()
	if err != nil {
		fail(fmt.Errorf("%s: %w", apperrors.ErrCompactConversationFailed.Error(), err))
		return
	}

	inputs := make([]message.Message, 0, len(compacted)+1)
	inputs = append(inputs, message.NewTextMessage(instruction, message.System))
	for _, msg := range compacted {
		switch m := msg.(type) {
		case *message.TextMessage:
			if strings.TrimSpace(m.Content) != "" {
				inputs = append(inputs, msg)
			}
		case *message.CronJobTriggerMessage:
			if strings.TrimSpace(m.Prompt) != "" {
				inputs = append(inputs, msg)
			}
		case *message.ToolCallMessage, *message.ToolCallResultMessage:
			inputs = append(inputs, msg)
		}
	}

	stream, err := adapter.Invoke(runCtx, inputs, &adapters.InvokeConfig{Model: model})
	if err != nil {
		fail(fmt.Errorf("%s: %w", apperrors.ErrCompactConversationFailed.Error(), err))
		return
	}

	var summaryBuilder strings.Builder
	var usageMessages []*message.TokenUsageMessage
	for chunk := range stream {
		switch v := chunk.(type) {
		case *message.TextMessage:
			summaryBuilder.WriteString(v.Content)
		case *message.TokenUsageMessage:
			usageMessages = append(usageMessages, v)
		case *message.ResponseFailedMessage:
			w.recordTokenUsage(runCtx, collectDomainUsage(usageMessages, data.SessionID, data.InvokeID, providerID, domains.TokenUsageKindCompaction))
			fail(fmt.Errorf("%s: %s", apperrors.ErrCompactConversationFailed.Error(), v.Error))
			return
		}
		if runCtx.Err() != nil {
			return
		}
	}
	if runCtx.Err() != nil {
		return
	}

	w.recordTokenUsage(runCtx, collectDomainUsage(usageMessages, data.SessionID, data.InvokeID, providerID, domains.TokenUsageKindCompaction))

	summaryText := strings.TrimSpace(summaryBuilder.String())
	if summaryText == "" {
		fail(fmt.Errorf("%s: %s", apperrors.ErrCompactConversationFailed.Error(), "provider returned an empty summary"))
		return
	}

	summary := message.NewTextMessage(summaryPrefix+"\n\n"+summaryText, message.System)

	// Tool promotions are session capability state, not conversation
	// content; keeping them live preserves the discovered tool set.
	ids := make([]string, 0, len(compacted))
	for _, msg := range compacted {
		if _, isPromote := msg.(*message.ToolPromoteMessage); isPromote {
			continue
		}
		ids = append(ids, msg.GetID())
	}

	if err := w.sessionMgr.messageRepo.CreateBatch(runCtx, data.SessionID, []message.Message{summary}); err != nil {
		fail(fmt.Errorf("%s: %w", apperrors.ErrCompactConversationFailed.Error(), err))
		return
	}
	if err := w.sessionMgr.messageRepo.ArchiveByIDs(runCtx, ids); err != nil {
		fail(fmt.Errorf("%s: %w", apperrors.ErrCompactConversationFailed.Error(), err))
		return
	}

	w.notifier.Notify(ctx, &domains.Notification{
		Type:      "conversation.compacted",
		Title:     "Conversation compacted",
		Body:      "Older messages were archived and remain searchable.",
		Level:     domains.NotificationLevelSuccess,
		SessionID: data.SessionID,
	})

	emit(message.NewAgentEndedMessage(true, time.Since(start).Seconds(), ""))
}
