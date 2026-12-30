package host

import (
	"github.com/nagare-agent/nagare/v2/internal/domains"

	ipcContract "github.com/nagare-agent/nagare/v2/internal/transport/ipc/contract"
	contracts "github.com/nagare-agent/nagare/v2/pkgs/plugin/contracts"
)

func (h *PluginHost) requireScope(connection ipcContract.Connection, feature domains.Feature) (*pluginConnection, bool) {
	pluginConn := h.connectionFor(connection)
	if pluginConn == nil {
		return nil, false
	}
	if !pluginConn.hasScope(feature.ToString()) {
		return nil, false
	}

	return pluginConn, true
}

func (h *PluginHost) connectionFor(connection ipcContract.Connection) *pluginConnection {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, pluginConn := range h.connections {
		if pluginConn.connection == connection {
			return pluginConn
		}
	}

	return nil
}

func (h *PluginHost) handleRegisterPluginTool(connection ipcContract.Connection, event ipcContract.Event) {
	pluginConn, ok := h.requireScope(connection, domains.ToolFeature)
	if !ok {
		h.sendEvent(connection, contracts.RegisterPluginToolFailedEvent, &contracts.RegisterPluginToolFailedEventPayload{Cause: "plugin not supported this feature"}, event.RequestID)
		return
	}

	data, err := getPayloadData[contracts.RegisterPluginToolEventPayload](event.Data)
	if err != nil {
		h.logPayloadParseError(connection, event, err)
		h.sendEvent(connection, contracts.RegisterPluginToolFailedEvent, &contracts.RegisterPluginToolFailedEventPayload{Cause: "failed to parse payload"}, event.RequestID)
		return
	}

	if err := h.resourceMgr.RegisterTool(pluginConn.pluginID, data.Tool); err != nil {
		h.logger.Warn("register plugin tool failed", "err", err, "plugin_id", pluginConn.pluginID, "name", data.Tool.Name)
		h.sendEvent(connection, contracts.RegisterPluginToolFailedEvent, &contracts.RegisterPluginToolFailedEventPayload{Cause: err.Error()}, event.RequestID)
		return
	}

	h.sendEvent(connection, contracts.RegisterPluginToolSuccessEvent, &contracts.RegisterPluginToolSuccessEventPayload{}, event.RequestID)
}

func (h *PluginHost) handleRegisterToolCategories(connection ipcContract.Connection, event ipcContract.Event) {
	pluginConn, ok := h.requireScope(connection, domains.ToolFeature)
	if !ok {
		h.sendEvent(connection, contracts.RegisterToolCategoriesFailedEvent, &contracts.RegisterToolCategoriesFailedEventPayload{Cause: "plugin not supported this feature"}, event.RequestID)
		return
	}

	data, err := getPayloadData[contracts.RegisterToolCategoriesEventPayload](event.Data)
	if err != nil {
		h.logPayloadParseError(connection, event, err)
		h.sendEvent(connection, contracts.RegisterToolCategoriesFailedEvent, &contracts.RegisterToolCategoriesFailedEventPayload{Cause: "failed to parse payload"}, event.RequestID)
		return
	}

	h.resourceMgr.RegisterToolCategories(pluginConn.pluginID, data.Categories)
	h.sendEvent(connection, contracts.RegisterToolCategoriesSuccessEvent, &contracts.RegisterToolCategoriesSuccessEventPayload{}, event.RequestID)
}

func (h *PluginHost) handlePluginToolCallResult(connection ipcContract.Connection, event ipcContract.Event) {
	data, err := getPayloadData[contracts.PluginToolCallResultEventPayload](event.Data)
	if err != nil {
		if h.logger != nil {
			h.logger.Warn("parse plugin tool call result payload failed", "connection_id", connection.ID(), "request_id", event.RequestID, "err", err)
		}
		return
	}

	h.publishToolResult(event.RequestID, data.Result, data.Error)
}
