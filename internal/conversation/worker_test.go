package conversation

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/nagare-agent/nagare/v2/internal/agent"
	"github.com/nagare-agent/nagare/v2/internal/configuration"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/models"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/nagare-agent/nagare/v2/internal/eventbus"
	"github.com/nagare-agent/nagare/v2/internal/memory"
	"github.com/nagare-agent/nagare/v2/internal/modelprovider"
	"github.com/nagare-agent/nagare/v2/internal/notification"
	"github.com/nagare-agent/nagare/v2/internal/queues"
	"github.com/nagare-agent/nagare/v2/internal/resource"
	"github.com/nagare-agent/nagare/v2/internal/tool"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

func newTestWorker(t *testing.T, providerURL string, poolSize int) (*Worker, *eventbus.EventBus, *SessionManager, *InvocationRegistry, *agent.Pool, *domains.ModelProvider, *bun.DB) {
	t.Helper()
	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "worker.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	log := logger.NewLogger()
	providerRepo := repositories.NewModelProviderRepository(db)
	providerMgr := modelprovider.NewModelProviderManager(log, providerRepo)
	provider := &domains.ModelProvider{
		Name:       "test provider",
		BaseURL:    providerURL,
		APIKey:     "test-key",
		Compatible: domains.OpenAI,
	}
	require.NoError(t, providerRepo.Create(t.Context(), provider))

	sessionRepo := repositories.NewSessionRepository(db)
	sessionMgr := NewSessionManager(
		log,
		sessionRepo,
		repositories.NewMessageRepository(db),
		repositories.NewPluginRepository(db),
		repositories.NewChannelRepository(db),
		providerMgr,
		nil,
	)
	conversationMgr := NewConversationManager(log, repositories.NewMessageRepository(db), sessionMgr)
	bus := eventbus.ProvideEventBus()
	t.Cleanup(bus.Close)
	chunkQueue := queues.NewConversationMessageQueue()
	t.Cleanup(chunkQueue.Close)
	pluginQueue := queues.NewPluginMessageQueue()
	t.Cleanup(pluginQueue.Close)
	pool := agent.NewAgentPool(&configuration.Configuration{AgentPoolSize: poolSize}, log)
	registry := NewInvocationRegistry(repositories.NewInvocationRepository(db), log)
	worker := NewWorker(log, bus, registry, pool, providerMgr, sessionMgr, conversationMgr, chunkQueue, pluginQueue, tool.NewToolManager(), nil, nil, nil, repositories.NewTokenUsageRepository(db), memory.NewManager(repositories.NewMessageRepository(db), sessionRepo), notification.NewManager(repositories.NewNotificationRepository(db), log), resource.NewManager(repositories.NewResourceRepository(db), &filesystem.DataPaths{ResourcesDir: filepath.Join(t.TempDir(), "resources")}, log))
	return worker, bus, sessionMgr, registry, pool, provider, db
}

