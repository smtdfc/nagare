package builtins

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/nagare-agent/nagare/v2/internal/hil"
	"github.com/nagare-agent/nagare/v2/internal/tool/base"
)

type LaunchAppInput struct {
	App  string   `json:"app" jsonschema_description:"Application name or executable path to launch"`
	Args []string `json:"args,omitempty" jsonschema_description:"Arguments to pass to the application"`
}

type LaunchAppOutput struct {
	App string `json:"app"`
	PID int    `json:"pid"`
}

var LaunchAppTool = DefineTool(
	"launch_app",
	"Launches an application by name or executable path",
	func(ctx context.Context, input *LaunchAppInput) (LaunchAppOutput, error) {
		app := strings.TrimSpace(input.App)
		if app == "" {
			return LaunchAppOutput{}, fmt.Errorf("app cannot be empty")
		}

		commandLine := strings.Join(append([]string{app}, input.Args...), " ")
		if _, err := hil.Request(ctx, fmt.Sprintf("Launch app %s?", commandLine)); err != nil {
			return LaunchAppOutput{}, err
		}

		cmd := exec.Command(app, input.Args...)
		if err := cmd.Start(); err != nil {
			return LaunchAppOutput{}, err
		}

		return LaunchAppOutput{App: app, PID: cmd.Process.Pid}, nil
	},
	[]base.ToolCategory{base.System},
)
