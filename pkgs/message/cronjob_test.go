package message_test

import (
	"testing"
	"time"

	"github.com/nagare-agent/nagare/v2/pkgs/message"
	"github.com/stretchr/testify/assert"
)

func TestNewCronJobTriggerMessage(t *testing.T) {
	m := message.NewCronJobTriggerMessage("run the report")

	assert.NotEmpty(t, m.GetID())
	assert.Equal(t, "", m.GetInvokeID())
	assert.Equal(t, message.CronJobTrigger, m.GetType())
	assert.Equal(t, "run the report", m.Prompt)
}

func TestCronJobTriggerMessage_SetInvokeID(t *testing.T) {
	m := message.NewCronJobTriggerMessage("run")
	m.SetInvokeID("invoke-1")

	assert.Equal(t, "invoke-1", m.GetInvokeID())
}

func TestNewCronJobCreatedMessage(t *testing.T) {
	next := time.Now().Add(time.Hour)
	m := message.NewCronJobCreatedMessage("Morning report", "0 9 * * *", &next)

	assert.NotEmpty(t, m.GetID())
	assert.Equal(t, "", m.GetInvokeID())
	assert.Equal(t, message.CronJobCreated, m.GetType())
	assert.Equal(t, "Morning report", m.Name)
	assert.Equal(t, "0 9 * * *", m.CronExpr)
	assert.Equal(t, &next, m.NextRunTime)
}

func TestCronJobCreatedMessage_SetInvokeID(t *testing.T) {
	m := message.NewCronJobCreatedMessage("Ping", "* * * * *", nil)
	m.SetInvokeID("invoke-2")

	assert.Equal(t, "invoke-2", m.GetInvokeID())
}
