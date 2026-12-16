package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPluginCommandsRegistered(t *testing.T) {
	plugin, _, err := rootCmd.Find([]string{"plugin"})
	require.NoError(t, err)
	assert.Equal(t, "plugin", plugin.Name())

	build, _, err := rootCmd.Find([]string{"plugin", "build"})
	require.NoError(t, err)
	assert.Equal(t, "build", build.Name())
	assert.NotNil(t, build.Flags().Lookup("sign"))
}
