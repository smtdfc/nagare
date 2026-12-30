package host

import (
	"encoding/json"

	ipcContract "github.com/nagare-agent/nagare/v2/internal/transport/ipc/contract"
	contracts "github.com/nagare-agent/nagare/v2/pkgs/plugin/contracts"
)

type pluginConnection struct {
	connection  ipcContract.Connection
	pluginName  string
	pluginID    string
	packageName string
	scopes      []string
}

func (c *pluginConnection) hasScope(scope string) bool {
	for _, value := range c.scopes {
		if value == scope {
			return true
		}
	}

	return false
}

func send(connection ipcContract.Connection, event contracts.Event, data any, requestID string) error {
	return connection.Send(string(event), data, requestID)
}

func (h *PluginHost) sendEvent(connection ipcContract.Connection, event contracts.Event, data any, requestID string) {
	if err := send(connection, event, data, requestID); err != nil && h.logger != nil {
		h.logger.Warn("send plugin event failed",
			"event", event,
			"connection_id", connection.ID(),
			"request_id", requestID,
			"err", err,
		)
	}
}

func (h *PluginHost) logPayloadParseError(connection ipcContract.Connection, event ipcContract.Event, err error) {
	if h.logger != nil {
		h.logger.Warn("parse plugin event payload failed",
			"event", event.Name,
			"connection_id", connection.ID(),
			"request_id", event.RequestID,
			"err", err,
		)
	}
}

func marshalMessage(value any) (string, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return "", err
	}

	return string(raw), nil
}
