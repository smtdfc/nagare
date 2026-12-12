package prompt

import (
	"testing"

	"github.com/smtdfc/nagare/pkgs/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildCompactionPrompt_IncludesInstructionAndTranscript(t *testing.T) {
	out, err := BuildCompactionPrompt("user: hello\n\nagent: hi")
	require.NoError(t, err)
	assert.Contains(t, out, "Summarize the conversation below")
	assert.Contains(t, out, "user: hello")
	assert.Contains(t, out, "agent: hi")
}

func TestRenderTranscript_FormatsExchanges(t *testing.T) {
	messages := []message.Message{
		message.NewTextMessage("question", message.User),
		message.NewReasoningMessage("thinking"),
		message.NewToolCallMessage("call-1", "lookup", `{"q":"x"}`),
		message.NewToolCallResultMessage("call-1", "lookup", "result", false),
		message.NewTextMessage("answer", message.Agent),
	}

	out := RenderTranscript(messages)

	assert.Contains(t, out, "user: question")
	assert.Contains(t, out, "tool call: lookup(")
	assert.Contains(t, out, "tool result lookup: result")
	assert.Contains(t, out, "agent: answer")
	assert.NotContains(t, out, "thinking")
}
