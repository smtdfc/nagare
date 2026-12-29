package builtins

import (
	"context"
	"strings"

	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	system "github.com/nagare-agent/nagare/v2/pkgs/system"
)

type ProcessManagerInput struct {
	Action  string   `json:"action" jsonschema_description:"One of: list, start, kill"`
	PID     int      `json:"pid" jsonschema_description:"Target process id, used by kill"`
	Name    string   `json:"name" jsonschema_description:"Filter the process list by name when present"`
	Command string   `json:"command" jsonschema_description:"Program to start, used by start"`
	Args    []string `json:"args" jsonschema_description:"Arguments passed to command, used by start"`
	Limit   int      `json:"limit" jsonschema_description:"Maximum number of listed processes, defaults to 50"`
}

type ProcessItem struct {
	PID        int32   `json:"pid"`
	Name       string  `json:"name"`
	MemoryMB   float32 `json:"memory_mb"`
	CPUPercent float64 `json:"cpu_percent"`
}

type ProcessManagerOutput struct {
	Success    bool          `json:"success"`
	Message    string        `json:"message"`
	Started    *ProcessItem  `json:"started"`
	Terminated *ProcessItem  `json:"terminated"`
	Found      []ProcessItem `json:"found"`
}

var ProcessManagerTool = DefineTool(
	"process_manage",
	"Starts, terminates, or lists processes on the system",
	func(_ context.Context, input *ProcessManagerInput) (ProcessManagerOutput, error) {
		manager := system.NewProcessManager()

		switch input.Action {
		case "start":
			pid, err := manager.Start(input.Command, input.Args, "")
			if err != nil {
				return ProcessManagerOutput{Success: false, Message: err.Error()}, nil
			}
			return ProcessManagerOutput{
				Success: true,
				Message: "Started " + input.Command,
				Started: &ProcessItem{PID: pid},
			}, nil

		case "kill":
			name, err := manager.Kill(int32(input.PID))
			if err != nil {
				return ProcessManagerOutput{Success: false, Message: err.Error()}, nil
			}
			return ProcessManagerOutput{
				Success:    true,
				Message:    "Terminated " + name,
				Terminated: &ProcessItem{Name: name, PID: int32(input.PID)},
			}, nil

		case "list":
			limit := input.Limit
			if limit <= 0 {
				limit = 50
			}

			procs, err := processList(limit, input.Name)
			if err != nil {
				return ProcessManagerOutput{Success: false, Message: err.Error()}, nil
			}
			return ProcessManagerOutput{
				Success: true,
				Found:   procs,
			}, nil

		default:
			return ProcessManagerOutput{
				Success: false,
				Message: "unknown action " + input.Action,
			}, nil
		}
	},
	[]base.ToolCategory{base.Process},
)

func processList(limit int, filter string) ([]ProcessItem, error) {
	manager := system.NewProcessManager()

	// Fetch the full process table so a name filter can apply to every
	// entry; capping up front would skip matches that live past the limit.
	items, err := manager.Find(&system.ProcessQuery{})
	if err != nil {
		return nil, err
	}

	converted := make([]ProcessItem, 0, len(items))
	for _, item := range items {
		converted = append(converted, ProcessItem{
			PID:        item.PID,
			Name:       item.Name,
			MemoryMB:   item.MemoryMB,
			CPUPercent: item.CPUPercent,
		})
	}

	if filter == "" {
		if len(converted) > limit {
			converted = converted[:limit]
		}
		return converted, nil
	}

	normalized := strings.ToLower(strings.TrimSpace(filter))
	matches := make([]ProcessItem, 0, limit)
	for _, item := range converted {
		name := strings.ToLower(item.Name)
		if !strings.Contains(name, normalized) {
			continue
		}
		matches = append(matches, item)
		if len(matches) >= limit {
			break
		}
	}
	return matches, nil
}
