package host

import (
	"context"

	ipcContract "github.com/nagare-agent/nagare/v2/internal/transport/ipc/contract"
	contracts "github.com/nagare-agent/nagare/v2/pkgs/plugin/contracts"
)

func (h *PluginHost) handleHandshake(connection ipcContract.Connection, event ipcContract.Event) {
	data, err := getPayloadData[contracts.HandshakeEventPayload](event.Data)
	if err != nil {
		h.logPayloadParseError(connection, event, err)
		h.sendEvent(connection, contracts.HandshakeFailedEvent, &contracts.HandshakeFailedEventPayload{Cause: "failed to parse payload"}, event.RequestID)
		return
	}

	pluginEntity, err := h.pluginMgr.ValidConnect(context.Background(), data.PackageName, data.ConnectCode)
	if err != nil {
		h.logger.Error("plugin handshake failed", "err", err, "package_name", data.PackageName)
		h.sendEvent(connection, contracts.HandshakeFailedEvent, &contracts.HandshakeFailedEventPayload{Cause: err.Error()}, event.RequestID)
		return
	}

	scopes := make([]string, len(pluginEntity.Features))
	for i, feature := range pluginEntity.Features {
		scopes[i] = feature.ToString()
	}

	pluginConn := &pluginConnection{
		connection:  connection,
		pluginName:  pluginEntity.Name,
		pluginID:    pluginEntity.ID,
		packageName: pluginEntity.PackageName,
		scopes:      scopes,
	}

	h.mu.Lock()
	h.connections[pluginEntity.ID] = pluginConn
	h.mu.Unlock()

	h.sendEvent(connection, contracts.HandshakeSuccessEvent, &contracts.HandshakeSuccessEventPayload{}, event.RequestID)

	h.logger.Info("plugin handshake succeeded", "plugin_id", pluginEntity.ID, "package_name", pluginEntity.PackageName)
}
