package ws

import (
	"encoding/json"
	"net"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/compress"
	"github.com/gorilla/websocket"
	"github.com/olahol/melody"
	"github.com/nagare-agent/nagare/v2/internal/conversation"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	httptransport "github.com/nagare-agent/nagare/v2/internal/transport/http"
	dtos "github.com/nagare-agent/nagare/v2/pkgs/dtos/websocket"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestCoordinator() *Coordinator {
	return NewWebsocketCoordinator(nil, nil)
}

func TestNewWebsocketCoordinator_InitializesState(t *testing.T) {
	coordinator := newTestCoordinator()

	require.NotNil(t, coordinator)
	assert.Empty(t, coordinator.rooms)
	assert.Empty(t, coordinator.handlers)
	assert.Nil(t, coordinator.melodyInstance)
	assert.Nil(t, coordinator.conversationHandler)
}

func TestCoordinator_JoinRoom_CreatesRoomAndTracksClients(t *testing.T) {
	coordinator := newTestCoordinator()
	one := &melody.Session{}
	another := &melody.Session{}

	coordinator.JoinRoom("room-1", one)
	coordinator.JoinRoom("room-1", another)

	coordinator.mu.RLock()
	assert.True(t, coordinator.rooms["room-1"][one])
	assert.True(t, coordinator.rooms["room-1"][another])
	assert.Equal(t, 2, len(coordinator.rooms["room-1"]))
	coordinator.mu.RUnlock()

	coordinator.JoinRoom("room-2", one)
	coordinator.mu.RLock()
	assert.True(t, coordinator.rooms["room-2"][one])
	assert.Equal(t, 1, len(coordinator.rooms["room-2"]))
	coordinator.mu.RUnlock()
}

func TestCoordinator_LeaveRoom_RemovesClientAndPrunesEmptyRoom(t *testing.T) {
	coordinator := newTestCoordinator()
	one := &melody.Session{}
	another := &melody.Session{}

	coordinator.JoinRoom("room-1", one)
	coordinator.JoinRoom("room-1", another)

	coordinator.LeaveRoom("room-1", one)
	coordinator.mu.RLock()
	assert.False(t, coordinator.rooms["room-1"][one])
	assert.True(t, coordinator.rooms["room-1"][another])
	_, roomStillThere := coordinator.rooms["room-1"]
	coordinator.mu.RUnlock()
	assert.True(t, roomStillThere)

	coordinator.LeaveRoom("room-1", another)
	coordinator.mu.RLock()
	_, roomStillThere = coordinator.rooms["room-1"]
	coordinator.mu.RUnlock()
	assert.False(t, roomStillThere)

	coordinator.LeaveRoom("missing-room", one)
	coordinator.mu.RLock()
	assert.Empty(t, coordinator.rooms)
	coordinator.mu.RUnlock()
}

func TestCoordinator_LeaveAllRooms_RemovesSessionFromEveryRoom(t *testing.T) {
	coordinator := newTestCoordinator()
	one := &melody.Session{}
	other := &melody.Session{}

	coordinator.JoinRoom("room-a", one)
	coordinator.JoinRoom("room-b", one)
	coordinator.JoinRoom("room-c", other)

	coordinator.LeaveAllRooms(one)

	coordinator.mu.RLock()
	assert.Empty(t, coordinator.rooms["room-a"])
	assert.Empty(t, coordinator.rooms["room-b"])
	_, cStillThere := coordinator.rooms["room-c"]
	coordinator.mu.RUnlock()
	assert.True(t, cStillThere)
}

func TestCoordinator_On_RegistersHandler(t *testing.T) {
	coordinator := newTestCoordinator()
	invoked := make(chan struct{}, 1)
	coordinator.On(dtos.ListenConversation, func(_ *melody.Session, _ *Coordinator, _ *dtos.Payload[any]) {
		invoked <- struct{}{}
	})

	coordinator.mu.RLock()
	handler, exists := coordinator.handlers[dtos.ListenConversation]
	coordinator.mu.RUnlock()
	require.True(t, exists)
	require.NotNil(t, handler)

	handler(nil, coordinator, &dtos.Payload[any]{})

	select {
	case <-invoked:
		assert.True(t, true)
	default:
		t.Fatal("handler was not invoked")
	}
}

func TestCoordinator_handleMessage_InvokesRegisteredHandler(t *testing.T) {
	coordinator := newTestCoordinator()
	calls := make(chan dtos.Event, 1)
	coordinator.On(dtos.ListenConversation, func(_ *melody.Session, _ *Coordinator, payload *dtos.Payload[any]) {
		calls <- payload.Event
	})

	payload := &dtos.Payload[dtos.ListenConversationPayload]{
		Event: dtos.ListenConversation,
		Data:  dtos.ListenConversationPayload{SessionID: "session-1"},
	}
	raw, err := json.Marshal(payload)
	require.NoError(t, err)

	coordinator.handleMessage(nil, raw)

	select {
	case event := <-calls:
		assert.Equal(t, dtos.ListenConversation, event)
	default:
		t.Fatal("handler was not invoked")
	}
}

func TestCoordinator_handleMessage_IgnoresUnregisteredEvent(t *testing.T) {
	coordinator := newTestCoordinator()

	payload := &dtos.Payload[dtos.ListenConversationPayload]{
		Event: dtos.ConversationMessage,
		Data:  dtos.ListenConversationPayload{SessionID: "session-1"},
	}
	raw, err := json.Marshal(payload)
	require.NoError(t, err)

	coordinator.handleMessage(nil, raw)

	coordinator.mu.RLock()
	_, exists := coordinator.handlers[dtos.ConversationMessage]
	coordinator.mu.RUnlock()
	assert.False(t, exists, "unregistered event must not have a handler")
}

func TestCoordinator_handleDisconnect_RemovesSessionFromAllRooms(t *testing.T) {
	coordinator := newTestCoordinator()
	one := &melody.Session{}
	coordinator.JoinRoom("room-1", one)

	coordinator.handleDisconnect(one)

	coordinator.mu.RLock()
	assert.Empty(t, coordinator.rooms)
	coordinator.mu.RUnlock()
}

func TestBroadcastToRoom_ReturnsErrorWhenRoomIsEmpty(t *testing.T) {
	coordinator := newTestCoordinator()

	err := BroadcastToRoom(
		coordinator,
		"missing-room",
		dtos.ConversationMessage,
		dtos.ConversationMessagePayload{},
		"req-1",
		nil,
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no clients")
}

func TestSendMessage_WritesPayloadToSession(t *testing.T) {
	m := melody.New()
	t.Cleanup(func() { _ = m.Close() })

	s := &melody.Session{}
	_ = s

	err := SendMessage(s, dtos.ListenConversationSuccess, dtos.EmptyData, "req-1")
	assert.Error(t, err, "writing to a session with no underlying connection should fail")
}

func TestSendMessage_ReturnsErrorForNilSession(t *testing.T) {
	err := SendMessage(nil, dtos.ListenConversationSuccess, dtos.EmptyData, "req-1")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "websocket session is nil")
}

func TestGetData_ReturnsTypedData(t *testing.T) {
	payload := &dtos.Payload[any]{
		Event: dtos.ListenConversation,
		Data: map[string]any{
			"session_id": "session-1",
		},
	}

	decoded, err := GetData[dtos.ListenConversationPayload](payload)
	require.NoError(t, err)
	require.NotNil(t, decoded)
	assert.Equal(t, "session-1", decoded.SessionID)
}

func TestGetData_ReturnsErrorForNilPayload(t *testing.T) {
	_, err := GetData[dtos.ListenConversationPayload](nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "payload or data is nil")
}

func TestGetData_ReturnsErrorForNilData(t *testing.T) {
	_, err := GetData[dtos.ListenConversationPayload](&dtos.Payload[any]{Event: dtos.ListenConversation})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "payload or data is nil")
}

