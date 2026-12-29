package host

import (
	"context"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/nagare-agent/nagare/v2/internal/notification"
	ipcContract "github.com/nagare-agent/nagare/v2/internal/transport/ipc/contract"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	contracts "github.com/nagare-agent/nagare/v2/pkgs/plugin/contracts"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type sentNotificationEvent struct {
	name      string
	data      any
	requestID string
}

type fakeNotificationConnection struct {
	id   string
	mu   sync.Mutex
	sent []sentNotificationEvent
}

func (f *fakeNotificationConnection) ID() string { return f.id }

func (f *fakeNotificationConnection) Send(event string, data any, requestID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, sentNotificationEvent{name: event, data: data, requestID: requestID})
	return nil
}

func (f *fakeNotificationConnection) sentEvents() []sentNotificationEvent {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]sentNotificationEvent(nil), f.sent...)
}

type notificationTestSetup struct {
	host       *PluginHost
	repo       *repositories.NotificationRepository
	connection *fakeNotificationConnection
}

func newNotificationTestSetup(t *testing.T, scopes []string) *notificationTestSetup {
	t.Helper()

	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "host.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	log := logger.NewLogger()
	fake := &fakeNotificationConnection{id: "conn-1"}
	repo := repositories.NewNotificationRepository(db)
	host := &PluginHost{
		notifier: notification.NewManager(repo, log),
		logger:   log.With("module", "plugin-host"),
		connections: map[string]*pluginConnection{
			"plugin-1": {
				connection:  fake,
				pluginID:    "plugin-1",
				pluginName:  "Telegram",
				packageName: "com.example.telegram",
				scopes:      scopes,
			},
		},
		chatListeners: map[string]*pluginConnection{},
	}

	return &notificationTestSetup{
		host:       host,
		repo:       repo,
		connection: fake,
	}
}

func (s *notificationTestSetup) dispatch(t *testing.T, payload map[string]any) []sentNotificationEvent {
	t.Helper()

	handled := s.host.HandleEvent(s.connection, ipcContract.Event{
		Name:      string(contracts.SendNotificationEvent),
		RequestID: "req-1",
		Data:      payload,
	})
	require.True(t, handled)

	var sent []sentNotificationEvent
	require.Eventually(t, func() bool {
		sent = s.connection.sentEvents()
		return len(sent) == 1
	}, 3*time.Second, 5*time.Millisecond)

	return sent
}

func TestHandleSendNotification_PersistsNamespacedNotification(t *testing.T) {
	setup := newNotificationTestSetup(t, []string{"notification"})

	sent := setup.dispatch(t, map[string]any{
		"title": "Backup finished",
		"body":  "Snapshot uploaded",
		"level": "success",
		"type":  "backup.done",
	})

	assert.Equal(t, string(contracts.SendNotificationSuccessEvent), sent[0].name)
	assert.Equal(t, "req-1", sent[0].requestID)

	stored, err := setup.repo.List(context.Background(), domains.NotificationFilter{})
	require.NoError(t, err)
	require.Len(t, stored, 1)
	assert.Equal(t, "plugin.com.example.telegram.backup.done", stored[0].Type)
	assert.Equal(t, "Backup finished", stored[0].Title)
	assert.Equal(t, domains.NotificationLevelSuccess, stored[0].Level)
	assert.Equal(t, "Telegram", stored[0].Sender)
}

func TestHandleSendNotification_RejectsWithoutScope(t *testing.T) {
	setup := newNotificationTestSetup(t, []string{"chat"})

	sent := setup.dispatch(t, map[string]any{"title": "Hi"})

	assert.Equal(t, string(contracts.SendNotificationFailedEvent), sent[0].name)
	failed, ok := sent[0].data.(*contracts.SendNotificationFailedEventPayload)
	require.True(t, ok)
	assert.Contains(t, failed.Cause, "not supported")

	stored, err := setup.repo.List(context.Background(), domains.NotificationFilter{})
	require.NoError(t, err)
	assert.Empty(t, stored)
}

func TestHandleSendNotification_RejectsBadLevel(t *testing.T) {
	setup := newNotificationTestSetup(t, []string{"notification"})

	sent := setup.dispatch(t, map[string]any{"title": "Hi", "level": "urgent"})

	assert.Equal(t, string(contracts.SendNotificationFailedEvent), sent[0].name)
	failed, ok := sent[0].data.(*contracts.SendNotificationFailedEventPayload)
	require.True(t, ok)
	assert.Contains(t, failed.Cause, "invalid level")

	stored, err := setup.repo.List(context.Background(), domains.NotificationFilter{})
	require.NoError(t, err)
	assert.Empty(t, stored)
}
