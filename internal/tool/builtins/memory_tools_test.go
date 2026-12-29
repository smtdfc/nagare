package builtins

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/memory"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type memoryTestContext struct {
	context.Context
	mgr       *memory.Manager
	sessionID string
}

func (c *memoryTestContext) GetMemoryMgr() *memory.Manager { return c.mgr }
func (c *memoryTestContext) GetSessionID() string          { return c.sessionID }
func (c *memoryTestContext) GetInvokeID() string           { return "invoke-1" }

func newMemoryToolsTestContext(t *testing.T) (context.Context, *repositories.MessageRepository, string) {
	t.Helper()

	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "memory-tools.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	sessionRepo := repositories.NewSessionRepository(db)
	session := &domains.Session{Title: "Trips", Type: domains.UserSession}
	require.NoError(t, sessionRepo.Create(context.Background(), session))

	messageRepo := repositories.NewMessageRepository(db)
	mgr := memory.NewManager(messageRepo, sessionRepo)

	ctx := &memoryTestContext{
		Context:   context.Background(),
		mgr:       mgr,
		sessionID: session.ID,
	}
	return ctx, messageRepo, session.ID
}

func TestSearchMemoryTool_FindsArchivedMessage(t *testing.T) {
	ctx, repo, sessionID := newMemoryToolsTestContext(t)

	original := message.NewTextMessage("we booked the purple cabin by the lake", message.User)
	require.NoError(t, repo.CreateBatch(context.Background(), sessionID, []message.Message{
		original,
		message.NewTextMessage("sounds lovely", message.Agent),
	}))
	require.NoError(t, repo.ArchiveByIDs(context.Background(), []string{original.GetID()}))

	out, err := SearchMemoryTool.Execute(ctx, `{"query":"purple cabin"}`)
	require.NoError(t, err)

	var parsed SearchMemoryOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	require.Len(t, parsed.Hits, 1)
	assert.Equal(t, original.GetID(), parsed.Hits[0].MessageID)
	assert.Equal(t, "Trips", parsed.Hits[0].SessionTitle)
	assert.Contains(t, parsed.Hits[0].Snippet, "purple cabin")
}

func TestSearchMemoryTool_RequiresQueryAndManager(t *testing.T) {
	ctx, _, _ := newMemoryToolsTestContext(t)

	_, err := SearchMemoryTool.Execute(ctx, `{"query":"  "}`)
	assert.ErrorContains(t, err, "query is required")

	_, err = SearchMemoryTool.Execute(context.Background(), `{"query":"anything"}`)
	assert.ErrorIs(t, err, apperrors.ErrMemoryManagerUnavailable)
}

func TestGetMemoryContextTool_WindowAndTruncation(t *testing.T) {
	ctx, repo, sessionID := newMemoryToolsTestContext(t)

	long := message.NewTextMessage(strings.Repeat("z", 2500), message.User)
	batch := []message.Message{
		message.NewTextMessage("before one", message.User),
		message.NewTextMessage("before two", message.Agent),
		long,
		message.NewTextMessage("after one", message.Agent),
	}
	require.NoError(t, repo.CreateBatch(context.Background(), sessionID, batch))

	out, err := GetMemoryContextTool.Execute(ctx, fmt.Sprintf(`{"message_id":%q,"before":2,"after":1}`, long.GetID()))
	require.NoError(t, err)

	var parsed GetMemoryContextOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	require.Len(t, parsed.Messages, 4)
	assert.Equal(t, "before one", parsed.Messages[0].Content)
	assert.Equal(t, "before two", parsed.Messages[1].Content)
	assert.Equal(t, long.GetID(), parsed.Messages[2].ID)
	assert.LessOrEqual(t, utf8.RuneCountInString(parsed.Messages[2].Content), 2001)
	assert.True(t, strings.HasSuffix(parsed.Messages[2].Content, "…"))
	assert.Equal(t, "after one", parsed.Messages[3].Content)
}

func TestGetSessionSummaryTool(t *testing.T) {
	ctx, repo, sessionID := newMemoryToolsTestContext(t)

	require.NoError(t, repo.CreateBatch(context.Background(), sessionID, []message.Message{
		message.NewTextMessage(message.ConversationSummaryPrefix+"\n\nBooked a cabin in October.", message.System),
	}))

	out, err := GetSessionSummaryTool.Execute(ctx, fmt.Sprintf(`{"session_id":%q}`, sessionID))
	require.NoError(t, err)

	var parsed GetSessionSummaryOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.Equal(t, "Booked a cabin in October.", parsed.Summary)
}

func TestSearchSessionsTool_ByTitleAndContent(t *testing.T) {
	ctx, repo, sessionID := newMemoryToolsTestContext(t)

	require.NoError(t, repo.CreateBatch(context.Background(), sessionID, []message.Message{
		message.NewTextMessage("remember to water the fern", message.User),
	}))

	out, err := SearchSessionsTool.Execute(ctx, `{"query":"Trips"}`)
	require.NoError(t, err)
	var byTitle SearchSessionsOutput
	require.NoError(t, json.Unmarshal([]byte(out), &byTitle))
	require.Len(t, byTitle.Sessions, 1)
	assert.Equal(t, sessionID, byTitle.Sessions[0].ID)

	out, err = SearchSessionsTool.Execute(ctx, `{"query":"fern"}`)
	require.NoError(t, err)
	var byContent SearchSessionsOutput
	require.NoError(t, json.Unmarshal([]byte(out), &byContent))
	require.Len(t, byContent.Sessions, 1)
	assert.Equal(t, "Trips", byContent.Sessions[0].Title)
}
