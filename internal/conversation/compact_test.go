package conversation

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database/models"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/eventbus"
	"github.com/nagare-agent/nagare/v2/internal/queues"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newCompactProviderServer(t *testing.T) *httptest.Server {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		for _, delta := range []string{"Summary", " done."} {
			_, _ = fmt.Fprintf(w, "data: {\"type\":\"response.output_text.delta\",\"delta\":%q}\n\n", delta)
			flusher.Flush()
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func newCompactUsageProviderServer(t *testing.T) *httptest.Server {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		for _, event := range []string{
			`{"type":"response.output_text.delta","delta":"Summary"}`,
			`{"type":"response.completed","response":{"id":"resp_1","object":"response","model":"test-model","status":"completed","output":[],"usage":{"input_tokens":11,"input_tokens_details":{"cached_tokens":3,"cache_write_tokens":1},"output_tokens":7,"output_tokens_details":{"reasoning_tokens":2},"total_tokens":18}}}`,
		} {
			_, _ = fmt.Fprintf(w, "data: %s\n\n", event)
			flusher.Flush()
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func TestWorker_CompactConversationRecordsUsage(t *testing.T) {
	providerServer := newCompactUsageProviderServer(t)
	worker, bus, sessionMgr, _, _, provider, db := newTestWorker(t, providerServer.URL, 1)
	ctx := t.Context()

	session, err := sessionMgr.CreateUserSession(ctx, &domains.Session{
		Title:             "Chat",
		CurrentModel:      "test-model",
		CurrentProviderID: provider.ID,
	})
	require.NoError(t, err)

	batch := make([]message.Message, 0, 15)
	for i := 0; i < 15; i++ {
		role := message.Agent
		if i%2 == 0 {
			role = message.User
		}
		batch = append(batch, message.NewTextMessage(fmt.Sprintf("message-%d", i), role))
	}
	require.NoError(t, repositories.NewMessageRepository(db).CreateBatch(ctx, session.ID, batch))

	chunks := make(chan queues.ConversationMessageChunk, 16)
	go worker.conversationMessageQueue.Consume(ctx, func(chunk queues.ConversationMessageChunk) {
		chunks <- chunk
	})

	worker.Do()
	require.NoError(t, bus.Publish(eventbus.CompactConversationEvent, eventbus.Payload{
		Data: eventbus.CompactConversation{InvokeID: "compact-usage", SessionID: session.ID},
	}))

	ended := false
	deadline := time.After(5 * time.Second)
	for !ended {
		select {
		case chunk := <-chunks:
			if chunk.Chunk.GetType() == message.AgentEnded {
				require.True(t, chunk.Chunk.(*message.AgentEndedMessage).IsSuccess)
				ended = true
			}
		case <-deadline:
			t.Fatal("compact did not finish")
		}
	}

	usageRepo := repositories.NewTokenUsageRepository(db)
	rows, err := usageRepo.Summary(ctx, domains.UsageFilter{
		SessionID: session.ID,
		Kind:      domains.TokenUsageKindCompaction,
	}, domains.UsageGroupByProvider)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, provider.ID, rows[0].Key)
	assert.Equal(t, provider.ID, rows[0].ProviderID)
	assert.Equal(t, int64(11), rows[0].InputTokens)
	assert.Equal(t, int64(3), rows[0].CachedTokens)
	assert.Equal(t, int64(1), rows[0].CacheWriteTokens)
	assert.Equal(t, int64(7), rows[0].OutputTokens)
	assert.Equal(t, int64(2), rows[0].ReasoningTokens)
	assert.Equal(t, int64(18), rows[0].TotalTokens)
	assert.Equal(t, int64(1), rows[0].Responses)
}

func TestWorker_CompactConversationArchivedMessagesRemainSearchable(t *testing.T) {
	providerServer := newCompactProviderServer(t)
	worker, bus, sessionMgr, _, _, provider, db := newTestWorker(t, providerServer.URL, 1)
	ctx := t.Context()

	session, err := sessionMgr.CreateUserSession(ctx, &domains.Session{
		Title:             "Chat",
		CurrentModel:      "test-model",
		CurrentProviderID: provider.ID,
	})
	require.NoError(t, err)

	batch := make([]message.Message, 0, 15)
	for i := 0; i < 15; i++ {
		role := message.Agent
		if i%2 == 0 {
			role = message.User
		}
		content := fmt.Sprintf("message-%d", i)
		if i == 1 {
			content = "the phrasewolf sleeps under quasar light"
		}
		batch = append(batch, message.NewTextMessage(content, role))
	}
	require.NoError(t, repositories.NewMessageRepository(db).CreateBatch(ctx, session.ID, batch))
	promotedPhraseID := batch[1].GetID()

	chunks := make(chan queues.ConversationMessageChunk, 16)
	go worker.conversationMessageQueue.Consume(ctx, func(chunk queues.ConversationMessageChunk) {
		chunks <- chunk
	})

	worker.Do()
	require.NoError(t, bus.Publish(eventbus.CompactConversationEvent, eventbus.Payload{
		Data: eventbus.CompactConversation{InvokeID: "compact-archive-1", SessionID: session.ID},
	}))

	ended := false
	deadline := time.After(5 * time.Second)
	for !ended {
		select {
		case chunk := <-chunks:
			if chunk.Chunk.GetType() == message.AgentEnded {
				require.True(t, chunk.Chunk.(*message.AgentEndedMessage).IsSuccess)
				ended = true
			}
		case <-deadline:
			t.Fatal("compact did not finish")
		}
	}

	recent, err := repositories.NewSessionRepository(db).GetRecentMessages(ctx, session.ID, 50)
	require.NoError(t, err)
	for _, msg := range recent {
		assert.NotEqual(t, promotedPhraseID, msg.GetID(), "compacted message must leave the invoke window")
	}

	hits, err := repositories.NewMessageRepository(db).SearchMemory(ctx, domains.MemoryFilter{Query: "phrasewolf"})
	require.NoError(t, err)
	require.Len(t, hits, 1)
	assert.Equal(t, promotedPhraseID, hits[0].MessageID)
}

func TestWorker_CompactConversationKeepsToolPromotions(t *testing.T) {
	providerServer := newCompactProviderServer(t)
	worker, bus, sessionMgr, _, _, provider, db := newTestWorker(t, providerServer.URL, 1)
	ctx := t.Context()

	session, err := sessionMgr.CreateUserSession(ctx, &domains.Session{
		Title:             "Chat",
		CurrentModel:      "test-model",
		CurrentProviderID: provider.ID,
	})
	require.NoError(t, err)

	promote := message.NewToolPromoteMessage([]string{"read_file"})
	batch := []message.Message{
		message.NewTextMessage("message-0 quasarphrase", message.User),
		promote,
	}
	for i := 1; i < 15; i++ {
		role := message.Agent
		if i%2 == 0 {
			role = message.User
		}
		batch = append(batch, message.NewTextMessage(fmt.Sprintf("message-%d", i), role))
	}
	require.NoError(t, repositories.NewMessageRepository(db).CreateBatch(ctx, session.ID, batch))
	compactedTextID := batch[0].GetID()

	chunks := make(chan queues.ConversationMessageChunk, 16)
	go worker.conversationMessageQueue.Consume(ctx, func(chunk queues.ConversationMessageChunk) {
		chunks <- chunk
	})

	worker.Do()
	require.NoError(t, bus.Publish(eventbus.CompactConversationEvent, eventbus.Payload{
		Data: eventbus.CompactConversation{InvokeID: "compact-promote-1", SessionID: session.ID},
	}))

	ended := false
	deadline := time.After(5 * time.Second)
	for !ended {
		select {
		case chunk := <-chunks:
			if chunk.Chunk.GetType() == message.AgentEnded {
				require.True(t, chunk.Chunk.(*message.AgentEndedMessage).IsSuccess)
				ended = true
			}
		case <-deadline:
			t.Fatal("compact did not finish")
		}
	}

	recent, err := repositories.NewSessionRepository(db).GetRecentMessages(ctx, session.ID, 50)
	require.NoError(t, err)

	foundPromote := false
	for _, msg := range recent {
		if msg.GetID() == promote.GetID() {
			foundPromote = true
			assert.Equal(t, []string{"read_file"}, msg.(*message.ToolPromoteMessage).Tools)
		}
		assert.NotEqual(t, compactedTextID, msg.GetID(), "compacted text must be archived")
	}
	assert.True(t, foundPromote, "tool promotion must survive compaction")

	hits, err := repositories.NewMessageRepository(db).SearchMemory(ctx, domains.MemoryFilter{Query: "quasarphrase"})
	require.NoError(t, err)
	require.Len(t, hits, 1)
	assert.Equal(t, compactedTextID, hits[0].MessageID)
}

func TestWorker_CompactConversation(t *testing.T) {
	providerServer := newCompactProviderServer(t)
	worker, bus, sessionMgr, _, _, provider, db := newTestWorker(t, providerServer.URL, 1)
	ctx := t.Context()

	session, err := sessionMgr.CreateUserSession(ctx, &domains.Session{
		Title:             "Chat",
		CurrentModel:      "test-model",
		CurrentProviderID: provider.ID,
	})
	require.NoError(t, err)

	batch := make([]message.Message, 0, 15)
	for i := 0; i < 15; i++ {
		role := message.Agent
		if i%2 == 0 {
			role = message.User
		}
		batch = append(batch, message.NewTextMessage(fmt.Sprintf("message-%d", i), role))
	}
	require.NoError(t, repositories.NewMessageRepository(db).CreateBatch(ctx, session.ID, batch))

	chunks := make(chan queues.ConversationMessageChunk, 16)
	go worker.conversationMessageQueue.Consume(ctx, func(chunk queues.ConversationMessageChunk) {
		chunks <- chunk
	})

	worker.Do()
	require.NoError(t, bus.Publish(eventbus.CompactConversationEvent, eventbus.Payload{
		Data: eventbus.CompactConversation{InvokeID: "compact-1", SessionID: session.ID},
	}))

	started := false
	ended := false
	deadline := time.After(5 * time.Second)
	for !ended {
		select {
		case chunk := <-chunks:
			switch chunk.Chunk.GetType() {
			case message.AgentStarted:
				started = true
			case message.AgentEnded:
				ended = true
				assert.True(t, chunk.Chunk.(*message.AgentEndedMessage).IsSuccess)
			}
		case <-deadline:
			t.Fatal("compact did not finish")
		}
	}
	assert.True(t, started)

	_, history, err := repositories.NewSessionRepository(db).GetByIDWithMessages(ctx, session.ID, nil, domains.UserSession)
	require.NoError(t, err)
	require.Len(t, history, 11)

	summary, ok := history[len(history)-1].(*message.TextMessage)
	require.True(t, ok)
	assert.Equal(t, message.System, summary.Role)
	assert.Contains(t, summary.Content, "[Conversation summary]")
	assert.Contains(t, summary.Content, "Summary done.")
	assert.Equal(t, "message-5", history[0].(*message.TextMessage).Content)

	var ledger models.Invocation
	require.NoError(t, db.NewSelect().Model(&ledger).Where("session = ?", session.ID).Scan(ctx))
	assert.Equal(t, "compact-1", ledger.ID)
	assert.Equal(t, domains.InvocationKindCompaction, ledger.Kind)
	assert.Equal(t, domains.InvocationStatusSucceeded, ledger.Status)
}

func TestWorker_CompactConversationProviderError(t *testing.T) {
	providerServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"code":"context_length_exceeded","message":"too many tokens","type":"invalid_request_error"}}`))
	}))
	t.Cleanup(providerServer.Close)

	worker, bus, sessionMgr, _, _, provider, db := newTestWorker(t, providerServer.URL, 1)
	ctx := t.Context()

	session, err := sessionMgr.CreateUserSession(ctx, &domains.Session{
		Title:             "Chat",
		CurrentModel:      "test-model",
		CurrentProviderID: provider.ID,
	})
	require.NoError(t, err)

	batch := make([]message.Message, 0, 15)
	for i := 0; i < 15; i++ {
		role := message.Agent
		if i%2 == 0 {
			role = message.User
		}
		batch = append(batch, message.NewTextMessage(fmt.Sprintf("message-%d", i), role))
	}
	require.NoError(t, repositories.NewMessageRepository(db).CreateBatch(ctx, session.ID, batch))

	chunks := make(chan queues.ConversationMessageChunk, 16)
	go worker.conversationMessageQueue.Consume(ctx, func(chunk queues.ConversationMessageChunk) {
		chunks <- chunk
	})

	worker.Do()
	require.NoError(t, bus.Publish(eventbus.CompactConversationEvent, eventbus.Payload{
		Data: eventbus.CompactConversation{InvokeID: "compact-bad-request", SessionID: session.ID},
	}))

	deadline := time.After(5 * time.Second)
	for {
		select {
		case chunk := <-chunks:
			if chunk.Chunk.GetType() == message.AgentInvocationError {
				errText := chunk.Chunk.(*message.AgentInvocationErrorMessage).Error
				assert.Contains(t, errText, apperrors.ErrCompactConversationFailed.Error())
				assert.Contains(t, errText, "context_length_exceeded")
				assert.Contains(t, errText, "too many tokens")
				return
			}
		case <-deadline:
			t.Fatal("compact did not fail fast")
		}
	}
}

func TestWorker_CompactConversationTooShort(t *testing.T) {
	providerServer := newCompactProviderServer(t)
	worker, bus, sessionMgr, _, _, provider, db := newTestWorker(t, providerServer.URL, 1)
	ctx := t.Context()

	session, err := sessionMgr.CreateUserSession(ctx, &domains.Session{
		Title:             "Chat",
		CurrentModel:      "test-model",
		CurrentProviderID: provider.ID,
	})
	require.NoError(t, err)

	batch := []message.Message{
		message.NewTextMessage("one", message.User),
		message.NewTextMessage("two", message.Agent),
		message.NewTextMessage("three", message.Agent),
	}
	require.NoError(t, repositories.NewMessageRepository(db).CreateBatch(ctx, session.ID, batch))

	chunks := make(chan queues.ConversationMessageChunk, 16)
	go worker.conversationMessageQueue.Consume(ctx, func(chunk queues.ConversationMessageChunk) {
		chunks <- chunk
	})

	worker.Do()
	require.NoError(t, bus.Publish(eventbus.CompactConversationEvent, eventbus.Payload{
		Data: eventbus.CompactConversation{InvokeID: "compact-short", SessionID: session.ID},
	}))

	deadline := time.After(5 * time.Second)
	for {
		select {
		case chunk := <-chunks:
			if chunk.Chunk.GetType() == message.AgentInvocationError {
				assert.Equal(t, apperrors.ErrNothingToCompact.Error(), chunk.Chunk.(*message.AgentInvocationErrorMessage).Error)
				return
			}
		case <-deadline:
			t.Fatal("compact did not fail fast")
		}
	}
}
