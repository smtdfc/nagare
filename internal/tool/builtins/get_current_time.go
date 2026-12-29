package builtins

import (
	"context"
	"time"

	"github.com/nagare-agent/nagare/v2/internal/tool/base"
)

type GetCurrentTimeInput struct {
}

type GetCurrentTimeOutput struct {
	Time     time.Time `json:"time"`
	Unix     int64     `json:"unix"`
	Timezone string    `json:"timezone"`
}

var GetCurrentTimeTool = DefineTool(
	"get_current_time",
	"Returns the current system time",
	func(_ context.Context, _ *GetCurrentTimeInput) (GetCurrentTimeOutput, error) {
		now := time.Now()

		return GetCurrentTimeOutput{
			Time:     now,
			Unix:     now.Unix(),
			Timezone: now.Location().String(),
		}, nil
	},
	[]base.ToolCategory{base.Timing},
)
