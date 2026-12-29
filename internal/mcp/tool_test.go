package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	mcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/eventbus"
	"github.com/nagare-agent/nagare/v2/internal/execution"
	"github.com/nagare-agent/nagare/v2/internal/hil"
	"github.com/nagare-agent/nagare/v2/internal/queues"
	"github.com/nagare-agent/nagare/v2/internal/tool"
	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExposedToolName(t *testing.T) {
	assert.Equal(t, "mcp_github_create_issue", ExposedToolName("github", "create_issue"))
	assert.Equal(t, "mcp_my_server_do_thing", ExposedToolName("my server!", "do thing"))

	long := ExposedToolName("srv", strings.Repeat("a", 100))
	assert.Len(t, long, maxExposedToolNameLength)
	assert.True(t, strings.HasPrefix(long, "mcp_srv_"))
}

func TestNormalizeCategories(t *testing.T) {
	assert.Equal(t, []string{"tool:mcp:My_Server"}, NormalizeCategories(nil, "My Server"))
	assert.Equal(t,
		[]string{"tool:filesystem", "tool:shell"},
		NormalizeCategories([]string{"filesystem", "tool:shell", "filesystem"}, "srv"),
	)
}

func TestValidateServerConfig(t *testing.T) {
	validStdio := &domains.McpServer{Name: "x", Transport: "stdio", Command: "srv", ApprovalPolicy: "ask"}
	assert.NoError(t, ValidateServerConfig(validStdio))

	assert.ErrorIs(t, ValidateServerConfig(&domains.McpServer{Name: "x", Transport: "stdio", ApprovalPolicy: "ask"}), apperrors.ErrMcpServerInvalid)
	assert.ErrorIs(t, ValidateServerConfig(&domains.McpServer{Name: "x", Transport: "http", URL: "http://example.com/mcp", ApprovalPolicy: "ask"}), apperrors.ErrMcpServerInvalid)
	assert.NoError(t, ValidateServerConfig(&domains.McpServer{Name: "x", Transport: "http", URL: "http://localhost:8080/mcp", ApprovalPolicy: "ask"}))
	assert.NoError(t, ValidateServerConfig(&domains.McpServer{Name: "x", Transport: "http", URL: "https://example.com/mcp", ApprovalPolicy: "auto"}))
	assert.ErrorIs(t, ValidateServerConfig(&domains.McpServer{Name: "x", Transport: "stdio", Command: "srv", ApprovalPolicy: "yolo"}), apperrors.ErrMcpServerInvalid)
	assert.ErrorIs(t, ValidateServerConfig(&domains.McpServer{Transport: "stdio", Command: "srv"}), apperrors.ErrMcpServerInvalid)
}

type memServer struct {
	clientTransport mcp.Transport
	server          *mcp.Server
	calls           atomic.Int32
}

func startMemServer(t *testing.T, name string, register func(ms *memServer, srv *mcp.Server)) *memServer {
	t.Helper()

	clientTransport, serverTransport := mcp.NewInMemoryTransports()
	ms := &memServer{clientTransport: clientTransport}
	srv := mcp.NewServer(&mcp.Implementation{Name: name, Version: "1.0.0"}, nil)
	ms.server = srv
	register(ms, srv)

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go func() { _ = srv.Run(ctx, serverTransport) }()
	return ms
}

func (ms *memServer) addEchoTool() {
	ms.server.AddTool(&mcp.Tool{
		Name:        "echo",
		Description: "Echoes the message argument",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"message": map[string]any{"type": "string"},
			},
			"required": []string{"message"},
		},
	}, func(_ context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		ms.calls.Add(1)
		var args struct {
			Message string `json:"message"`
		}
		raw, _ := json.Marshal(req.Params.Arguments)
		_ = json.Unmarshal(raw, &args)
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: "echo: " + args.Message}},
		}, nil
	})
}

func newTestManager(t *testing.T, transports map[string]mcp.Transport) (*Manager, *tool.Manager) {
	t.Helper()

	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	toolMgr := tool.NewToolManager()
	manager := NewManager(logger.NewLogger(), repositories.NewMcpServerRepository(db), toolMgr)
	manager.transportFactory = func(_ context.Context, cfg *domains.McpServer) (mcp.Transport, *exec.Cmd, error) {
		transport, ok := transports[cfg.Name]
		if !ok {
			return nil, nil, fmt.Errorf("no fake transport for server %s", cfg.Name)
		}
		return transport, nil, nil
	}
	t.Cleanup(manager.Close)
	return manager, toolMgr
}

