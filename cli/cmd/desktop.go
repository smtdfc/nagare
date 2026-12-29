package cmd

import (
	"github.com/nagare-agent/nagare/v2/cli/service"
	"github.com/spf13/cobra"
)

var desktopCmd = &cobra.Command{
	Use:   "desktop",
	Short: "Launch the Nagare desktop app (nagare-desktop)",
	RunE: func(_ *cobra.Command, _ []string) error {
		return service.LaunchDesktop()
	},
}

func init() {
	rootCmd.AddCommand(desktopCmd)
}
