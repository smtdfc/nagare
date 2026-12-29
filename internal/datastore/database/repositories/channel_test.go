package repositories

import (
	"context"
	"testing"

	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChannelRepository_CreateGetFindAndUpdate(t *testing.T) {
	sessionRepo, db := newSessionTestRepository(t)
	repo := NewChannelRepository(db)
	ctx := context.Background()

	session := &domains.Session{
		Title:    "telegram:42",
		Type:     domains.PluginSession,
		PluginID: "plugin-1",
	}
	require.NoError(t, sessionRepo.Create(ctx, session))

	channel := &domains.Channel{
		SessionID:     session.ID,
		PluginID:      "plugin-1",
		ExternalID:    "telegram:42",
		IsActive:      true,
		AllowMessages: true,
	}
	require.NoError(t, repo.Create(ctx, channel))
	require.NotEmpty(t, channel.ID)

	bySession, err := repo.GetBySessionID(ctx, session.ID)
	require.NoError(t, err)
	assert.Equal(t, channel.ID, bySession.ID)
	assert.Equal(t, "telegram:42", bySession.ExternalID)
	assert.Equal(t, "telegram:42", bySession.SessionTitle)

	found, err := repo.FindByPluginAndExternalID(ctx, "plugin-1", "telegram:42")
	require.NoError(t, err)
	assert.Equal(t, session.ID, found.SessionID)

	_, err = repo.FindByPluginAndExternalID(ctx, "plugin-1", "telegram:404")
	assert.ErrorIs(t, err, ErrNotFound)

	bySession.IsActive = false
	bySession.AllowMessages = false
	require.NoError(t, repo.Update(ctx, bySession))

	updated, err := repo.GetByID(ctx, channel.ID)
	require.NoError(t, err)
	assert.False(t, updated.IsActive)
	assert.False(t, updated.AllowMessages)

	assert.Error(t, repo.Create(ctx, &domains.Channel{SessionID: session.ID, PluginID: "plugin-1"}))
}

func TestChannelRepository_ListAndDeleteBySessionID(t *testing.T) {
	sessionRepo, db := newSessionTestRepository(t)
	repo := NewChannelRepository(db)
	ctx := context.Background()

	first := &domains.Session{Title: "one", Type: domains.UserSession}
	second := &domains.Session{Title: "two", Type: domains.UserSession}
	require.NoError(t, sessionRepo.Create(ctx, first))
	require.NoError(t, sessionRepo.Create(ctx, second))
	require.NoError(t, repo.Create(ctx, &domains.Channel{SessionID: first.ID, IsActive: true, AllowMessages: true}))
	require.NoError(t, repo.Create(ctx, &domains.Channel{SessionID: second.ID, IsActive: true, AllowMessages: true}))

	listed, err := repo.List(ctx)
	require.NoError(t, err)
	require.Len(t, listed, 2)
	assert.Equal(t, "one", listed[0].SessionTitle)
	assert.Equal(t, "two", listed[1].SessionTitle)

	require.NoError(t, repo.DeleteBySessionID(ctx, first.ID))
	_, err = repo.GetBySessionID(ctx, first.ID)
	assert.ErrorIs(t, err, ErrNotFound)
	require.NoError(t, repo.DeleteBySessionID(ctx, first.ID))
}
