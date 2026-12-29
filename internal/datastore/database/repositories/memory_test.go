package repositories

import (
	"context"
	"fmt"
	"testing"

	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMessageRepository_SearchMemoryFindsNewMessage(t *testing.T) {
	repo, _, sessionID := newMessageTestRepository(t)
	ctx := context.Background()

	target := message.NewTextMessage("the rocket launches at dawn", message.User)
	require.NoError(t, repo.CreateBatch(ctx, sessionID, []message.Message{
		message.NewTextMessage("unrelated content here", message.Agent),
		target,
	}))

	hits, err := repo.SearchMemory(ctx, domains.MemoryFilter{Query: "rocket dawn"})
	require.NoError(t, err)
	require.Len(t, hits, 1)
	assert.Equal(t, target.GetID(), hits[0].MessageID)
	assert.Equal(t, sessionID, hits[0].SessionID)
	assert.Equal(t, "Chat", hits[0].SessionTitle)
	assert.Equal(t, string(message.Text), hits[0].Type)
	assert.Equal(t, "user", hits[0].Role)
	assert.Contains(t, hits[0].Snippet, "rocket")
}

func TestMessageRepository_SearchMemoryVietnameseDiacritics(t *testing.T) {
	repo, _, sessionID := newMessageTestRepository(t)
	ctx := context.Background()

	require.NoError(t, repo.CreateBatch(ctx, sessionID, []message.Message{
		message.NewTextMessage("tiếng Việt không dấu vẫn tìm được", message.User),
	}))

	for _, query := range []string{"tieng viet", "tiếng Việt", "TIẾNG VIỆT"} {
		hits, err := repo.SearchMemory(ctx, domains.MemoryFilter{Query: query})
		require.NoError(t, err, query)
		assert.Len(t, hits, 1, query)
	}
}

func TestMessageRepository_ArchivedMessageStillSearchable(t *testing.T) {
	repo, sessionRepo, sessionID := newMessageTestRepository(t)
	ctx := context.Background()

	original := message.NewTextMessage("quasar nebula quasar", message.User)
	batch := []message.Message{original}
	for i := 0; i < 5; i++ {
		batch = append(batch, message.NewTextMessage(fmt.Sprintf("filler %d", i), message.Agent))
	}
	require.NoError(t, repo.CreateBatch(ctx, sessionID, batch))

	require.NoError(t, repo.ArchiveByIDs(ctx, []string{original.GetID()}))

	recent, err := sessionRepo.GetRecentMessages(ctx, sessionID, 10)
	require.NoError(t, err)
	for _, msg := range recent {
		assert.NotEqual(t, original.GetID(), msg.GetID(), "archived message must leave the invoke window")
	}

	_, history, err := sessionRepo.GetByIDWithMessages(ctx, sessionID, nil, domains.UserSession)
	require.NoError(t, err)
	for _, msg := range history {
		assert.NotEqual(t, original.GetID(), msg.GetID(), "archived message must leave UI history")
	}

	hits, err := repo.SearchMemory(ctx, domains.MemoryFilter{Query: "quasar nebula"})
	require.NoError(t, err)
	require.Len(t, hits, 1)
	assert.Equal(t, original.GetID(), hits[0].MessageID)
}

func TestMessageRepository_GetContextAround(t *testing.T) {
	repo, _, sessionID := newMessageTestRepository(t)
	ctx := context.Background()

	messages := make([]message.Message, 5)
	for i := range messages {
		messages[i] = message.NewTextMessage(fmt.Sprintf("m%d", i), message.User)
	}
	require.NoError(t, repo.CreateBatch(ctx, sessionID, messages))

	contents := func(msgs []message.Message) []string {
		out := make([]string, len(msgs))
		for i, msg := range msgs {
			out[i] = msg.(*message.TextMessage).Content
		}
		return out
	}

	middle, err := repo.GetContextAround(ctx, messages[2].GetID(), 2, 1)
	require.NoError(t, err)
	assert.Equal(t, []string{"m0", "m1", "m2", "m3"}, contents(middle))

	first, err := repo.GetContextAround(ctx, messages[0].GetID(), 2, 1)
	require.NoError(t, err)
	assert.Equal(t, []string{"m0", "m1"}, contents(first))

	last, err := repo.GetContextAround(ctx, messages[4].GetID(), 1, 2)
	require.NoError(t, err)
	assert.Equal(t, []string{"m3", "m4"}, contents(last))

	_, err = repo.GetContextAround(ctx, "missing-id", 1, 1)
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestMessageRepository_SearchMemorySpecialCharacters(t *testing.T) {
	repo, _, sessionID := newMessageTestRepository(t)
	ctx := context.Background()

	require.NoError(t, repo.CreateBatch(ctx, sessionID, []message.Message{
		message.NewTextMessage("tieng viet hello", message.User),
	}))

	for _, query := range []string{`" OR * (tieng)`, `a"b`, `!!! ***`, `tieng)))(((`} {
		_, err := repo.SearchMemory(ctx, domains.MemoryFilter{Query: query})
		assert.NoError(t, err, query)
	}

	hits, err := repo.SearchMemory(ctx, domains.MemoryFilter{Query: `" OR * (tieng)`})
	require.NoError(t, err)
	assert.Empty(t, hits, "quoted special tokens must not widen the match")

	empty, err := repo.SearchMemory(ctx, domains.MemoryFilter{Query: "   "})
	require.NoError(t, err)
	assert.Empty(t, empty)
}

func TestMessageRepository_GetLatestSummary(t *testing.T) {
	repo, _, sessionID := newMessageTestRepository(t)
	ctx := context.Background()

	require.NoError(t, repo.CreateBatch(ctx, sessionID, []message.Message{
		message.NewTextMessage(message.ConversationSummaryPrefix+"\n\nUser likes purple tea.", message.System),
		message.NewTextMessage("later question", message.User),
	}))

	summary, err := repo.GetLatestSummary(ctx, sessionID)
	require.NoError(t, err)
	assert.Equal(t, "User likes purple tea.", summary)

	missing, err := repo.GetLatestSummary(ctx, "missing-session")
	require.NoError(t, err)
	assert.Empty(t, missing)
}

func TestSessionRepository_SearchSessions(t *testing.T) {
	repo, sessionRepo, sessionID := newMessageTestRepository(t)
	ctx := context.Background()

	other := &domains.Session{Title: "Cooking plans", Type: domains.UserSession}
	require.NoError(t, sessionRepo.Create(ctx, other))
	require.NoError(t, repo.CreateBatch(ctx, other.ID, []message.Message{
		message.NewTextMessage("sourdough starter feeding schedule", message.User),
	}))

	byTitle, err := sessionRepo.SearchSessions(ctx, "Chat", 10)
	require.NoError(t, err)
	require.Len(t, byTitle, 1)
	assert.Equal(t, sessionID, byTitle[0].ID)

	byContent, err := sessionRepo.SearchSessions(ctx, "sourdough", 10)
	require.NoError(t, err)
	require.Len(t, byContent, 1)
	assert.Equal(t, other.ID, byContent[0].ID)
	assert.Equal(t, "Cooking plans", byContent[0].Title)
}
