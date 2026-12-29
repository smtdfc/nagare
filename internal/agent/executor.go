package agent

import (
	"strings"
	"time"

	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/execution"
	messageutils "github.com/nagare-agent/nagare/v2/internal/messageutils"
	modelprovider "github.com/nagare-agent/nagare/v2/internal/modelprovider/adapters"
	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	"github.com/nagare-agent/nagare/v2/internal/tool/builtins"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
)

const (
	maxIteration        = 200
	maxInvokeAttempts   = 3
	maxToolParseRetries = 2
)

type Executor struct {
	ctx        *execution.Context
	outputChan messageutils.MessageChannel
	adapter    modelprovider.Adapter

	config           *InvokeConfig
	state            *State
	logger           *logger.Logger
	textBuilder      strings.Builder
	reasoningBuilder strings.Builder

	toolParseFailure  string
	toolParseRetries  int
	pendingCorrection string
}

func (e *Executor) flushTextMessage() {
	if e.textBuilder.Len() > 0 {
		e.state.AppendMessages([]message.Message{
			message.NewTextMessage(e.textBuilder.String(), message.Agent),
		})
		e.textBuilder.Reset()
	}
}

func (e *Executor) flushReasoningMessage() {
	if e.reasoningBuilder.Len() > 0 {
		e.state.AppendMessages([]message.Message{
			message.NewReasoningMessage(e.reasoningBuilder.String()),
		})
		e.reasoningBuilder.Reset()
	}
}

func (e *Executor) handleMessage(stream messageutils.MessageChannel) {
	defer func() {
		e.flushTextMessage()
		e.flushReasoningMessage()
	}()

	for {
		select {
		case <-e.ctx.Done():
			return

		case chunk, ok := <-stream:
			if !ok {
				return
			}

			switch v := chunk.(type) {
			case *message.TextMessage:
				e.flushReasoningMessage()
				e.textBuilder.WriteString(v.Content)
			case *message.ReasoningMessage:
				e.reasoningBuilder.WriteString(v.Content)
			case *message.ToolCallMessage:
				e.flushTextMessage()
				e.flushReasoningMessage()
				e.state.AppendMessages([]message.Message{
					chunk,
				})
				e.state.ToolCalls = append(e.state.ToolCalls, *v)
			case *message.TokenUsageMessage:
				v.InvokeID = e.ctx.GetInvokeID()
				v.SessionID = e.ctx.GetSessionID()
				e.state.UsageRecords = append(e.state.UsageRecords, pendingUsageRecord{message: v})
			case *message.ResponseFailedMessage:
				if isToolCallParseFailure(v.Error) {
					e.toolParseFailure = v.Error
					return
				}
				e.flushTextMessage()
				e.flushReasoningMessage()
			default:
				e.flushTextMessage()
				e.flushReasoningMessage()
				e.logger.Debug("message not persisted in state", "type", chunk.GetType())
			}
			select {
			case e.outputChan <- chunk:
			case <-e.ctx.Done():
				return
			}
		}
	}
}

func (e *Executor) toolPromotionEnabled() bool {
	return e.config != nil && e.config.EnableToolPromotion
}

func (e *Executor) collectTools() []base.ITool[any, any] {
	if e.ctx.ToolMgr == nil {
		return nil
	}

	var promoted []string
	if e.toolPromotionEnabled() {
		promoted = make([]string, 0)
		for _, msg := range e.state.Capture() {
			promote, ok := msg.(*message.ToolPromoteMessage)
			if !ok {
				continue
			}
			promoted = append(promoted, promote.Tools...)
		}
	}

	return e.ctx.ToolMgr.GetRegistry().GetAvailableTools(promoted)
}

func (e *Executor) startTurn() error {
	if e.state.loopCount >= maxIteration {
		return apperrors.ErrAgentLoopMaxIterations
	}

	history := e.state.Capture()
	inputs := make([]message.Message, 0, len(history)+2)
	if e.config.SystemPrompt != "" {
		inputs = append(inputs, message.NewTextMessage(e.config.SystemPrompt, message.System))
	}
	if e.pendingCorrection != "" {
		// Ephemeral retry hint: sent with this turn only, never persisted
		// into conversation history or shown in the transcript.
		inputs = append(inputs, message.NewTextMessage(e.pendingCorrection, message.System))
		e.pendingCorrection = ""
	}
	inputs = append(inputs, history...)

	stream, err := e.invokeWithRetry(inputs)
	if err != nil {
		return err
	}

	e.handleMessage(stream)
	e.state.loopCount++
	return nil
}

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

