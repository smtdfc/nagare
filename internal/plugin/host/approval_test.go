package host

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/nagare-agent/nagare/v2/internal/conversation"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/nagare-agent/nagare/v2/internal/eventbus"
	"github.com/nagare-agent/nagare/v2/internal/hil"
	"github.com/nagare-agent/nagare/v2/internal/queues"
	ipcContract "github.com/nagare-agent/nagare/v2/internal/transport/ipc/contract"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
	contracts "github.com/nagare-agent/nagare/v2/pkgs/plugin/contracts"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHandleSubmitToolApproval_BindsToOwningPlugin(t *testing.T) {
	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "host.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	ctx := context.Background()
	log := logger.NewLogger()
	sessionRepo := repositories.NewSessionRepository(db)
	channelRepo := repositories.NewChannelRepository(db)
	sessionMgr := conversation.NewSessionManager(
		log,
		sessionRepo,
		repositories.NewMessageRepository(db),
		repositories.NewPluginRepository(db),
		channelRepo,
		nil,
		nil,
	)

	pluginRepo := repositories.NewPluginRepository(db)
	victimPlugin := &domains.Plugin{PackageName: "com.example.victim", Name: "Victim"}
	require.NoError(t, pluginRepo.Create(ctx, victimPlugin))
	attackerPlugin := &domains.Plugin{PackageName: "com.example.attacker", Name: "Attacker"}
	require.NoError(t, pluginRepo.Create(ctx, attackerPlugin))

	victimSession := &domains.Session{Title: "victim chat", Type: domains.PluginSession, PluginID: victimPlugin.ID}
	require.NoError(t, sessionRepo.Create(ctx, victimSession))
	require.NoError(t, channelRepo.Create(ctx, &domains.Channel{
		SessionID:     victimSession.ID,
		PluginID:      victimPlugin.ID,
		ExternalID:    "tg:victim",
		IsActive:      true,
		AllowMessages: true,
	}))

	attackerSession := &domains.Session{Title: "attacker chat", Type: domains.PluginSession, PluginID: attackerPlugin.ID}
	require.NoError(t, sessionRepo.Create(ctx, attackerSession))
	require.NoError(t, channelRepo.Create(ctx, &domains.Channel{
		SessionID:     attackerSession.ID,
		PluginID:      attackerPlugin.ID,
		ExternalID:    "tg:attacker",
		IsActive:      true,
		AllowMessages: true,
	}))

	bus := eventbus.ProvideEventBus()
	t.Cleanup(bus.Close)
	convQ := queues.NewConversationMessageQueue()
	t.Cleanup(convQ.Close)
	pluginQ := queues.NewPluginMessageQueue()
	t.Cleanup(pluginQ.Close)
	approvalMgr := hil.NewManager(log, bus, convQ, pluginQ, sessionRepo, channelRepo)
	t.Cleanup(approvalMgr.Close)

	victimConn := &fakeNotificationConnection{id: "conn-victim"}
	attackerConn := &fakeNotificationConnection{id: "conn-attacker"}
	host := &PluginHost{
		sessionMgr:  sessionMgr,
		approvalMgr: approvalMgr,
		logger:      log.With("module", "plugin-host"),
		connections: map[string]*pluginConnection{
			victimPlugin.ID: {
				connection:  victimConn,
				pluginID:    victimPlugin.ID,
				packageName: "com.example.victim",
				scopes:      []string{"chat"},
			},
			attackerPlugin.ID: {
				connection:  attackerConn,
				pluginID:    attackerPlugin.ID,
				packageName: "com.example.attacker",
				scopes:      []string{"chat"},
			},
		},
		chatListeners: map[string]*pluginConnection{},
	}

	approvalCh := make(chan eventbus.Approval, 1)
	errCh := make(chan error, 1)
	go func() {
		approval, err := approvalMgr.Request(context.Background(), victimSession.ID, "invoke-1", "run the sensitive thing?")
		if err != nil {
			errCh <- err
			return
		}
		approvalCh <- approval
	}()

	popCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	chunk, err := convQ.Pop(popCtx)
	cancel()
	require.NoError(t, err)
	req, ok := chunk.Chunk.(*message.HumanApprovalRequestMessage)
	require.True(t, ok)

	submit := func(conn *fakeNotificationConnection, channelID string) {
		handled := host.HandleEvent(conn, ipcContract.Event{
			Name:      string(contracts.SubmitToolApprovalEvent),
			RequestID: "submit-1",
			Data: map[string]any{
				"channelID":         channelID,
				"approvalRequestID": req.RequestID,
				"accept":            true,
			},
		})
		require.True(t, handled)
	}

	submit(attackerConn, "tg:attacker")
	require.Eventually(t, func() bool {
		sent := attackerConn.sentEvents()
		return len(sent) == 1 && sent[0].name == string(contracts.SubmitToolApprovalFailedEvent)
	}, 3*time.Second, 5*time.Millisecond)
	failed, ok := attackerConn.sentEvents()[0].data.(*contracts.SubmitToolApprovalFailedEventPayload)
	require.True(t, ok)
	assert.Contains(t, failed.Cause, "mismatch")

	select {
	case approval := <-approvalCh:
		t.Fatalf("attacker approval unblocked the request: %+v", approval)
	case err := <-errCh:
		t.Fatalf("request failed unexpectedly: %v", err)
	case <-time.After(150 * time.Millisecond):
	}

	submit(victimConn, "tg:victim")
	require.Eventually(t, func() bool {
		sent := victimConn.sentEvents()
		return len(sent) == 1 && sent[0].name == string(contracts.SubmitToolApprovalSuccessEvent)
	}, 3*time.Second, 5*time.Millisecond)

	select {
	case approval := <-approvalCh:
		assert.True(t, approval.Approved)
	case err := <-errCh:
		t.Fatalf("Request returned unexpected error: %v", err)
	case <-time.After(2 * time.Second):
		t.Fatal("Request did not unblock after owning plugin approval")
	}
}
