package cmd

import (
	"github.com/nagare-agent/nagare/v2/cli/service"
	"github.com/spf13/cobra"
)

var stopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop the Nagare core started by `nagare start`",
	Long:  "Stop the nagare-core",
	RunE: func(_ *cobra.Command, _ []string) error {
		return service.StopCore()
	},
}

func init() {
	rootCmd.AddCommand(stopCmd)
}
