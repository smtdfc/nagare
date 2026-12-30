package services

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/mappers"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestUsageService(t *testing.T) (*UsageService, *repositories.TokenUsageRepository, *repositories.SessionRepository) {
	t.Helper()

	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	usageRepo := repositories.NewTokenUsageRepository(db)
	sessionRepo := repositories.NewSessionRepository(db)
	return NewUsageService(usageRepo, sessionRepo, mappers.NewUsageMapper(), logger.NewLogger()), usageRepo, sessionRepo
}

func seedUsageSession(t *testing.T, sessions *repositories.SessionRepository) string {
	t.Helper()

	session := &domains.Session{Title: "Chat", Type: domains.UserSession}
	require.NoError(t, sessions.Create(context.Background(), session))
	return session.ID
}

func TestUsageService_SummaryValidation(t *testing.T) {
	service, _, _ := newTestUsageService(t)
	ctx := context.Background()

	_, err := service.Summary(ctx, &rest.GetUsageSummaryRequest{From: "not-a-date"})
	assert.ErrorIs(t, err, apperrors.ErrBadRequest)

	_, err = service.Summary(ctx, &rest.GetUsageSummaryRequest{
		From: "2026-12-15T00:00:00Z",
		To:   "2026-12-01T00:00:00Z",
	})
	assert.ErrorIs(t, err, apperrors.ErrBadRequest)

	_, err = service.Summary(ctx, &rest.GetUsageSummaryRequest{GroupBy: "banana"})
	assert.ErrorIs(t, err, apperrors.ErrBadRequest)
}

func TestUsageService_SummaryAndSessionUsage(t *testing.T) {
	service, usageRepo, sessions := newTestUsageService(t)
	ctx := context.Background()
	sessionID := seedUsageSession(t, sessions)

	require.NoError(t, usageRepo.CreateBatch(ctx, []*domains.TokenUsage{
		{
			SessionID: sessionID, InvokeID: "invoke-1", ProviderID: "11111111-1111-1111-1111-111111111111",
			Model: "model-a", Kind: domains.TokenUsageKindChat, Status: "completed",
			InputTokens: 60, OutputTokens: 40, TotalTokens: 100,
			CreatedAt: time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC),
		},
		{
			SessionID: sessionID, InvokeID: "invoke-2", ProviderID: "11111111-1111-1111-1111-111111111111",
			Model: "model-b", Kind: domains.TokenUsageKindCompaction, Status: "completed",
			InputTokens: 20, OutputTokens: 10, TotalTokens: 30,
			CreatedAt: time.Date(2026, 12, 11, 8, 0, 0, 0, time.UTC),
		},
	}))

	response, err := service.Summary(ctx, &rest.GetUsageSummaryRequest{
		From:      "2026-12-01T00:00:00Z",
		To:        "2026-12-31T23:59:59Z",
		GroupBy:   "model",
		SessionID: sessionID,
	})
	require.NoError(t, err)
	require.Len(t, response.Rows, 2)
	assert.Equal(t, "model-a", response.Rows[0].Key)
	assert.Equal(t, "model-a", response.Rows[0].Model)
	assert.Equal(t, int64(100), response.Rows[0].TotalTokens)
	assert.Equal(t, "model-b", response.Rows[1].Key)

	sessionUsage, err := service.SessionUsage(ctx, sessionID)
	require.NoError(t, err)
	assert.Equal(t, sessionID, sessionUsage.SessionID)
	assert.Equal(t, int64(130), sessionUsage.TotalTokens)
	assert.Equal(t, int64(2), sessionUsage.Responses)
	require.Len(t, sessionUsage.Breakdown, 2)
	assert.Equal(t, "model-a", sessionUsage.Breakdown[0].Model)

	_, err = service.SessionUsage(ctx, "99999999-9999-9999-9999-999999999999")
	assert.ErrorIs(t, err, apperrors.ErrSessionNotFound)
}
