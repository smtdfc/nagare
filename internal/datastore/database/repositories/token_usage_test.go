package repositories

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

func newTokenUsageTestRepository(t *testing.T) (*TokenUsageRepository, *SessionRepository, *bun.DB) {
	t.Helper()

	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	return NewTokenUsageRepository(db), NewSessionRepository(db), db
}

func seedTokenUsageSessions(t *testing.T, sessions *SessionRepository) (string, string) {
	t.Helper()

	first := &domains.Session{Title: "First", Type: domains.UserSession}
	require.NoError(t, sessions.Create(context.Background(), first))
	second := &domains.Session{Title: "Second", Type: domains.UserSession}
	require.NoError(t, sessions.Create(context.Background(), second))

	return first.ID, second.ID
}

func TestTokenUsageRepository_SummaryGroups(t *testing.T) {
	repo, sessions, db := newTokenUsageTestRepository(t)
	ctx := context.Background()
	firstID, secondID := seedTokenUsageSessions(t, sessions)

	providerRepo := NewModelProviderRepository(db)
	createdA := &domains.ModelProvider{Name: "Groq", BaseURL: "https://api.groq.com/openai/v1", APIKey: "key", Compatible: domains.OpenAI}
	require.NoError(t, providerRepo.Create(ctx, createdA))
	createdB := &domains.ModelProvider{Name: "OpenRouter", BaseURL: "https://openrouter.ai/api/v1", APIKey: "key", Compatible: domains.OpenAI}
	require.NoError(t, providerRepo.Create(ctx, createdB))
	providerA := createdA.ID
	providerB := createdB.ID
	day1Morning := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	day1Evening := time.Date(2026, 12, 1, 20, 0, 0, 0, time.UTC)
	day2 := time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)

	require.NoError(t, repo.CreateBatch(ctx, []*domains.TokenUsage{
		{
			SessionID: firstID, InvokeID: "invoke-1", ProviderID: providerA,
			Model: "model-a", Kind: domains.TokenUsageKindChat, Status: "completed",
			InputTokens: 60, CachedTokens: 10, OutputTokens: 40, ReasoningTokens: 5, TotalTokens: 100,
			CreatedAt: day1Morning,
		},
		{
			SessionID: firstID, InvokeID: "invoke-2", ProviderID: providerA,
			Model: "model-a", Kind: domains.TokenUsageKindChat, Status: "completed",
			InputTokens: 30, OutputTokens: 20, TotalTokens: 50,
			CreatedAt: day1Evening,
		},
		{
			SessionID: secondID, InvokeID: "invoke-3", ProviderID: providerB,
			Model: "model-b", Kind: domains.TokenUsageKindCompaction, Status: "completed",
			InputTokens: 200, OutputTokens: 100, TotalTokens: 300,
			CreatedAt: day2,
		},
	}))

	byDay, err := repo.Summary(ctx, domains.UsageFilter{}, domains.UsageGroupByDay)
	require.NoError(t, err)
	require.Len(t, byDay, 2)
	assert.Equal(t, "2026-12-01", byDay[0].Key)
	assert.Equal(t, int64(150), byDay[0].TotalTokens)
	assert.Equal(t, int64(2), byDay[0].Responses)
	assert.Equal(t, "2026-12-02", byDay[1].Key)
	assert.Equal(t, int64(300), byDay[1].TotalTokens)

	byModel, err := repo.Summary(ctx, domains.UsageFilter{}, domains.UsageGroupByModel)
	require.NoError(t, err)
	require.Len(t, byModel, 2)
	assert.Equal(t, "model-a", byModel[0].Key)
	assert.Equal(t, "model-a", byModel[0].Model)
	assert.Equal(t, int64(150), byModel[0].TotalTokens)
	assert.Equal(t, int64(90), byModel[0].InputTokens)
	assert.Equal(t, int64(10), byModel[0].CachedTokens)
	assert.Equal(t, "model-b", byModel[1].Key)

	byProvider, err := repo.Summary(ctx, domains.UsageFilter{}, domains.UsageGroupByProvider)
	require.NoError(t, err)
	require.Len(t, byProvider, 2)
	foundProviderA := false
	for _, row := range byProvider {
		if row.ProviderID == providerA {
			foundProviderA = true
			assert.Equal(t, providerA, row.Key)
			assert.Equal(t, "Groq", row.ProviderName)
			assert.Equal(t, int64(150), row.TotalTokens)
		}
		if row.ProviderID == providerB {
			assert.Equal(t, "OpenRouter", row.ProviderName)
		}
	}
	assert.True(t, foundProviderA)

	bySession, err := repo.Summary(ctx, domains.UsageFilter{}, domains.UsageGroupBySession)
	require.NoError(t, err)
	require.Len(t, bySession, 2)
	foundFirst := false
	for _, row := range bySession {
		if row.SessionID == firstID {
			foundFirst = true
			assert.Equal(t, firstID, row.Key)
			assert.Equal(t, "First", row.SessionTitle)
			assert.Equal(t, int64(150), row.TotalTokens)
			assert.Equal(t, int64(2), row.Responses)
		}
	}
	assert.True(t, foundFirst)

	compactionOnly, err := repo.Summary(ctx, domains.UsageFilter{Kind: domains.TokenUsageKindCompaction}, domains.UsageGroupByKind)
	require.NoError(t, err)
	require.Len(t, compactionOnly, 1)
	assert.Equal(t, domains.TokenUsageKindCompaction, compactionOnly[0].Key)
	assert.Equal(t, int64(300), compactionOnly[0].TotalTokens)

	from := day2
	to := day2.Add(time.Hour)
	day2Only, err := repo.Summary(ctx, domains.UsageFilter{From: &from, To: &to}, domains.UsageGroupByDay)
	require.NoError(t, err)
	require.Len(t, day2Only, 1)
	assert.Equal(t, int64(300), day2Only[0].TotalTokens)

	_, err = repo.Summary(ctx, domains.UsageFilter{}, "banana")
	assert.Error(t, err)
}