func createTestServer(t *testing.T, manager *Manager, name, policy string) *domains.McpServer {
	t.Helper()

	server, err := manager.Create(context.Background(), &domains.McpServer{
		Name:           name,
		Transport:      domains.McpTransportStdio,
		Command:        "unused",
		ApprovalPolicy: policy,
		Enabled:        true,
	})
	require.NoError(t, err)
	return server
}

func TestManager_ConnectListAndCall(t *testing.T) {
	ms := startMemServer(t, "callsrv", func(ms *memServer, srv *mcp.Server) {
		ms.addEchoTool()
		srv.AddTool(&mcp.Tool{
			Name:        "structured",
			Description: "Returns structured output",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
		}, func(_ context.Context, _ *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return &mcp.CallToolResult{
				StructuredContent: map[string]any{"ok": true, "count": 2},
			}, nil
		})
		srv.AddTool(&mcp.Tool{
			Name:        "failing",
			Description: "Always fails",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
		}, func(_ context.Context, _ *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return &mcp.CallToolResult{
				IsError: true,
				Content: []mcp.Content{&mcp.TextContent{Text: "boom"}},
			}, nil
		})
	})

	manager, toolMgr := newTestManager(t, map[string]mcp.Transport{"callsrv": ms.clientTransport})
	server := createTestServer(t, manager, "callsrv", domains.McpApprovalAuto)

	tools, err := manager.ListTools(context.Background(), server.ID)
	require.NoError(t, err)
	assert.Len(t, tools, 3)

	registry := toolMgr.GetRegistry()
	echoTool := registry.FindByName("mcp_callsrv_echo")
	require.NotNil(t, echoTool)
	assert.Contains(t, echoTool.GetCategories(), base.ToolCategory("tool:mcp:callsrv"))

	out, err := echoTool.Execute(context.Background(), `{"message":"hi"}`)
	require.NoError(t, err)
	assert.Equal(t, "echo: hi", out)

	structuredTool := registry.FindByName("mcp_callsrv_structured")
	require.NotNil(t, structuredTool)
	out, err = structuredTool.Execute(context.Background(), `{}`)
	require.NoError(t, err)
	assert.Contains(t, out, `"ok":true`)

	failingTool := registry.FindByName("mcp_callsrv_failing")
	require.NotNil(t, failingTool)
	_, err = failingTool.Execute(context.Background(), `{}`)
	require.ErrorContains(t, err, "boom")
}

func TestManager_CallTimeout(t *testing.T) {
	previous := defaultCallTimeout
	defaultCallTimeout = 100 * time.Millisecond
	t.Cleanup(func() { defaultCallTimeout = previous })

	ms := startMemServer(t, "slowsrv", func(_ *memServer, srv *mcp.Server) {
		srv.AddTool(&mcp.Tool{
			Name:        "slow",
			Description: "Blocks until cancelled",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
		}, func(ctx context.Context, _ *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		})
	})

	manager, toolMgr := newTestManager(t, map[string]mcp.Transport{"slowsrv": ms.clientTransport})
	createTestServer(t, manager, "slowsrv", domains.McpApprovalAuto)

	slowTool := toolMgr.GetRegistry().FindByName("mcp_slowsrv_slow")
	require.NotNil(t, slowTool)

	_, err := slowTool.Execute(context.Background(), `{}`)
	assert.ErrorIs(t, err, apperrors.ErrMcpCallFailed)
}

func TestManager_ApprovalPolicies(t *testing.T) {
	ms := startMemServer(t, "polsrv", func(ms *memServer, _ *mcp.Server) { ms.addEchoTool() })
	manager, toolMgr := newTestManager(t, map[string]mcp.Transport{"polsrv": ms.clientTransport})
	createTestServer(t, manager, "polsrv", domains.McpApprovalDeny)

	registry := toolMgr.GetRegistry()
	echoTool := registry.FindByName("mcp_polsrv_echo")
	require.NotNil(t, echoTool)

	_, err := echoTool.Execute(context.Background(), `{"message":"hi"}`)
	assert.ErrorIs(t, err, apperrors.ErrMcpToolDenied)
	assert.Equal(t, int32(0), ms.calls.Load())
}