func TestWorker_ProcessesMessageAndPersistsConversation(t *testing.T) {
	providerServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprint(w, "data: {\"type\":\"response.output_text.delta\",\"delta\":\"reply\"}\n\n")
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
	}))
	t.Cleanup(providerServer.Close)

	worker, bus, sessionMgr, _, pool, provider, db := newTestWorker(t, providerServer.URL, 1)
	session, err := sessionMgr.CreateUserSession(t.Context(), &domains.Session{
		Title:             "Chat",
		CurrentModel:      "test-model",
		CurrentProviderID: provider.ID,
	})
	require.NoError(t, err)

	chunks := make(chan queues.ConversationMessageChunk, 8)
	go worker.conversationMessageQueue.Consume(t.Context(), func(chunk queues.ConversationMessageChunk) {
		chunks <- chunk
	})

	input := message.NewTextMessage("question", message.User)
	worker.Do()
	require.NoError(t, bus.Publish(eventbus.SendConversationMessageEvent, eventbus.Payload{
		Data: eventbus.SendConversationMessage{
			InvokeID:  "invoke-1",
			SessionID: session.ID,
			Role:      eventbus.ConversationRoleUser,
			Message:   []message.Message{input},
		},
	}))

	seenText := false
	seenEnd := false
	var userSeq int64
	deadline := time.After(3 * time.Second)
	for !seenEnd {
		select {
		case chunk := <-chunks:
			if text, ok := chunk.Chunk.(*message.TextMessage); ok && text.Content == "question" {
				userSeq = chunk.Seq
			}
			if text, ok := chunk.Chunk.(*message.TextMessage); ok && text.Content == "reply" {
				seenText = true
			}
			if chunk.Chunk.GetType() == message.AgentEnded {
				seenEnd = true
			}
		case <-deadline:
			t.Fatal("worker did not finish the invocation")
		}
	}
	assert.True(t, seenText)
	assert.Equal(t, int64(1), userSeq, "user input chunk must carry seq 1")

	poolCtx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	releasedAgent, err := pool.Acquire(poolCtx)
	require.NoError(t, err)
	pool.Release(releasedAgent)

	_, history, err := repositories.NewSessionRepository(db).GetByIDWithMessages(t.Context(), session.ID, nil, domains.UserSession)
	require.NoError(t, err)
	require.Len(t, history, 2)
	assert.Equal(t, "question", history[0].(*message.TextMessage).Content)
	assert.Equal(t, "reply", history[1].(*message.TextMessage).Content)

	var ledger models.Invocation
	require.NoError(t, db.NewSelect().Model(&ledger).Where("id = ?", "invoke-1").Scan(t.Context()))
	assert.Equal(t, domains.InvocationStatusSucceeded, ledger.Status)
	assert.Equal(t, domains.InvocationKindChat, ledger.Kind)
	assert.Equal(t, int64(2), ledger.LastSeq)
	require.NotNil(t, ledger.FinishedAt)

	var persisted []*models.Message
	require.NoError(t, db.NewSelect().Model(&persisted).Where("invoke_id = ?", "invoke-1").OrderExpr("seq ASC").Scan(t.Context()))
	require.Len(t, persisted, 2)
	require.NotNil(t, persisted[0].Seq)
	assert.Equal(t, int64(1), *persisted[0].Seq)
	assert.Equal(t, int64(2), *persisted[1].Seq)
}

