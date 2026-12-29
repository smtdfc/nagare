package message_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/nagare-agent/nagare/v2/pkgs/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToolCallMessage(t *testing.T) {
	m := message.NewToolCallMessage("call-1", "lookup", `{"q":"x"}`)
	require.NotNil(t, m)

	assert.NotEqual(t, "", m.GetID())
	assert.Equal(t, message.ToolCall, m.GetType())
	assert.Equal(t, "", m.GetInvokeID())
	assert.Equal(t, "call-1", m.CallID)
	assert.Equal(t, "lookup", m.Name)
	assert.Equal(t, `{"q":"x"}`, m.RawArguments)

	m.SetInvokeID("invoke-1")
	assert.Equal(t, "invoke-1", m.GetInvokeID())
}

func TestToolCallResultMessage(t *testing.T) {
	m := message.NewToolCallResultMessage("call-1", "lookup", `{"answer":"42"}`, false)
	require.NotNil(t, m)

	assert.NotEqual(t, "", m.GetID())
	assert.Equal(t, message.ToolCallResult, m.GetType())
	assert.Equal(t, "", m.GetInvokeID())
	assert.Equal(t, "call-1", m.CallID)
	assert.Equal(t, "lookup", m.Name)
	assert.Equal(t, `{"answer":"42"}`, m.Result)
	assert.False(t, m.IsError)

	m.SetInvokeID("invoke-1")
	assert.Equal(t, "invoke-1", m.GetInvokeID())
}

func TestToolCallResultMessageJSON(t *testing.T) {
	m := message.NewToolCallResultMessage("call-1", "lookup", `{"answer":"42"}`, true)
	raw, err := json.Marshal(m)
	require.NoError(t, err)

	assert.JSONEq(t,
		`{"id":"`+m.GetID()+`","invoke_id":"","created_at":"`+m.CreatedAt.Format(time.RFC3339Nano)+`","type":"ToolCallResult","call_id":"call-1","name":"lookup","result":"{\"answer\":\"42\"}","is_error":true}`,
		string(raw),
	)
}
