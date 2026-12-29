package builtins

import (
	"context"
	"fmt"

	"github.com/nagare-agent/nagare/v2/internal/hil"
	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	system "github.com/nagare-agent/nagare/v2/pkgs/system"
)

type PowerControlInput struct {
	Action string `json:"action" jsonschema_description:"One of: shutdown, restart, suspend, hibernate, logout"`
}

type PowerControlOutput struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

var PowerControlTool = DefineTool(
	"power_control",
	"Executes a system power action: shutdown, restart, suspend, hibernate, or logout",
	func(ctx context.Context, input *PowerControlInput) (PowerControlOutput, error) {
		action := input.Action
		if action == "" {
			return PowerControlOutput{Success: false, Message: "action is required"}, nil
		}

		prompt := fmt.Sprintf("Allow the agent to execute system action '%s' on this computer?", action)
		if _, err := hil.Request(ctx, prompt); err != nil {
			return PowerControlOutput{}, err
		}

		controller := system.NewPowerControl()
		var err error
		switch action {
		case "shutdown":
			err = controller.Shutdown()
		case "restart", "reboot":
			err = controller.Restart()
		case "suspend", "sleep":
			err = controller.Suspend()
		case "hibernate":
			err = controller.Hibernate()
		case "logout":
			err = controller.Logout()
		default:
			return PowerControlOutput{
				Success: false,
				Message: "unknown action " + action,
			}, nil
		}
		if err != nil {
			return PowerControlOutput{Success: false, Message: err.Error()}, nil
		}

		return PowerControlOutput{Success: true, Message: action + " requested"}, nil
	},
	[]base.ToolCategory{base.Power},
)
