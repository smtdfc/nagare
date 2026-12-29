package builtins

import (
	"context"
	"encoding/json"
	"runtime"
	"testing"
	"time"

	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetCurrentTimeTool_Metadata(t *testing.T) {
	assert.Equal(t, "get_current_time", GetCurrentTimeTool.GetName())
	assert.Equal(t, "Returns the current system time", GetCurrentTimeTool.GetDescription())
	assert.Equal(t, []base.ToolCategory{base.Timing}, GetCurrentTimeTool.GetCategories())

	var decoded GetCurrentTimeInput
	require.NoError(t, json.Unmarshal([]byte(GetCurrentTimeTool.GetArgSchema()), &decoded))
}

func TestGetCurrentTimeTool_Execute(t *testing.T) {
	before := time.Now()

	out, err := GetCurrentTimeTool.Execute(context.Background(), `{}`)
	require.NoError(t, err)

	require.NotEmpty(t, out)
	var parsed GetCurrentTimeOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))

	after := time.Now()
	assert.WithinDuration(t, parsed.Time, before, 2*time.Second)
	assert.WithinDuration(t, parsed.Time, after, 2*time.Second)
	assert.Equal(t, parsed.Time.Unix(), parsed.Unix)
	assert.NotEmpty(t, parsed.Timezone)
}

func TestGetOSInfoTool_Metadata(t *testing.T) {
	assert.Equal(t, "get_os_info", GetOSInfoTool.GetName())
	assert.Equal(t, "Returns the operating system information of the host", GetOSInfoTool.GetDescription())
	assert.Equal(t, []base.ToolCategory{base.System}, GetOSInfoTool.GetCategories())
}

func TestGetOSInfoTool_Execute(t *testing.T) {
	out, err := GetOSInfoTool.Execute(context.Background(), `{}`)
	require.NoError(t, err)

	var parsed GetOSInfoOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.Equal(t, runtime.GOOS, parsed.OS)
	assert.Equal(t, runtime.GOARCH, parsed.Arch)
}
