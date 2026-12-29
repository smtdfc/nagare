package message_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/nagare-agent/nagare/v2/pkgs/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHumanApprovalRequestMessage(t *testing.T) {
	m := message.NewHumanApprovalRequestMessage("req-1", "delete file?")
	require.NotNil(t, m)

	assert.NotEmpty(t, m.GetID())
	assert.Equal(t, message.HumanApprovalRequest, m.GetType())
	assert.Equal(t, "", m.GetInvokeID())
	assert.Equal(t, "req-1", m.RequestID)
	assert.Equal(t, "delete file?", m.Prompt)

	m.SetInvokeID("invoke-1")
	assert.Equal(t, "invoke-1", m.GetInvokeID())
}

func TestHumanApprovalRequestMessageJSON(t *testing.T) {
	m := message.NewHumanApprovalRequestMessage("req-1", "delete file?")
	m.SetInvokeID("invoke-1")

	raw, err := json.Marshal(m)
	require.NoError(t, err)

	var decoded map[string]any
	require.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, m.GetID(), decoded["id"])
	assert.Equal(t, "invoke-1", decoded["invoke_id"])
	assert.Equal(t, "HumanApprovalRequest", decoded["type"])
	assert.Equal(t, "req-1", decoded["request_id"])
	assert.Equal(t, "delete file?", decoded["prompt"])
	assert.NotEmpty(t, decoded["created_at"])
	assert.WithinDuration(t, time.Now(), m.GetCreatedAt(), 2*time.Second)
}
