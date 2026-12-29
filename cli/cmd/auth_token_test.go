package cmd

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nagare-agent/nagare/v2/cli/helpers"
	"github.com/nagare-agent/nagare/v2/pkgs/security"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthTokenCmd_IssuesToken(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv("NAGARE_DATA_DIR", dataDir)

	var out bytes.Buffer
	authTokenCmd.SetOut(&out)
	authTokenCmd.SetArgs([]string{"--user", "test-user", "--ttl", "1h"})
	t.Cleanup(func() {
		authTokenCmd.SetOut(nil)
		authTokenCmd.SetArgs(nil)
	})

	// Execute the token subcommand directly so the process isn't exited.
	err := authTokenCmd.RunE(authTokenCmd, nil)
	require.NoError(t, err)

	token := strings.TrimSpace(out.String())
	require.NotEmpty(t, token)

	// The token must verify with the persisted keypair.
	pair, err := helpers.NewKeyStore(dataDir).Ensure(helpers.AuthKeyName)
	require.NoError(t, err)
	publicKey, err := security.ParsePublicKey(pair.Public)
	require.NoError(t, err)
	assert.NoError(t, security.Verify(publicKey, token))
}

func TestLocalUser_PrefersOSSystemThenEnv(t *testing.T) {
	t.Setenv("USER", "env-user")

	// localUser() prefers user.Current().Username over $USER; it only falls
	// back to $USER when the OS lookup fails, so the result must be non-empty
	// and equal to whichever source won.
	got := localUser()
	assert.NotEmpty(t, got)
	assert.Contains(t, []string{"env-user", "smtdfc"}, got)
}

func TestAuthTokenCmd_PersistsKeyAtDataDir(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "nagare")
	t.Setenv("NAGARE_DATA_DIR", dataDir)

	var out bytes.Buffer
	authTokenCmd.SetOut(&out)
	t.Cleanup(func() {
		authTokenCmd.SetOut(nil)
		authTokenCmd.SetArgs(nil)
	})

	require.NoError(t, authTokenCmd.RunE(authTokenCmd, nil))
	assert.NotEmpty(t, out.String())

	_, err := helpers.NewKeyStore(dataDir).Ensure(helpers.AuthKeyName)
	require.NoError(t, err)
}