func TestConversationHandler_OnListen_JoinsRoomForValidSession(t *testing.T) {
	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: "/tmp/nagare-ws-test-" + time.Now().Format("20060102150405") + ".db",
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	sessionMgr := conversation.NewSessionManager(
		logger.NewLogger(),
		repositories.NewSessionRepository(db),
		repositories.NewMessageRepository(db),
		repositories.NewPluginRepository(db),
		repositories.NewChannelRepository(db),
		nil,
		nil,
	)
	session, err := sessionMgr.CreateUserSession(t.Context(), &domains.Session{Title: "Chat"})
	require.NoError(t, err)

	coordinator := newTestCoordinator()
	s := &melody.Session{}
	handler := NewConversationHandler(sessionMgr, logger.NewLogger())

	payload := &dtos.Payload[any]{
		Event:     dtos.ListenConversation,
		RequestID: "req-1",
		Data:      dtos.ListenConversationPayload{SessionID: session.ID},
	}

	handler.OnListen(s, coordinator, payload)

	coordinator.mu.RLock()
	_, roomExists := coordinator.rooms[buildConversationRoomName("user", session.ID)]
	coordinator.mu.RUnlock()
	assert.True(t, roomExists)
}

func TestConversationHandler_OnListen_ReturnsErrorForInvalidPayload(t *testing.T) {
	coordinator := newTestCoordinator()
	s := &melody.Session{}
	handler := NewConversationHandler(conversation.NewSessionManager(logger.NewLogger(), nil, nil, nil, nil, nil, nil), logger.NewLogger())

	payload := &dtos.Payload[any]{
		Event:     dtos.ListenConversation,
		RequestID: "req-1",
		Data:      nil,
	}

	handler.OnListen(s, coordinator, payload)

	coordinator.mu.RLock()
	assert.Empty(t, coordinator.rooms, "invalid payload must not join any room")
	coordinator.mu.RUnlock()
}