func TestTokenUsageRepository_SessionSummary(t *testing.T) {
	repo, sessions, _ := newTokenUsageTestRepository(t)
	ctx := context.Background()
	firstID, _ := seedTokenUsageSessions(t, sessions)

	require.NoError(t, repo.CreateBatch(ctx, []*domains.TokenUsage{
		{
			SessionID: firstID, InvokeID: "invoke-1", ProviderID: "11111111-1111-1111-1111-111111111111",
			Model: "model-a", Kind: domains.TokenUsageKindChat, Status: "completed",
			InputTokens: 60, OutputTokens: 40, TotalTokens: 100,
		},
		{
			SessionID: firstID, InvokeID: "invoke-1", ProviderID: "11111111-1111-1111-1111-111111111111",
			Model: "model-b", Kind: domains.TokenUsageKindChat, Status: "completed",
			InputTokens: 10, OutputTokens: 5, TotalTokens: 15,
		},
	}))

	summary, err := repo.SessionSummary(ctx, firstID)
	require.NoError(t, err)
	assert.Equal(t, firstID, summary.SessionID)
	assert.Equal(t, int64(115), summary.TotalTokens)
	assert.Equal(t, int64(70), summary.InputTokens)
	assert.Equal(t, int64(2), summary.Responses)
	require.Len(t, summary.Breakdown, 2)
	assert.Equal(t, "model-a", summary.Breakdown[0].Model)
	assert.Equal(t, int64(100), summary.Breakdown[0].TotalTokens)

	empty, err := repo.SessionSummary(ctx, "99999999-9999-9999-9999-999999999999")
	require.NoError(t, err)
	assert.Equal(t, int64(0), empty.TotalTokens)
	assert.Empty(t, empty.Breakdown)
}
