package agent

import (
	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	"github.com/nagare-agent/nagare/v2/internal/tool/builtins"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
)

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
