package host

import (
	"context"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/smtdfc/nagare/core/conversation"
	"github.com/smtdfc/nagare/core/datastore/database"
	"github.com/smtdfc/nagare/core/datastore/database/repositories"
	"github.com/smtdfc/nagare/core/datastore/filesystem"
	"github.com/smtdfc/nagare/core/domains"
	"github.com/smtdfc/nagare/core/notification"
	ipcContract "github.com/smtdfc/nagare/core/transport/ipc/contract"
	"github.com/smtdfc/nagare/pkgs/logger"
	contracts "github.com/smtdfc/nagare/pkgs/plugin/contracts"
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
	ownSession string
}

func newNotificationTestSetup(t *testing.T, scopes []string) *notificationTestSetup {
	t.Helper()

	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "host.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	log := logger.NewLogger()
	sessionRepo := repositories.NewSessionRepository(db)
	sessionMgr := conversation.NewSessionManager(
		log,
		sessionRepo,
		repositories.NewMessageRepository(db),
		repositories.NewPluginRepository(db),
		repositories.NewChannelRepository(db),
		nil,
		nil,
	)

	ownSession := &domains.Session{Title: "Telegram chat", Type: domains.PluginSession, PluginID: "plugin-1"}
	require.NoError(t, sessionRepo.Create(context.Background(), ownSession))

	fake := &fakeNotificationConnection{id: "conn-1"}
	repo := repositories.NewNotificationRepository(db)
	host := &PluginHost{
		sessionMgr: sessionMgr,
		notifier:   notification.NewManager(repo, log),
		logger:     log.With("module", "plugin-host"),
		connections: map[string]*pluginConnection{
			"plugin-1": {
				connection:  fake,
				pluginID:    "plugin-1",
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
		ownSession: ownSession.ID,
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
		"title":     "Backup finished",
		"body":      "Snapshot uploaded",
		"level":     "success",
		"type":      "backup.done",
		"sessionID": setup.ownSession,
	})

	assert.Equal(t, string(contracts.SendNotificationSuccessEvent), sent[0].name)
	assert.Equal(t, "req-1", sent[0].requestID)

	stored, err := setup.repo.List(context.Background(), domains.NotificationFilter{})
	require.NoError(t, err)
	require.Len(t, stored, 1)
	assert.Equal(t, "plugin.com.example.telegram.backup.done", stored[0].Type)
	assert.Equal(t, "Backup finished", stored[0].Title)
	assert.Equal(t, domains.NotificationLevelSuccess, stored[0].Level)
	assert.Equal(t, setup.ownSession, stored[0].SessionID)
	assert.Contains(t, stored[0].Metadata, `"plugin_id":"plugin-1"`)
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

func TestHandleSendNotification_RejectsForeignSessionAndBadLevel(t *testing.T) {
	setup := newNotificationTestSetup(t, []string{"notification"})

	sent := setup.dispatch(t, map[string]any{"title": "Hi", "level": "urgent"})
	assert.Equal(t, string(contracts.SendNotificationFailedEvent), sent[0].name)

	other := newNotificationTestSetup(t, []string{"notification"})
	sent = other.dispatch(t, map[string]any{
		"title":     "Hi",
		"sessionID": setup.ownSession,
	})
	assert.Equal(t, string(contracts.SendNotificationFailedEvent), sent[0].name)
	failed, ok := sent[0].data.(*contracts.SendNotificationFailedEventPayload)
	require.True(t, ok)
	assert.Contains(t, failed.Cause, "session not found")
}
