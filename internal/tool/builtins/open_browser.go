package builtins

import (
	"context"
	"fmt"
	"strings"

	"github.com/nagare-agent/nagare/v2/internal/hil"
	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	system "github.com/nagare-agent/nagare/v2/pkgs/system"
)

type OpenBrowserInput struct {
	URLs []string `json:"urls" jsonschema_description:"Absolute URLs to open in the default browser"`
}

type OpenBrowserOutput struct {
	Opened []string `json:"opened"`
}

var OpenBrowserTool = DefineTool(
	"open_browser",
	"Opens one or more URLs in the default web browser",
	func(ctx context.Context, input *OpenBrowserInput) (OpenBrowserOutput, error) {
		if len(input.URLs) == 0 {
			return OpenBrowserOutput{}, fmt.Errorf("at least one URL is required")
		}
		for _, rawURL := range input.URLs {
			if strings.TrimSpace(rawURL) == "" {
				return OpenBrowserOutput{}, fmt.Errorf("URL cannot be empty")
			}
		}

		if _, err := hil.Request(ctx, fmt.Sprintf("Allow the agent to open these URLs: %s", strings.Join(input.URLs, ", "))); err != nil {
			return OpenBrowserOutput{}, err
		}

		for _, rawURL := range input.URLs {
			if err := system.OpenBrowser(rawURL); err != nil {
				return OpenBrowserOutput{}, err
			}
		}

		return OpenBrowserOutput{Opened: input.URLs}, nil
	},
	[]base.ToolCategory{base.Browser},
)
