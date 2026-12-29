package cmd

import (
	"github.com/nagare-agent/nagare/v2/cli/service"
	"github.com/spf13/cobra"
)

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the Nagare core (nagare-core) in the background",
	Long:  "Start nagare-core detached from the terminal",
	RunE: func(_ *cobra.Command, _ []string) error {
		return service.StartCore()
	},
}

func init() {
	rootCmd.AddCommand(startCmd)
}
