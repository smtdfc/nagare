package conversation

import (
	"context"

	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
)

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
