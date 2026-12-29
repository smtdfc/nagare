package cmd

import (
	"fmt"
	"os"
	"os/user"
	"time"

	"github.com/nagare-agent/nagare/v2/cli/helpers"
	"github.com/nagare-agent/nagare/v2/pkgs/security"
	"github.com/spf13/cobra"
)

var (
	tokenUser string
	tokenTTL  time.Duration
)

var authTokenCmd = &cobra.Command{
	Use:   "token",
	Short: "Issue an authentication token",
	RunE: func(cmd *cobra.Command, _ []string) error {
		subject := tokenUser
		if subject == "" {
			subject = localUser()
		}
		if tokenTTL <= 0 {
			tokenTTL = helpers.DefaultTTL
		}

		pair, err := helpers.NewKeyStore(helpers.DataDir()).Ensure(helpers.AuthKeyName)
		if err != nil {
			return err
		}

		privateKey, err := security.ParsePrivateKey(pair.Private)
		if err != nil {
			return err
		}

		token, err := security.Sign(privateKey, subject, helpers.TokenIssuer, tokenTTL)
		if err != nil {
			return err
		}

		_, _ = fmt.Fprintln(cmd.OutOrStdout(), token)
		return nil
	},
}

func localUser() string {
	if current, err := user.Current(); err == nil && current.Username != "" {
		return current.Username
	}
	if name := os.Getenv("USER"); name != "" {
		return name
	}
	return helpers.DefaultOwner
}

func init() {
	authCmd.AddCommand(authTokenCmd)
	authTokenCmd.Flags().StringVarP(&tokenUser, "user", "u", "", "subject of the token (defaults to the current OS user)")
	authTokenCmd.Flags().DurationVar(&tokenTTL, "ttl", helpers.DefaultTTL, "token lifetime")
}
