package services

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	"github.com/nagare-agent/nagare/v2/internal/mcp"
	"github.com/nagare-agent/nagare/v2/internal/tool"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/mappers"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestMcpService(t *testing.T) (*McpService, *mcp.Manager) {
	t.Helper()

	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	manager := mcp.NewManager(logger.NewLogger(), repositories.NewMcpServerRepository(db), tool.NewToolManager())
	t.Cleanup(manager.Close)
	return NewMcpService(manager, mappers.NewMcpServerMapper(), logger.NewLogger()), manager
}

func TestMcpService_CreateMasksSecretsAndUpdateKeepsThem(t *testing.T) {
	service, manager := newTestMcpService(t)
	ctx := context.Background()

	enabled := false
	created, err := service.Create(ctx, &rest.McpServerCreate{
		Name:      "srv",
		Transport: "stdio",
		Command:   "unused",
		Env:       map[string]string{"TOKEN": "s3cr3t"},
		Headers:   map[string]string{"Authorization": "Bearer xyz"},
		Enabled:   &enabled,
	})
	require.NoError(t, err)
	assert.True(t, created.Server.HasEnv)
	assert.True(t, created.Server.HasAuth)

	raw, err := json.Marshal(created.Server)
	require.NoError(t, err)
	assert.NotContains(t, string(raw), "s3cr3t")
	assert.NotContains(t, string(raw), "Bearer xyz")

	updated, err := service.Update(ctx, created.Server.ID, &rest.McpServerUpdate{})
	require.NoError(t, err)
	assert.True(t, updated.Server.HasEnv)
	assert.True(t, updated.Server.HasAuth)

	stored, err := manager.Get(ctx, created.Server.ID)
	require.NoError(t, err)
	assert.Equal(t, "s3cr3t", stored.Env["TOKEN"])

	cleared, err := service.Update(ctx, created.Server.ID, &rest.McpServerUpdate{ClearSecrets: true})
	require.NoError(t, err)
	assert.False(t, cleared.Server.HasEnv)
	assert.False(t, cleared.Server.HasAuth)

	stored, err = manager.Get(ctx, created.Server.ID)
	require.NoError(t, err)
	assert.Empty(t, stored.Env)
	assert.Empty(t, stored.Headers)
	assert.True(t, strings.Contains(cleared.Server.Name, "srv"))
}