func (e *Executor) nextTurn() bool {
	return len(e.state.ToolCalls) > 0
}

func (e *Executor) Start() error {
	startTime := time.Now()
	e.outputChan <- message.NewAgentStartedMessage()

	defer close(e.outputChan)

	for {
		if err := e.ctx.Err(); err != nil {
			e.logger.Info("agent canceled", "reason", err)
			return err
		}

		if err := e.startTurn(); err != nil {
			e.logger.Error("agent turn failed", "error", err, "loops", e.state.loopCount)

			endTime := time.Now()
			e.outputChan <- message.NewAgentEndedMessage(
				false,
				endTime.Sub(startTime).Seconds(),
				err.Error(),
			)
			return err
		}

		if err := e.ctx.Err(); err != nil {
			e.logger.Info("agent canceled", "reason", err)
			return err
		}

		if e.toolParseFailure != "" {
			failure := e.toolParseFailure
			e.toolParseFailure = ""
			if e.toolParseRetries >= maxToolParseRetries {
				endTime := time.Now()
				e.outputChan <- message.NewAgentEndedMessage(
					false,
					endTime.Sub(startTime).Seconds(),
					apperrors.ErrToolArgsIncorrect.Error(),
				)
				return apperrors.ErrToolArgsIncorrect
			}
			e.toolParseRetries++
			e.logger.Warn("tool call arguments failed to parse, retrying with corrective message", "error", failure, "retry", e.toolParseRetries)
			e.pendingCorrection = "Your previous response failed because the tool call arguments were not valid JSON (" + failure + "). Retry, emitting tool call arguments as a single valid JSON object."
			continue
		}

		if !e.nextTurn() {
			break
		}

		e.executeTools()
		e.state.PrepareNextTurn()
	}

	endTime := time.Now()
	duration := endTime.Sub(startTime).Seconds()
	e.logger.Info("agent finished", "loops", e.state.loopCount, "duration", duration)

	e.outputChan <- message.NewAgentEndedMessage(
		true,
		duration,
		"",
	)

	return nil
}

func (e *Executor) executeTools() {
	if e.ctx.ToolMgr != nil {
		toolMgr := e.ctx.ToolMgr
		for _, call := range e.state.ToolCalls {
			select {
			case <-e.ctx.Done():
				e.logger.Info("tool execution canceled", "reason", e.ctx.Err(), "call_id", call.CallID, "tool_name", call.Name)
				return
			default:
				e.logger.Info("calling tool", "call_id", call.CallID, "tool_name", call.Name)
				isSuccess := true
				result, err := toolMgr.Call(e.ctx, &call)
				if err != nil {
					e.logger.Info("tool error", "reason", err, "call_id", call.CallID, "tool_name", call.Name)
					result = err.Error()
					isSuccess = false
				}

				toolResultMessage := message.NewToolCallResultMessage(
					call.CallID,
					call.Name,
					result,
					!isSuccess,
				)

				e.outputChan <- toolResultMessage
				e.state.AppendMessages([]message.Message{toolResultMessage})

				if call.Name == "search_tool" && isSuccess && e.toolPromotionEnabled() {
					e.promoteTools(result)
				}
			}
		}
	}
}

func (e *Executor) promoteTools(result string) {
	names := builtins.ParseSearchToolResult(result)
	if len(names) == 0 {
		return
	}

	promote := message.NewToolPromoteMessage(names)
	e.state.AppendMessages([]message.Message{promote})
	e.outputChan <- promote
}

func (e *Executor) WithChannel(channel messageutils.MessageChannel) *Executor {
	e.outputChan = channel
	return e
}

func (e *Executor) WithAdapter(adapter modelprovider.Adapter) *Executor {
	e.adapter = adapter
	return e
}

func (e *Executor) WithConfig(config *InvokeConfig) *Executor {
	e.config = config
	return e
}

func (e *Executor) WithState(s *State) *Executor {
	e.state = s
	return e
}

func NewExecutor(ctx *execution.Context, l *logger.Logger) *Executor {
	if l == nil {
		l = logger.NewLogger()
	}

	return &Executor{
		ctx:    ctx,
		logger: l,
	}
}
