package builtins

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/nagare-agent/nagare/v2/internal/hil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPowerControlTool_MissingAction(t *testing.T) {
	// An empty action is rejected before the HIL prompt, so no approval
	// manager is needed.
	out, err := PowerControlTool.Execute(context.Background(), `{"action":""}`)
	require.NoError(t, err)

	var parsed PowerControlOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.False(t, parsed.Success)
	assert.Equal(t, "action is required", parsed.Message)
}

func TestPowerControlTool_UnknownActionRequiresApproval(t *testing.T) {
	// With no HIL manager in the context, the approval request fails first.
	_, err := PowerControlTool.Execute(context.Background(), `{"action":"bogus"}`)
	assert.ErrorIs(t, err, hil.ErrApprovalUnavailable)
}

func TestProcessManagerTool_UnknownAction(t *testing.T) {
	out, err := ProcessManagerTool.Execute(context.Background(), `{"action":"bogus"}`)
	require.NoError(t, err)

	var parsed ProcessManagerOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.False(t, parsed.Success)
	assert.Equal(t, "unknown action bogus", parsed.Message)
}

func TestProcessManagerTool_List(t *testing.T) {
	out, err := ProcessManagerTool.Execute(context.Background(), `{"action":"list","limit":5}`)
	require.NoError(t, err)

	var parsed ProcessManagerOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.True(t, parsed.Success)
	assert.LessOrEqual(t, len(parsed.Found), 5)
}

func TestProcessManagerTool_ListWithFilter(t *testing.T) {
	out, err := ProcessManagerTool.Execute(context.Background(), `{"action":"list","name":"__definitely_no_such_process__","limit":10}`)
	require.NoError(t, err)

	var parsed ProcessManagerOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.True(t, parsed.Success)
	assert.Empty(t, parsed.Found)
}

func TestProcessList_LimitAndFilter(t *testing.T) {
	all, err := processList(3, "")
	require.NoError(t, err)
	assert.LessOrEqual(t, len(all), 3)

	filtered, err := processList(10, "no-such-name-xyz")
	require.NoError(t, err)
	assert.Empty(t, filtered)
}

func TestHTTPRequestTool_RequiresApprovalForNonGet(t *testing.T) {
	// Non-GET methods must request HIL approval; with no manager the call
	// fails before any network I/O.
	_, err := HTTPRequestTool.Execute(context.Background(), `{"url":"http://127.0.0.1:1","method":"POST"}`)
	assert.ErrorIs(t, err, hil.ErrApprovalUnavailable)
}

func TestHTTPRequestTool_Get(t *testing.T) {
	// GET needs no approval; an unreachable address yields a transport error.
	_, err := HTTPRequestTool.Execute(context.Background(), `{"url":"http://127.0.0.1:1","method":"GET"}`)
	require.Error(t, err)
}

func TestRunCommandTool_RequiresApproval(t *testing.T) {
	_, err := RunCommandTool.Execute(context.Background(), `{"command":"echo hi"}`)
	assert.ErrorIs(t, err, hil.ErrApprovalUnavailable)
}

func TestRunCommandTool_InvalidOutputMode(t *testing.T) {
	_, err := RunCommandTool.Execute(context.Background(), `{"command":"echo hi","output_mode":"bogus"}`)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid output_mode")
}

