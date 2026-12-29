package mcp

import (
	"context"
	"testing"

	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/hil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeCaller struct {
	policy    string
	policyErr error
	result    string
	calls     int
	lastArgs  map[string]any
}

func (f *fakeCaller) ApprovalPolicy(string) (string, error) {
	if f.policyErr != nil {
		return "", f.policyErr
	}
	return f.policy, nil
}

func (f *fakeCaller) CallTool(_ context.Context, _, _ string, args map[string]any) (string, error) {
	f.calls++
	f.lastArgs = args
	return f.result, nil
}

func TestMcpTool_DenyPolicyDoesNotCall(t *testing.T) {
	caller := &fakeCaller{policy: domains.McpApprovalDeny}
	tool := NewTool(caller, "srv-1", "srv", "echo", "mcp_srv_echo", "", "desc", nil, []string{"tool:mcp:srv"})

	_, err := tool.Execute(context.Background(), `{"message":"hi"}`)

	assert.ErrorIs(t, err, apperrors.ErrMcpToolDenied)
	assert.Equal(t, 0, caller.calls)
}

func TestMcpTool_AskPolicyWithoutHilFailsClosed(t *testing.T) {
	caller := &fakeCaller{policy: domains.McpApprovalAsk}
	tool := NewTool(caller, "srv-1", "srv", "echo", "mcp_srv_echo", "", "desc", nil, []string{"tool:mcp:srv"})

	_, err := tool.Execute(context.Background(), `{"message":"hi"}`)

	assert.ErrorIs(t, err, hil.ErrApprovalUnavailable)
	assert.Equal(t, 0, caller.calls)
}

func TestMcpTool_AutoPolicyCallsThrough(t *testing.T) {
	caller := &fakeCaller{policy: domains.McpApprovalAuto, result: "echo: hi"}
	tool := NewTool(caller, "srv-1", "srv", "echo", "mcp_srv_echo", "", "desc", nil, []string{"tool:mcp:srv"})

	out, err := tool.Execute(context.Background(), `{"message":"hi"}`)
	require.NoError(t, err)
	assert.Equal(t, "echo: hi", out)
	assert.Equal(t, 1, caller.calls)
	assert.Equal(t, "hi", caller.lastArgs["message"])
}

func TestMcpTool_DescriptionAndSchemaFallback(t *testing.T) {
	caller := &fakeCaller{policy: domains.McpApprovalAuto}
	tool := NewTool(caller, "srv-1", "srv", "echo", "mcp_srv_echo", "", "Echoes back", "not-an-object", []string{"tool:mcp:srv"})

	assert.Equal(t, "[MCP: srv] Echoes back", tool.GetDescription())
	assert.Equal(t, fallbackToolSchema, tool.GetArgSchema())
	assert.Equal(t, "srv-1", tool.ServerID())
}

func TestMcpTool_InvalidArgs(t *testing.T) {
	caller := &fakeCaller{policy: domains.McpApprovalAuto}
	tool := NewTool(caller, "srv-1", "srv", "echo", "mcp_srv_echo", "", "desc", nil, []string{"tool:mcp:srv"})

	_, err := tool.Execute(context.Background(), `{bad`)

	assert.ErrorContains(t, err, "invalid tool arguments")
	assert.Equal(t, 0, caller.calls)
}
