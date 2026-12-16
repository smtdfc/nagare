package builtins

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"time"

	"github.com/smtdfc/nagare/core/hil"
	"github.com/smtdfc/nagare/core/tool/base"
)

type RunCommandInput struct {
	Command        string `json:"command" jsonschema_description:"Shell command line to run"`
	TimeoutSeconds int    `json:"timeout_seconds" jsonschema_description:"Execution timeout in seconds, defaults to 30 and caps at 300"`
}

type RunCommandOutput struct {
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
	ExitCode int    `json:"exit_code"`
}

var RunCommandTool = DefineTool(
	"run_command",
	"Runs a shell command",
	func(ctx context.Context, input *RunCommandInput) (RunCommandOutput, error) {
		if _, err := hil.Request(ctx, fmt.Sprintf("Run command `%s`?", input.Command)); err != nil {
			return RunCommandOutput{}, err
		}

		timeout := time.Duration(input.TimeoutSeconds) * time.Second
		if timeout <= 0 {
			timeout = 30 * time.Second
		}
		if timeout > 5*time.Minute {
			timeout = 5 * time.Minute
		}

		commandCtx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()

		cmd := exec.CommandContext(commandCtx, "sh", "-c", input.Command)
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr

		err := cmd.Run()
		if commandCtx.Err() != nil {
			return RunCommandOutput{}, commandCtx.Err()
		}
		if err != nil {
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) {
				return RunCommandOutput{}, err
			}

			return RunCommandOutput{
				Stdout:   stdout.String(),
				Stderr:   stderr.String(),
				ExitCode: exitErr.ExitCode(),
			}, nil
		}

		return RunCommandOutput{
			Stdout: stdout.String(),
			Stderr: stderr.String(),
		}, nil
	},
	[]base.ToolCategory{base.Shell},
)
