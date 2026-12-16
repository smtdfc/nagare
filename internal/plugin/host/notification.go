package host

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/smtdfc/nagare/core/domains"
	ipcContract "github.com/smtdfc/nagare/core/transport/ipc/contract"
	contracts "github.com/smtdfc/nagare/pkgs/plugin/contracts"
)

const (
	maxNotificationTitleRunes = 200
	maxNotificationBodyRunes  = 2000
)

func truncateRunes(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}

func sanitizeNotificationType(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return "notification"
	}
	for _, r := range value {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' {
			continue
		}
		return "notification"
	}
	return value
}

func validNotificationLevel(level string) bool {
	switch level {
	case domains.NotificationLevelInfo,
		domains.NotificationLevelSuccess,
		domains.NotificationLevelWarning,
		domains.NotificationLevelError:
		return true
	}
	return false
}

func (h *PluginHost) handleSendNotification(connection ipcContract.Connection, event ipcContract.Event) {
	fail := func(cause string) {
		_ = send(connection, contracts.SendNotificationFailedEvent, &contracts.SendNotificationFailedEventPayload{Cause: cause}, event.RequestID)
	}

	pluginConn, ok := h.requireScope(connection, domains.NotificationFeature)
	if !ok {
		fail("plugin not supported this feature")
		return
	}

	data, err := getPayloadData[contracts.SendNotificationEventPayload](event.Data)
	if err != nil {
		fail("failed to parse payload")
		return
	}

	title := strings.TrimSpace(data.Title)
	if title == "" {
		fail("title is required")
		return
	}

	level := strings.ToLower(strings.TrimSpace(data.Level))
	if level == "" {
		level = domains.NotificationLevelInfo
	}
	if !validNotificationLevel(level) {
		fail(fmt.Sprintf("invalid level %q", data.Level))
		return
	}

	ctx := context.Background()
	sessionID := strings.TrimSpace(data.SessionID)
	if sessionID != "" {
		session, err := h.sessionMgr.GetSession(ctx, sessionID)
		if err != nil || session == nil || session.PluginID != pluginConn.pluginID {
			fail("session not found for plugin")
			return
		}
	}

	metadata, _ := json.Marshal(map[string]string{
		"plugin_id": pluginConn.pluginID,
		"package":   pluginConn.packageName,
	})

	h.notifier.Notify(ctx, &domains.Notification{
		Type:      fmt.Sprintf("plugin.%s.%s", pluginConn.packageName, sanitizeNotificationType(data.Type)),
		Title:     truncateRunes(title, maxNotificationTitleRunes),
		Body:      truncateRunes(data.Body, maxNotificationBodyRunes),
		Level:     level,
		SessionID: sessionID,
		Metadata:  string(metadata),
	})

	_ = send(connection, contracts.SendNotificationSuccessEvent, &contracts.SendNotificationSuccessEventPayload{}, event.RequestID)
}