func TestRunCommandTool_OutputModes(t *testing.T) {
	t.Run("default discards output", func(t *testing.T) {
		mgr, q := newHilTestManager(t)
		approveHilRequests(t, mgr, q, 1)

		out, err := RunCommandTool.Execute(hil.WithManager(context.Background(), mgr, "session-1", "invoke-1"), `{"command":"printf 'a\nb\nc\n'"}`)
		require.NoError(t, err)

		var parsed RunCommandOutput
		require.NoError(t, json.Unmarshal([]byte(out), &parsed))
		assert.Equal(t, 0, parsed.ExitCode)
		assert.Empty(t, parsed.Stdout)
		assert.Empty(t, parsed.Stderr)
		assert.False(t, parsed.Truncated)
	})

	t.Run("all captures full output", func(t *testing.T) {
		mgr, q := newHilTestManager(t)
		approveHilRequests(t, mgr, q, 1)

		out, err := RunCommandTool.Execute(hil.WithManager(context.Background(), mgr, "session-1", "invoke-1"), `{"command":"printf 'l1\nl2\nl3'","output_mode":"all"}`)
		require.NoError(t, err)

		var parsed RunCommandOutput
		require.NoError(t, json.Unmarshal([]byte(out), &parsed))
		assert.Equal(t, "l1\nl2\nl3", parsed.Stdout)
		assert.False(t, parsed.Truncated)
	})

	t.Run("head keeps first lines", func(t *testing.T) {
		mgr, q := newHilTestManager(t)
		approveHilRequests(t, mgr, q, 1)

		out, err := RunCommandTool.Execute(hil.WithManager(context.Background(), mgr, "session-1", "invoke-1"), `{"command":"printf 'l1\nl2\nl3\nl4'","output_mode":"head","output_lines":2}`)
		require.NoError(t, err)

		var parsed RunCommandOutput
		require.NoError(t, json.Unmarshal([]byte(out), &parsed))
		assert.Equal(t, "l1\nl2", parsed.Stdout)
		assert.True(t, parsed.Truncated)
	})

	t.Run("tail keeps last lines", func(t *testing.T) {
		mgr, q := newHilTestManager(t)
		approveHilRequests(t, mgr, q, 1)

		out, err := RunCommandTool.Execute(hil.WithManager(context.Background(), mgr, "session-1", "invoke-1"), `{"command":"printf 'l1\nl2\nl3\nl4'","output_mode":"tail","output_lines":2}`)
		require.NoError(t, err)

		var parsed RunCommandOutput
		require.NoError(t, json.Unmarshal([]byte(out), &parsed))
		assert.Equal(t, "l3\nl4", parsed.Stdout)
		assert.True(t, parsed.Truncated)
	})
}

func TestBoundedOutputBuffer_CapsBytes(t *testing.T) {
	head := newBoundedOutputBuffer("head", 5)
	_, err := head.Write([]byte("1234567890"))
	require.NoError(t, err)
	text, truncated := head.Result(10)
	assert.Equal(t, "12345", text)
	assert.True(t, truncated)

	tail := newBoundedOutputBuffer("tail", 5)
	_, err = tail.Write([]byte("123"))
	require.NoError(t, err)
	_, err = tail.Write([]byte("4567890"))
	require.NoError(t, err)
	text, truncated = tail.Result(10)
	assert.Equal(t, "67890", text)
	assert.True(t, truncated)
}

func TestWriteFileTool_RequiresApproval(t *testing.T) {
	_, err := WriteFileTool.Execute(context.Background(), `{"path":"/tmp/x","content":"y"}`)
	assert.ErrorIs(t, err, hil.ErrApprovalUnavailable)
}

func TestDeleteFileTool_RequiresApproval(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.txt")
	require.NoError(t, os.WriteFile(path, []byte("x"), 0o644))

	_, err := DeleteFileTool.Execute(context.Background(), `{"paths":["`+path+`"]}`)
	assert.ErrorIs(t, err, hil.ErrApprovalUnavailable)
}

func TestTrashTool_RequiresApproval(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.txt")
	require.NoError(t, os.WriteFile(path, []byte("x"), 0o644))

	_, err := TrashTool.Execute(context.Background(), `{"paths":["`+path+`"]}`)
	assert.ErrorIs(t, err, hil.ErrApprovalUnavailable)
}

func TestGetWeatherTool_EmptyCity(t *testing.T) {
	_, err := GetWeatherTool.Execute(context.Background(), `{"city":"   "}`)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "empty city")
}

func TestGetWeatherTool_Description(t *testing.T) {
	assert.Equal(t, "clear", weatherDescription(0))
	assert.Equal(t, "thunderstorm", weatherDescription(95))
	assert.Equal(t, "unknown", weatherDescription(999))
}
