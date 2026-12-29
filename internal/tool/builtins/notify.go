package builtins

import (
	"context"
	"fmt"
	"strings"

	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	"github.com/nagare-agent/nagare/v2/pkgs/system"
)

type NotifyInput struct {
	Title   string `json:"title,omitempty" jsonschema_description:"Notification title, defaults to Nagare"`
	Message string `json:"message" jsonschema_description:"Notification body text"`
}

type NotifyOutput struct {
	Sent bool `json:"sent"`
}

var NotifyTool = DefineTool(
	"notify",
	"Sends a desktop notification",
	func(_ context.Context, input *NotifyInput) (NotifyOutput, error) {
		message := strings.TrimSpace(input.Message)
		if message == "" {
			return NotifyOutput{}, fmt.Errorf("message cannot be empty")
		}

		title := strings.TrimSpace(input.Title)
		if title == "" {
			title = "Nagare"
		}

		if err := system.SendDesktopNotification(title, message); err != nil {
			return NotifyOutput{}, err
		}

		return NotifyOutput{Sent: true}, nil
	},
	[]base.ToolCategory{base.System},
)
