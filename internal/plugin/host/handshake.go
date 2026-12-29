package host

import (
	"context"

	ipcContract "github.com/nagare-agent/nagare/v2/internal/transport/ipc/contract"
	contracts "github.com/nagare-agent/nagare/v2/pkgs/plugin/contracts"
)

func (h *PluginHost) handleHandshake(connection ipcContract.Connection, event ipcContract.Event) {
	data, err := getPayloadData[contracts.HandshakeEventPayload](event.Data)
	if err != nil {
		_ = send(connection, contracts.HandshakeFailedEvent, &contracts.HandshakeFailedEventPayload{Cause: "failed to parse payload"}, event.RequestID)
		return
	}

	pluginEntity, err := h.pluginMgr.ValidConnect(context.Background(), data.PackageName, data.ConnectCode)
	if err != nil {
		h.logger.Error("plugin handshake failed", "err", err, "package_name", data.PackageName)
		_ = send(connection, contracts.HandshakeFailedEvent, &contracts.HandshakeFailedEventPayload{Cause: err.Error()}, event.RequestID)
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

	if err := send(connection, contracts.HandshakeSuccessEvent, &contracts.HandshakeSuccessEventPayload{}, event.RequestID); err != nil {
		return
	}

	h.logger.Info("plugin handshake succeeded", "plugin_id", pluginEntity.ID, "package_name", pluginEntity.PackageName)
}
