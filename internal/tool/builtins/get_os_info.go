package builtins

import (
	"context"
	"runtime"

	"github.com/nagare-agent/nagare/v2/internal/tool/base"
)

type GetOSInfoInput struct {
}

type GetOSInfoOutput struct {
	OS   string `json:"os"`
	Arch string `json:"arch"`
}

var GetOSInfoTool = DefineTool(
	"get_os_info",
	"Returns the operating system information of the host",
	func(_ context.Context, _ *GetOSInfoInput) (GetOSInfoOutput, error) {
		return GetOSInfoOutput{
			OS:   runtime.GOOS,
			Arch: runtime.GOARCH,
		}, nil
	},
	[]base.ToolCategory{base.System},
)