func newUsageProviderServer(t *testing.T) *httptest.Server {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		for _, event := range []string{
			`{"type":"response.output_text.delta","delta":"reply"}`,
			`{"type":"response.completed","response":{"id":"resp_1","object":"response","model":"test-model","status":"completed","output":[],"usage":{"input_tokens":11,"input_tokens_details":{"cached_tokens":3,"cache_write_tokens":1},"output_tokens":7,"output_tokens_details":{"reasoning_tokens":2},"total_tokens":18}}}`,
		} {
			_, _ = fmt.Fprintf(w, "data: %s\n\n", event)
			flusher.Flush()
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func TestWorker_RecordsChatUsage(t *testing.T) {
	providerServer := newUsageProviderServer(t)
	worker, bus, sessionMgr, _, _, provider, db := newTestWorker(t, providerServer.URL, 1)
	session, err := sessionMgr.CreateUserSession(t.Context(), &domains.Session{
		Title:             "Chat",
		CurrentModel:      "test-model",
		CurrentProviderID: provider.ID,
	})
	require.NoError(t, err)

	chunks := make(chan queues.ConversationMessageChunk, 8)
	go worker.conversationMessageQueue.Consume(t.Context(), func(chunk queues.ConversationMessageChunk) {
		chunks <- chunk
	})

	worker.Do()
	require.NoError(t, bus.Publish(eventbus.SendConversationMessageEvent, eventbus.Payload{
		Data: eventbus.SendConversationMessage{
			InvokeID:  "invoke-usage",
			SessionID: session.ID,
			Role:      eventbus.ConversationRoleUser,
			Message:   []message.Message{message.NewTextMessage("question", message.User)},
		},
	}))

	seenUsage := false
	seenEnd := false
	deadline := time.After(3 * time.Second)
	for !seenEnd {
		select {
		case chunk := <-chunks:
			if chunk.Chunk.GetType() == message.TokenUsage {
				seenUsage = true
			}
			if chunk.Chunk.GetType() == message.AgentEnded {
				seenEnd = true
			}
		case <-deadline:
			t.Fatal("worker did not finish the invocation")
		}
	}
	assert.True(t, seenUsage)

	usageRepo := repositories.NewTokenUsageRepository(db)
	var summary *domains.SessionUsage
	require.Eventually(t, func() bool {
		var err error
		summary, err = usageRepo.SessionSummary(t.Context(), session.ID)
		return err == nil && summary.Responses == 1
	}, 3*time.Second, 10*time.Millisecond)
	assert.Equal(t, int64(18), summary.TotalTokens)
	assert.Equal(t, int64(11), summary.InputTokens)
	require.Len(t, summary.Breakdown, 1)
	assert.Equal(t, "test-model", summary.Breakdown[0].Model)

	chatRows, err := usageRepo.Summary(t.Context(), domains.UsageFilter{
		SessionID: session.ID,
		Kind:      domains.TokenUsageKindChat,
	}, domains.UsageGroupByProvider)
	require.NoError(t, err)
	require.Len(t, chatRows, 1)
	assert.Equal(t, provider.ID, chatRows[0].Key)
	assert.Equal(t, provider.ID, chatRows[0].ProviderID)
}

func TestWorker_ChatUsageFailureDoesNotLoseReply(t *testing.T) {
	providerServer := newUsageProviderServer(t)
	worker, bus, sessionMgr, _, _, provider, db := newTestWorker(t, providerServer.URL, 1)

	closedDB, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "closed.db"),
	})
	require.NoError(t, err)
	require.NoError(t, closedDB.Close())
	worker.tokenUsageRepo = repositories.NewTokenUsageRepository(closedDB)

	session, err := sessionMgr.CreateUserSession(t.Context(), &domains.Session{
		Title:             "Chat",
		CurrentModel:      "test-model",
		CurrentProviderID: provider.ID,
	})
	require.NoError(t, err)

	chunks := make(chan queues.ConversationMessageChunk, 8)
	go worker.conversationMessageQueue.Consume(t.Context(), func(chunk queues.ConversationMessageChunk) {
		chunks <- chunk
	})

	worker.Do()
	require.NoError(t, bus.Publish(eventbus.SendConversationMessageEvent, eventbus.Payload{
		Data: eventbus.SendConversationMessage{
			InvokeID:  "invoke-usage-fail",
			SessionID: session.ID,
			Role:      eventbus.ConversationRoleUser,
			Message:   []message.Message{message.NewTextMessage("question", message.User)},
		},
	}))

	seenEnd := false
	deadline := time.After(3 * time.Second)
	for !seenEnd {
		select {
		case chunk := <-chunks:
			if chunk.Chunk.GetType() == message.AgentEnded {
				seenEnd = true
			}
		case <-deadline:
			t.Fatal("worker did not finish the invocation")
		}
	}

	sessionRepo := repositories.NewSessionRepository(db)
	require.Eventually(t, func() bool {
		_, history, err := sessionRepo.GetByIDWithMessages(t.Context(), session.ID, nil, domains.UserSession)
		return err == nil && len(history) == 2
	}, 3*time.Second, 10*time.Millisecond)

	_, history, err := sessionRepo.GetByIDWithMessages(t.Context(), session.ID, nil, domains.UserSession)
	require.NoError(t, err)
	assert.Equal(t, "reply", history[1].(*message.TextMessage).Content)
}

