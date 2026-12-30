package host

import (
	"github.com/nagare-agent/nagare/v2/internal/domains"

	ipcContract "github.com/nagare-agent/nagare/v2/internal/transport/ipc/contract"
	contracts "github.com/nagare-agent/nagare/v2/pkgs/plugin/contracts"
)

func (h *PluginHost) handleInjectSystemPrompt(connection ipcContract.Connection, event ipcContract.Event) {
	pluginConn, ok := h.requireScope(connection, domains.SystemPromptFeature)
	if !ok {
		h.sendEvent(connection, contracts.InjectSystemPromptFailedEvent, &contracts.InjectSystemPromptFailedEventPayload{Cause: "plugin not supported this feature"}, event.RequestID)
		return
	}

	data, err := getPayloadData[contracts.InjectSystemPromptEventPayload](event.Data)
	if err != nil {
		h.logPayloadParseError(connection, event, err)
		h.sendEvent(connection, contracts.InjectSystemPromptFailedEvent, &contracts.InjectSystemPromptFailedEventPayload{Cause: "failed to parse payload"}, event.RequestID)
		return
	}

	if err := h.resourceMgr.SetSystemPrompt(pluginConn.pluginID, data.Content); err != nil {
		if h.logger != nil {
			h.logger.Warn("set plugin system prompt failed", "plugin_id", pluginConn.pluginID, "err", err)
		}
		h.sendEvent(connection, contracts.InjectSystemPromptFailedEvent, &contracts.InjectSystemPromptFailedEventPayload{Cause: err.Error()}, event.RequestID)
		return
	}

	h.sendEvent(connection, contracts.InjectSystemPromptSuccessEvent, &contracts.InjectSystemPromptSuccessEventPayload{}, event.RequestID)
}

func (h *PluginHost) handleClearSystemPrompt(connection ipcContract.Connection, event ipcContract.Event) {
	pluginConn, ok := h.requireScope(connection, domains.SystemPromptFeature)
	if !ok {
		h.sendEvent(connection, contracts.ClearSystemPromptFailedEvent, &contracts.ClearSystemPromptFailedEventPayload{Cause: "plugin not supported this feature"}, event.RequestID)
		return
	}

	h.resourceMgr.ClearSystemPrompt(pluginConn.pluginID)
	h.sendEvent(connection, contracts.ClearSystemPromptSuccessEvent, &contracts.ClearSystemPromptSuccessEventPayload{}, event.RequestID)
}
