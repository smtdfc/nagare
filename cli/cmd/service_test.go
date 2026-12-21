package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestServiceCommandsRegistered(t *testing.T) {
	for _, name := range []string{"start", "stop", "desktop"} {
		command, _, err := rootCmd.Find([]string{name})
		require.NoError(t, err)
		assert.Equal(t, name, command.Name())
	}
}
