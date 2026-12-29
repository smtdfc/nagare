package builtins

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"

	"github.com/nagare-agent/nagare/v2/internal/hil"
	"github.com/nagare-agent/nagare/v2/internal/tool/base"
)

const (
	defaultCommandOutputLines = 100
	maxCommandOutputLines     = 500
	maxCommandOutputBytes     = 64 * 1024
)

type RunCommandInput struct {
	Command        string `json:"command" jsonschema_description:"Shell command line to run"`
	TimeoutSeconds int    `json:"timeout_seconds" jsonschema_description:"Execution timeout in seconds, defaults to 30 and caps at 300"`
	OutputMode     string `json:"output_mode,omitempty" jsonschema_description:"How to capture stdout and stderr: 'none' (default, discards output), 'all' (full output up to 64 KiB), 'head' (first lines), or 'tail' (last lines)"`
	OutputLines    int    `json:"output_lines,omitempty" jsonschema_description:"Maximum number of lines to return per stream when output_mode is 'head' or 'tail' (defaults to 100, caps at 500)"`
}

type RunCommandOutput struct {
	Stdout    string `json:"stdout"`
	Stderr    string `json:"stderr"`
	ExitCode  int    `json:"exit_code"`
	Truncated bool   `json:"truncated,omitempty"`
}

type boundedOutputBuffer struct {
	mode     string
	maxBytes int
	buf      bytes.Buffer
	overflow bool
}

func newBoundedOutputBuffer(mode string, maxBytes int) *boundedOutputBuffer {
	return &boundedOutputBuffer{
		mode:     mode,
		maxBytes: maxBytes,
	}
}

func (b *boundedOutputBuffer) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}

	switch b.mode {
	case "head", "all":
		remaining := b.maxBytes - b.buf.Len()
		if remaining <= 0 {
			b.overflow = true
			return len(p), nil
		}
		if len(p) > remaining {
			b.buf.Write(p[:remaining])
			b.overflow = true
			return len(p), nil
		}
		b.buf.Write(p)
		return len(p), nil

	case "tail":
		if len(p) >= b.maxBytes {
			b.buf.Reset()
			b.buf.Write(p[len(p)-b.maxBytes:])
			b.overflow = true
			return len(p), nil
		}
		excess := b.buf.Len() + len(p) - b.maxBytes
		if excess > 0 {
			b.overflow = true
			data := b.buf.Bytes()
			kept := append([]byte(nil), data[excess:]...)
			b.buf.Reset()
			b.buf.Write(kept)
		}
		b.buf.Write(p)
		return len(p), nil

	default:
		return len(p), nil
	}
}

func (b *boundedOutputBuffer) Result(maxLines int) (string, bool) {
	text := b.buf.String()
	if text == "" {
		return "", false
	}
	if b.mode == "all" {
		return text, b.overflow
	}

	lines := strings.Split(text, "\n")
	if len(lines) <= maxLines {
		return text, b.overflow
	}

	if b.mode == "head" {
		return strings.Join(lines[:maxLines], "\n"), true
	}
	return strings.Join(lines[len(lines)-maxLines:], "\n"), true
}

func normalizeOutputOptions(mode string, lines int) (string, int, error) {
	normalizedMode := strings.ToLower(strings.TrimSpace(mode))
	switch normalizedMode {
	case "", "none":
		return "none", 0, nil
	case "all":
		return "all", 0, nil
	case "head", "tail":
	default:
		return "", 0, fmt.Errorf("invalid output_mode %q: must be 'none', 'all', 'head', or 'tail'", mode)
	}

	if lines <= 0 {
		lines = defaultCommandOutputLines
	}
	if lines > maxCommandOutputLines {
		lines = maxCommandOutputLines
	}
	return normalizedMode, lines, nil
}

var RunCommandTool = DefineTool(
	"run_command",
	"Runs a shell command. By default stdout and stderr are discarded (output_mode='none'); set output_mode to 'all', 'head', or 'tail' (with optional output_lines) to capture output.",
	func(ctx context.Context, input *RunCommandInput) (RunCommandOutput, error) {
		mode, maxLines, err := normalizeOutputOptions(input.OutputMode, input.OutputLines)
		if err != nil {
			return RunCommandOutput{}, err
		}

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
		var stdoutBuf, stderrBuf *boundedOutputBuffer
		if mode == "none" {
			cmd.Stdout = io.Discard
			cmd.Stderr = io.Discard
		} else {
			stdoutBuf = newBoundedOutputBuffer(mode, maxCommandOutputBytes)
			stderrBuf = newBoundedOutputBuffer(mode, maxCommandOutputBytes)
			cmd.Stdout = stdoutBuf
			cmd.Stderr = stderrBuf
		}

		err = cmd.Run()
		if commandCtx.Err() != nil {
			return RunCommandOutput{}, commandCtx.Err()
		}

		var out RunCommandOutput
		if stdoutBuf != nil {
			var outTrunc, errTrunc bool
			out.Stdout, outTrunc = stdoutBuf.Result(maxLines)
			out.Stderr, errTrunc = stderrBuf.Result(maxLines)
			out.Truncated = outTrunc || errTrunc
		}

		if err != nil {
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) {
				return RunCommandOutput{}, err
			}
			out.ExitCode = exitErr.ExitCode()
			return out, nil
		}

		return out, nil
	},
	[]base.ToolCategory{base.Shell},
)