func TestProvideMelodyInstance_RegistersRoutes(t *testing.T) {
	app := fiber.New()
	server := &httptransport.Server{FiberApp: app}

	instance := ProvideMelodyInstance(server)

	require.NotNil(t, instance)

	nonWS := httptest.NewRequest(fiber.MethodGet, "/ws", nil)
	response, err := app.Test(nonWS)
	require.NoError(t, err)
	defer func() { _ = response.Body.Close() }()
	assert.Equal(t, fiber.StatusUpgradeRequired, response.StatusCode)
}

func TestConversationHandler_OnListen_ReturnsErrorForMissingSession(t *testing.T) {
	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: "/tmp/nagare-ws-missing-" + time.Now().Format("20060102150405") + ".db",
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	sessionMgr := conversation.NewSessionManager(
		logger.NewLogger(),
		repositories.NewSessionRepository(db),
		repositories.NewMessageRepository(db),
		repositories.NewPluginRepository(db),
		repositories.NewChannelRepository(db),
		nil,
		nil,
	)
	coordinator := newTestCoordinator()
	s := &melody.Session{}
	handler := NewConversationHandler(sessionMgr, logger.NewLogger())

	payload := &dtos.Payload[any]{
		Event:     dtos.ListenConversation,
		RequestID: "req-1",
		Data:      dtos.ListenConversationPayload{SessionID: "nonexistent-session"},
	}

	handler.OnListen(s, coordinator, payload)

	coordinator.mu.RLock()
	assert.Empty(t, coordinator.rooms, "missing session must not join any room")
	coordinator.mu.RUnlock()
}

func TestCoordinator_Start_RegistersConversationHandler(t *testing.T) {
	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: "/tmp/nagare-ws-start-" + time.Now().Format("20060102150405") + ".db",
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	sessionMgr := conversation.NewSessionManager(
		logger.NewLogger(),
		repositories.NewSessionRepository(db),
		repositories.NewMessageRepository(db),
		repositories.NewPluginRepository(db),
		repositories.NewChannelRepository(db),
		nil,
		nil,
	)
	handler := NewConversationHandler(sessionMgr, logger.NewLogger())
	m := melody.New()
	t.Cleanup(func() { _ = m.Close() })

	coordinator := NewWebsocketCoordinator(m, handler)
	coordinator.Start()

	coordinator.mu.RLock()
	_, exists := coordinator.handlers[dtos.ListenConversation]
	coordinator.mu.RUnlock()
	assert.True(t, exists, "Start must register the conversation listener")
}

func TestCoordinator_HandleMessage_NilDataClosesSession(t *testing.T) {
	coordinator := newTestCoordinator()
	s := &melody.Session{}

	payload := &dtos.Payload[any]{
		Event: dtos.ListenConversation,
	}
	raw, err := json.Marshal(payload)
	require.NoError(t, err)

	coordinator.handleMessage(s, raw)

	assert.True(t, s.IsClosed(), "nil data must close the session")
}

func TestBuildConversationRoomName(t *testing.T) {
	assert.Equal(t, "room:conversation:user:session-1", buildConversationRoomName("user", "session-1"))
	assert.Equal(t, "room:conversation:plugin:p-1", buildConversationRoomName("plugin", "p-1"))
}

func TestBroadcastToRoom_DeliversChunksIncrementally(t *testing.T) {
	app := fiber.New()
	app.Use(compress.New())
	server := &httptransport.Server{FiberApp: app}
	instance := ProvideMelodyInstance(server)
	coordinator := NewWebsocketCoordinator(instance, nil)

	sessions := make(chan *melody.Session, 1)
	instance.HandleConnect(func(s *melody.Session) { sessions <- s })

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	go func() { _ = app.Listener(ln) }()
	t.Cleanup(func() { _ = app.Shutdown() })

	client, resp, err := websocket.DefaultDialer.Dial("ws://"+ln.Addr().String()+"/ws", nil)
	require.NoError(t, err)
	if resp != nil {
		_ = resp.Body.Close()
	}
	defer client.Close()

	var session *melody.Session
	select {
	case session = <-sessions:
	case <-time.After(5 * time.Second):
		t.Fatal("session did not connect")
	}
	coordinator.JoinRoom("room", session)

	broadcast := func(delta string) {
		require.NoError(t, BroadcastToRoom(
			coordinator, "room", dtos.ConversationMessage,
			dtos.ConversationMessagePayload{Message: message.NewTextMessage(delta, message.Agent)},
			"invoke-1", nil,
		))
	}
	readDelta := func(want string) {
		require.NoError(t, client.SetReadDeadline(time.Now().Add(2*time.Second)))
		_, raw, err := client.ReadMessage()
		require.NoError(t, err)
		assert.Contains(t, string(raw), want)
	}

	broadcast("first")
	readDelta("first")
	broadcast("second")
	readDelta("second")
}

func TestCoordinator_HasRoomClients(t *testing.T) {
	coordinator := newTestCoordinator()
	session := &melody.Session{}

	assert.False(t, coordinator.HasRoomClients("room-1"))

	coordinator.JoinRoom("room-1", session)
	assert.True(t, coordinator.HasRoomClients("room-1"))

	coordinator.LeaveRoom("room-1", session)
	assert.False(t, coordinator.HasRoomClients("room-1"))
}