func TestWorker_FailedInvocationCreatesNotification(t *testing.T) {
	providerServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"code":"invalid_request_error","message":"bad prompt shape","type":"invalid_request_error"}}`))
	}))
	t.Cleanup(providerServer.Close)

	worker, bus, sessionMgr, _, _, provider, db := newTestWorker(t, providerServer.URL, 1)
	session, err := sessionMgr.CreateUserSession(t.Context(), &domains.Session{
		Title:             "Chat",
		CurrentModel:      "test-model",
		CurrentProviderID: provider.ID,
	})
	require.NoError(t, err)

	chunks := make(chan queues.ConversationMessageChunk, 8)
	go worker.conversationMessageQueue.Consume(t.Context(), func(chunk queues.ConversationMessageChunk) {
		chunks <- chunk
	})

	worker.Do()
	require.NoError(t, bus.Publish(eventbus.SendConversationMessageEvent, eventbus.Payload{
		Data: eventbus.SendConversationMessage{
			InvokeID:  "invoke-failed-1",
			SessionID: session.ID,
			Role:      eventbus.ConversationRoleUser,
			Message:   []message.Message{message.NewTextMessage("question", message.User)},
		},
	}))

	seenEnd := false
	deadline := time.After(3 * time.Second)
	for !seenEnd {
		select {
		case chunk := <-chunks:
			if chunk.Chunk.GetType() == message.AgentEnded {
				seenEnd = true
			}
		case <-deadline:
			t.Fatal("worker did not finish the invocation")
		}
	}

	notificationRepo := repositories.NewNotificationRepository(db)
	var notifications []*domains.Notification
	require.Eventually(t, func() bool {
		var err error
		notifications, err = notificationRepo.List(t.Context(), domains.NotificationFilter{})
		return err == nil && len(notifications) == 1
	}, 3*time.Second, 10*time.Millisecond)
	assert.Equal(t, "conversation.failed", notifications[0].Type)

	var ledger models.Invocation
	require.NoError(t, db.NewSelect().Model(&ledger).Where("id = ?", "invoke-failed-1").Scan(t.Context()))
	assert.Equal(t, domains.InvocationStatusFailed, ledger.Status)
	assert.Contains(t, ledger.Error, "bad prompt shape")
	assert.Equal(t, domains.NotificationLevelError, notifications[0].Level)
	assert.Equal(t, "Nagare", notifications[0].Sender)
	assert.Contains(t, notifications[0].Body, "bad prompt shape")
}

func TestWorker_RejectingDuplicateInvocationMustNotCancelActiveOne(t *testing.T) {
	requestStarted := make(chan struct{}, 1)
	releaseProvider := make(chan struct{})
	providerServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestStarted <- struct{}{}
		select {
		case <-releaseProvider:
		case <-r.Context().Done():
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprint(w, "data: {\"type\":\"response.output_text.delta\",\"delta\":\"reply\"}\n\n")
	}))
	t.Cleanup(providerServer.Close)
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseProvider) }) }
	t.Cleanup(release)

	worker, _, sessionMgr, registry, _, provider, _ := newTestWorker(t, providerServer.URL, 2)
	session, err := sessionMgr.CreateUserSession(t.Context(), &domains.Session{
		Title:             "Chat",
		CurrentModel:      "test-model",
		CurrentProviderID: provider.ID,
	})
	require.NoError(t, err)

	firstDone := make(chan struct{})
	go func() {
		worker.handleSendConversationEvent(t.Context(), "stream-1", &eventbus.SendConversationMessage{
			InvokeID:  "duplicate-id",
			SessionID: session.ID,
			Message:   []message.Message{message.NewTextMessage("first", message.User)},
		})
		close(firstDone)
	}()

	select {
	case <-requestStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("first invocation did not reach provider")
	}

	registry.mu.Lock()
	firstInvocation := registry.items["duplicate-id"]
	registry.mu.Unlock()
	require.NotNil(t, firstInvocation)

	worker.handleSendConversationEvent(t.Context(), "stream-2", &eventbus.SendConversationMessage{
		InvokeID:  "duplicate-id",
		SessionID: "missing-session",
		Message:   []message.Message{message.NewTextMessage("second", message.User)},
	})

	assert.NoError(t, firstInvocation.Context.Err(), "a rejected event must not cancel the active invocation with the same ID")
	release()
	select {
	case <-firstDone:
	case <-time.After(3 * time.Second):
		t.Fatal("first invocation did not terminate")
	}
}

func TestWorker_PersistsAllMessagesAcrossToolCallTurns(t *testing.T) {
	var turn int
	var mu sync.Mutex
	providerServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		turn++
		currentTurn := turn
		mu.Unlock()

		w.Header().Set("Content-Type", "text/event-stream")
		if currentTurn == 1 {
			_, _ = fmt.Fprint(w, "data: {\"type\":\"response.output_text.delta\",\"delta\":\"checking\"}\n\n")
			_, _ = fmt.Fprint(w, "data: {\"type\":\"response.output_item.done\",\"item\":{\"type\":\"function_call\",\"call_id\":\"call-1\",\"name\":\"missing_tool\",\"arguments\":\"{}\"}}\n\n")
		} else {
			_, _ = fmt.Fprint(w, "data: {\"type\":\"response.output_text.delta\",\"delta\":\"done\"}\n\n")
		}
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
	}))
	t.Cleanup(providerServer.Close)

	worker, _, sessionMgr, _, _, provider, db := newTestWorker(t, providerServer.URL, 1)
	session, err := sessionMgr.CreateUserSession(t.Context(), &domains.Session{
		Title:             "Tool Chat",
		CurrentModel:      "test-model",
		CurrentProviderID: provider.ID,
	})
	require.NoError(t, err)

	worker.handleSendConversationEvent(t.Context(), "stream-1", &eventbus.SendConversationMessage{
		InvokeID:  "invoke-tool-turns",
		SessionID: session.ID,
		Role:      eventbus.ConversationRoleUser,
		Message:   []message.Message{message.NewTextMessage("run tool", message.User)},
	})

	_, history, err := repositories.NewSessionRepository(db).GetByIDWithMessages(t.Context(), session.ID, nil, domains.UserSession)
	require.NoError(t, err)
	require.Len(t, history, 5)
	assert.Equal(t, "run tool", history[0].(*message.TextMessage).Content)
	assert.Equal(t, "checking", history[1].(*message.TextMessage).Content)
	assert.Equal(t, message.ToolCall, history[2].GetType())
	assert.Equal(t, message.ToolCallResult, history[3].GetType())
	assert.Equal(t, "done", history[4].(*message.TextMessage).Content)
}

func TestWorker_StreamsChunksIncrementally(t *testing.T) {
	release := make(chan struct{})
	providerServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		_, _ = fmt.Fprint(w, "data: {\"type\":\"response.output_text.delta\",\"delta\":\"first\"}\n\n")
		flusher.Flush()
		<-release
		_, _ = fmt.Fprint(w, "data: {\"type\":\"response.output_text.delta\",\"delta\":\" second\"}\n\n")
		flusher.Flush()
	}))
	t.Cleanup(providerServer.Close)

	worker, bus, sessionMgr, _, _, provider, db := newTestWorker(t, providerServer.URL, 1)
	session, err := sessionMgr.CreateUserSession(t.Context(), &domains.Session{
		Title:             "Chat",
		CurrentModel:      "test-model",
		CurrentProviderID: provider.ID,
	})
	require.NoError(t, err)

	chunks := make(chan queues.ConversationMessageChunk, 16)
	go worker.conversationMessageQueue.Consume(t.Context(), func(chunk queues.ConversationMessageChunk) {
		chunks <- chunk
	})

	worker.Do()
	require.NoError(t, bus.Publish(eventbus.SendConversationMessageEvent, eventbus.Payload{
		Data: eventbus.SendConversationMessage{
			InvokeID:  "invoke-stream",
			SessionID: session.ID,
			Role:      eventbus.ConversationRoleUser,
			Message:   []message.Message{message.NewTextMessage("question", message.User)},
		},
	}))

	nextText := func() string {
		for {
			select {
			case chunk := <-chunks:
				if text, ok := chunk.Chunk.(*message.TextMessage); ok && text.Role == message.Agent {
					return text.Content
				}
			case <-time.After(5 * time.Second):
				t.Fatal("timed out waiting for chunk")
				return ""
			}
		}
	}

	assert.Equal(t, "first", nextText())

	close(release)
	assert.Equal(t, " second", nextText())

	deadline := time.After(5 * time.Second)
	for {
		select {
		case chunk := <-chunks:
			if chunk.Chunk.GetType() == message.AgentEnded {
				goto finished
			}
		case <-deadline:
			t.Fatal("worker did not finish the invocation")
		}
	}

finished:
	require.Eventually(t, func() bool {
		var ledger models.Invocation
		if err := db.NewSelect().Model(&ledger).Where("id = ?", "invoke-stream").Scan(t.Context()); err != nil {
			return false
		}
		return ledger.Status == domains.InvocationStatusSucceeded
	}, 3*time.Second, 10*time.Millisecond)
}

func TestWorker_PersistsReasoningMessages(t *testing.T) {
	providerServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		for _, event := range []string{
			`data: {"type":"response.reasoning_text.delta","delta":"hmm "}` + "\n\n",
			`data: {"type":"response.reasoning_text.delta","delta":"ok"}` + "\n\n",
			`data: {"type":"response.output_text.delta","delta":"reply"}` + "\n\n",
		} {
			_, _ = fmt.Fprint(w, event)
			flusher.Flush()
		}
	}))
	t.Cleanup(providerServer.Close)

	worker, bus, sessionMgr, _, _, provider, db := newTestWorker(t, providerServer.URL, 1)
	session, err := sessionMgr.CreateUserSession(t.Context(), &domains.Session{
		Title:             "Chat",
		CurrentModel:      "test-model",
		CurrentProviderID: provider.ID,
	})
	require.NoError(t, err)

	chunks := make(chan queues.ConversationMessageChunk, 16)
	go worker.conversationMessageQueue.Consume(t.Context(), func(chunk queues.ConversationMessageChunk) {
		chunks <- chunk
	})

	worker.Do()
	require.NoError(t, bus.Publish(eventbus.SendConversationMessageEvent, eventbus.Payload{
		Data: eventbus.SendConversationMessage{
			InvokeID:  "invoke-reasoning",
			SessionID: session.ID,
			Role:      eventbus.ConversationRoleUser,
			Message:   []message.Message{message.NewTextMessage("question", message.User)},
		},
	}))

	deadline := time.After(5 * time.Second)
loop:
	for {
		select {
		case chunk := <-chunks:
			if chunk.Chunk.GetType() == message.AgentEnded {
				break loop
			}
		case <-deadline:
			t.Fatal("worker did not finish the invocation")
		}
	}

	var history []message.Message
	require.Eventually(t, func() bool {
		_, msgs, err := repositories.NewSessionRepository(db).GetByIDWithMessages(t.Context(), session.ID, nil, domains.UserSession)
		if err != nil {
			return false
		}
		history = msgs
		return len(msgs) == 3
	}, 2*time.Second, 10*time.Millisecond)
	assert.Equal(t, "question", history[0].(*message.TextMessage).Content)
	assert.Equal(t, message.Reasoning, history[1].GetType())
	assert.Equal(t, "hmm ok", history[1].(*message.ReasoningMessage).Content)
	assert.Equal(t, "reply", history[2].(*message.TextMessage).Content)
}
