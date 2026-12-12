package prompt

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildCompactionPrompt(t *testing.T) {
	out, err := BuildCompactionPrompt()
	require.NoError(t, err)
	assert.Contains(t, out, "Summarize the conversation below")
	assert.Contains(t, out, "Preserve goals, facts, decisions")
}