func TestManager_AskPolicyWithoutHilFailsClosed(t *testing.T) {
	ms := startMemServer(t, "asksrv", func(ms *memServer, _ *mcp.Server) { ms.addEchoTool() })
	manager, toolMgr := newTestManager(t, map[string]mcp.Transport{"asksrv": ms.clientTransport})
	createTestServer(t, manager, "asksrv", domains.McpApprovalAsk)

	echoTool := toolMgr.GetRegistry().FindByName("mcp_asksrv_echo")
	require.NotNil(t, echoTool)

	_, err := echoTool.Execute(context.Background(), `{"message":"hi"}`)
	assert.ErrorIs(t, err, hil.ErrApprovalUnavailable)
	assert.Equal(t, int32(0), ms.calls.Load())
}

func TestManager_AskPolicyApprovedCallsTool(t *testing.T) {
	ms := startMemServer(t, "apprsrv", func(ms *memServer, _ *mcp.Server) { ms.addEchoTool() })
	manager, toolMgr := newTestManager(t, map[string]mcp.Transport{"apprsrv": ms.clientTransport})
	createTestServer(t, manager, "apprsrv", domains.McpApprovalAsk)

	bus := eventbus.ProvideEventBus()
	t.Cleanup(bus.Close)
	convQ := queues.NewConversationMessageQueue()
	t.Cleanup(convQ.Close)
	hilMgr := hil.NewManager(logger.NewLogger(), bus, convQ, nil, nil, nil)
	t.Cleanup(hilMgr.Close)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		chunk, err := convQ.Pop(ctx)
		if err != nil {
			return
		}
		req, ok := chunk.Chunk.(*message.HumanApprovalRequestMessage)
		if !ok {
			return
		}
		_ = hilMgr.Respond(context.Background(), eventbus.Approval{RequestID: req.RequestID, Approved: true, SessionID: chunk.SessionID})
	}()

	echoTool := toolMgr.GetRegistry().FindByName("mcp_apprsrv_echo")
	require.NotNil(t, echoTool)

	ctx := hil.WithManager(
		execution.NewContext(context.Background()),
		hilMgr, "session-1", "invoke-1",
	)
	out, err := echoTool.Execute(ctx, `{"message":"hi"}`)
	require.NoError(t, err)
	assert.Equal(t, "echo: hi", out)
	assert.Equal(t, int32(1), ms.calls.Load())
}

func TestManager_DisconnectUnregistersOnlyOwnTools(t *testing.T) {
	msA := startMemServer(t, "disca", func(ms *memServer, _ *mcp.Server) { ms.addEchoTool() })
	msB := startMemServer(t, "discb", func(ms *memServer, _ *mcp.Server) { ms.addEchoTool() })
	manager, toolMgr := newTestManager(t, map[string]mcp.Transport{
		"disca": msA.clientTransport,
		"discb": msB.clientTransport,
	})
	serverA := createTestServer(t, manager, "disca", domains.McpApprovalAuto)
	createTestServer(t, manager, "discb", domains.McpApprovalAuto)

	registry := toolMgr.GetRegistry()
	require.NotNil(t, registry.FindByName("mcp_disca_echo"))
	require.NotNil(t, registry.FindByName("mcp_discb_echo"))
	require.NotNil(t, registry.FindByName("read_file"))

	require.NoError(t, manager.Disconnect(context.Background(), serverA.ID))

	assert.Nil(t, registry.FindByName("mcp_disca_echo"))
	assert.NotNil(t, registry.FindByName("mcp_discb_echo"))
	assert.NotNil(t, registry.FindByName("read_file"))
}

func TestManager_RefreshPicksUpNewTools(t *testing.T) {
	ms := startMemServer(t, "refreshsrv", func(ms *memServer, _ *mcp.Server) {
		ms.addEchoTool()
	})

	manager, toolMgr := newTestManager(t, map[string]mcp.Transport{"refreshsrv": ms.clientTransport})
	server := createTestServer(t, manager, "refreshsrv", domains.McpApprovalAuto)

	registry := toolMgr.GetRegistry()
	assert.NotNil(t, registry.FindByName("mcp_refreshsrv_echo"))
	assert.Nil(t, registry.FindByName("mcp_refreshsrv_extra"))

	ms.server.AddTool(&mcp.Tool{
		Name:        "extra",
		Description: "Added later",
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
	}, func(_ context.Context, _ *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "extra"}}}, nil
	})

	tools, err := manager.RefreshTools(context.Background(), server.ID)
	require.NoError(t, err)
	assert.Len(t, tools, 2)
	assert.NotNil(t, registry.FindByName("mcp_refreshsrv_extra"))
}
