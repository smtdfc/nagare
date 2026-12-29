package builtins

import (
	"context"
	"fmt"
	"strings"

	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	system "github.com/nagare-agent/nagare/v2/pkgs/system"
)

type BrightnessControlInput struct {
	Action string `json:"action" jsonschema_description:"One of: set, get, increment, decrement"`
	Value  int    `json:"value" jsonschema_description:"Percent level 0-100 for set, or the delta for increment and decrement"`
}

type BrightnessControlOutput struct {
	Success bool   `json:"success"`
	Level   int    `json:"level,omitempty"`
	Message string `json:"message"`
}

var BrightnessControlTool = DefineTool(
	"brightness_control",
	"Controls display brightness on the active display: set, get, increment, or decrement as a percentage",
	func(_ context.Context, input *BrightnessControlInput) (BrightnessControlOutput, error) {
		action := strings.ToLower(strings.TrimSpace(input.Action))
		if action == "" {
			return BrightnessControlOutput{}, fmt.Errorf("action is required (set, get, increment, decrement)")
		}

		control := system.NewBrightnessControl()

		switch action {
		case "get":
			level, err := control.Get()
			if err != nil {
				return BrightnessControlOutput{Success: false, Message: err.Error()}, nil
			}
			return BrightnessControlOutput{Success: true, Level: level, Message: fmt.Sprintf("Current brightness: %d", level)}, nil

		case "set":
			if err := control.Set(input.Value); err != nil {
				return BrightnessControlOutput{Success: false, Message: err.Error()}, nil
			}
			return BrightnessControlOutput{Success: true, Level: input.Value, Message: fmt.Sprintf("Brightness set to %d", input.Value)}, nil

		case "increment":
			level, err := control.Increment(input.Value)
			if err != nil {
				return BrightnessControlOutput{Success: false, Message: err.Error()}, nil
			}
			return BrightnessControlOutput{Success: true, Level: level, Message: fmt.Sprintf("Brightness increased to %d", level)}, nil

		case "decrement":
			level, err := control.Decrement(input.Value)
			if err != nil {
				return BrightnessControlOutput{Success: false, Message: err.Error()}, nil
			}
			return BrightnessControlOutput{Success: true, Level: level, Message: fmt.Sprintf("Brightness decreased to %d", level)}, nil

		default:
			return BrightnessControlOutput{}, fmt.Errorf("unknown action %q; supported: set, get, increment, decrement", input.Action)
		}
	},
	[]base.ToolCategory{base.Display},
)
