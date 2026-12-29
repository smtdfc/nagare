package message_test

import (
	"testing"

	"github.com/nagare-agent/nagare/v2/pkgs/message"
	"github.com/stretchr/testify/assert"
)

func Test_NewAgentStartedMessage(t *testing.T) {
	m := message.NewAgentStartedMessage()
	assert.NotNil(t, m, "NewAgentStartedMessage() should not be nil")
	assert.Equal(t, message.AgentStarted, m.Type, "NewAgentStartedMessage() should have the correct type")
}

func TestNewAgentInvocationErrorMessage(t *testing.T) {
	m := message.NewAgentInvocationErrorMessage("failed")

	assert.NotEmpty(t, m.ID)
	assert.Empty(t, m.InvokeID)
	assert.Equal(t, message.AgentInvocationError, m.GetType())
	assert.Equal(t, "failed", m.Error)
	m.SetInvokeID("invoke-1")
	assert.Equal(t, "invoke-1", m.GetInvokeID())
}

func Test_NewAgentEndedMessage(t *testing.T) {
	m := message.NewAgentEndedMessage(
		false,
		10,
		"error",
	)

	assert.NotNil(t, m, "NewAgentEndedMessage() should not be nil")
	assert.Equal(t, message.AgentEnded, m.Type, "NewAgentEndedMessage() should have the correct type")
}
