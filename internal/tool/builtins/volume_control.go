package builtins

import (
	"context"
	"fmt"

	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	system "github.com/nagare-agent/nagare/v2/pkgs/system"
)

type VolumeControlInput struct {
	Action string `json:"action" jsonschema_description:"One of: set, get, increment, decrement, mute"`
	Value  int    `json:"value" jsonschema_description:"Percent level 0-100 for set, or the delta for increment and decrement"`
}

type VolumeControlOutput struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

var VolumeControlTool = DefineTool(
	"volume_control",
	"Controls the system audio volume: set, get, mute, unmute, increment, or decrement",
	func(_ context.Context, input *VolumeControlInput) (VolumeControlOutput, error) {
		ctl := system.NewVolumeControl()
		action := input.Action

		switch action {
		case "get":
			value, err := ctl.Get()
			if err != nil {
				return VolumeControlOutput{Success: false, Message: err.Error()}, nil
			}
			return VolumeControlOutput{
				Success: true,
				Message: fmt.Sprintf("Current volume: %d", value),
			}, nil

		case "set":
			if err := ctl.Set(input.Value); err != nil {
				return VolumeControlOutput{Success: false, Message: err.Error()}, nil
			}
			return VolumeControlOutput{
				Success: true,
				Message: fmt.Sprintf("Volume set to %d", input.Value),
			}, nil

		case "increment":
			if err := ctl.Increment(input.Value); err != nil {
				return VolumeControlOutput{Success: false, Message: err.Error()}, nil
			}
			return VolumeControlOutput{
				Success: true,
				Message: fmt.Sprintf("Volume increased by %d", input.Value),
			}, nil

		case "decrement":
			if err := ctl.Decrement(input.Value); err != nil {
				return VolumeControlOutput{Success: false, Message: err.Error()}, nil
			}
			return VolumeControlOutput{
				Success: true,
				Message: fmt.Sprintf("Volume decreased by %d", input.Value),
			}, nil

		case "mute":
			if err := ctl.Mute(); err != nil {
				return VolumeControlOutput{Success: false, Message: err.Error()}, nil
			}
			return VolumeControlOutput{
				Success: true,
				Message: "Audio muted",
			}, nil

		default:
			return VolumeControlOutput{
				Success: false,
				Message: "unknown action " + action,
			}, nil
		}
	},
	[]base.ToolCategory{base.Audio},
)
