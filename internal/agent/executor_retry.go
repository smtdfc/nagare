package agent

import (
	"strings"
	"time"

	messageutils "github.com/nagare-agent/nagare/v2/internal/messageutils"
	modelprovider "github.com/nagare-agent/nagare/v2/internal/modelprovider/adapters"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
)

func (e *Executor) invokeWithRetry(inputs []message.Message) (messageutils.MessageChannel, error) {
	var lastErr error
	for attempt := 0; attempt < maxInvokeAttempts; attempt++ {
		stream, err := e.adapter.Invoke(e.ctx, inputs, &modelprovider.InvokeConfig{
			Model:           e.config.Model,
			Tools:           e.collectTools(),
			MaxOutputTokens: e.config.MaxOutputTokens,
		})
		if err == nil {
			return stream, nil
		}
		lastErr = err
		if attempt == maxInvokeAttempts-1 || !isRetryableInvokeError(err) {
			break
		}
		backoff := time.Duration(1<<attempt) * time.Second
		e.logger.Warn("provider invoke failed, retrying", "error", err, "attempt", attempt+1, "backoff", backoff)
		select {
		case <-e.ctx.Done():
			return nil, e.ctx.Err()
		case <-time.After(backoff):
		}
	}
	return nil, lastErr
}

func isRetryableInvokeError(err error) bool {
	if err == nil {
		return false
	}
	message := strings.ToLower(err.Error())
	for _, marker := range []string{
		"429", "500", "502", "503", "504",
		"timeout", "timed out", "connection", "temporarily unavailable",
		"eof", "reset by peer", "tls handshake",
	} {
		if strings.Contains(message, marker) {
			return true
		}
	}
	return false
}

func isToolCallParseFailure(message string) bool {
	lowered := strings.ToLower(message)
	return strings.Contains(lowered, "tool_use_failed") ||
		strings.Contains(lowered, "parse tool call arguments")
}
