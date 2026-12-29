package builtins

import (
	"context"

	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	system "github.com/nagare-agent/nagare/v2/pkgs/system"
)

type GetActiveDisplayInput struct{}

type GetActiveDisplayOutput struct {
	Num int `json:"num"`
}

var GetActiveDisplayTool = DefineTool(
	"get_active_display",
	"Returns the number of active displays",
	func(_ context.Context, _ *GetActiveDisplayInput) (GetActiveDisplayOutput, error) {
		num, err := system.GetActiveDisplay()
		if err != nil {
			return GetActiveDisplayOutput{}, err
		}
		return GetActiveDisplayOutput{Num: num}, nil
	},
	[]base.ToolCategory{base.Display},
)
