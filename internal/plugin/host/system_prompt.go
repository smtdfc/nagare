package host

import (
	"github.com/nagare-agent/nagare/v2/internal/domains"

	ipcContract "github.com/nagare-agent/nagare/v2/internal/transport/ipc/contract"
	contracts "github.com/nagare-agent/nagare/v2/pkgs/plugin/contracts"
)

func (h *PluginHost) handleInjectSystemPrompt(connection ipcContract.Connection, event ipcContract.Event) {
	pluginConn, ok := h.requireScope(connection, domains.SystemPromptFeature)
	if !ok {
		_ = send(connection, contracts.InjectSystemPromptFailedEvent, &contracts.InjectSystemPromptFailedEventPayload{Cause: "plugin not supported this feature"}, event.RequestID)
		return
	}

	data, err := getPayloadData[contracts.InjectSystemPromptEventPayload](event.Data)
	if err != nil {
		_ = send(connection, contracts.InjectSystemPromptFailedEvent, &contracts.InjectSystemPromptFailedEventPayload{Cause: "failed to parse payload"}, event.RequestID)
		return
	}

	if err := h.resourceMgr.SetSystemPrompt(pluginConn.pluginID, data.Content); err != nil {
		_ = send(connection, contracts.InjectSystemPromptFailedEvent, &contracts.InjectSystemPromptFailedEventPayload{Cause: err.Error()}, event.RequestID)
		return
	}

	_ = send(connection, contracts.InjectSystemPromptSuccessEvent, &contracts.InjectSystemPromptSuccessEventPayload{}, event.RequestID)
}

func (h *PluginHost) handleClearSystemPrompt(connection ipcContract.Connection, event ipcContract.Event) {
	pluginConn, ok := h.requireScope(connection, domains.SystemPromptFeature)
	if !ok {
		_ = send(connection, contracts.ClearSystemPromptFailedEvent, &contracts.ClearSystemPromptFailedEventPayload{Cause: "plugin not supported this feature"}, event.RequestID)
		return
	}

	h.resourceMgr.ClearSystemPrompt(pluginConn.pluginID)
	_ = send(connection, contracts.ClearSystemPromptSuccessEvent, &contracts.ClearSystemPromptSuccessEventPayload{}, event.RequestID)
}
