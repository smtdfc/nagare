package cronjob

import (
	"context"
	"testing"
	"time"

	"github.com/nagare-agent/nagare/v2/internal/eventbus"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCronJobWorker_RunOnceFiresDueJob(t *testing.T) {
	manager, sessions := newCronJobTestManager(t)
	ctx := context.Background()
	session := newCronJobTestSession(t, sessions)

	bus := eventbus.ProvideEventBus()
	t.Cleanup(bus.Close)

	received := make(chan eventbus.SendConversationMessage, 1)
	sub, err := bus.Subscribe(eventbus.SendConversationMessageEvent, func(payload any) {
		envelope, ok := payload.(eventbus.Payload)
		if !ok {
			return
		}

		data, err := eventbus.DecodePayload[eventbus.SendConversationMessage](envelope)
		if err != nil {
			return
		}

		received <- data
	})
	require.NoError(t, err)
	t.Cleanup(sub.Unsubscribe)

	job, err := manager.Create(ctx, session.ID, "Hourly", "Ping the server", "0 * * * *")
	require.NoError(t, err)

	past := time.Now().Add(-time.Minute)
	job.NextRunTime = &past
	require.NoError(t, manager.cronJobRepo.Update(ctx, job))

	worker := NewCronJobWorker(logger.NewLogger(), manager, bus, nil)
	worker.runOnce(ctx, time.Now())

	select {
	case data := <-received:
		assert.Equal(t, job.SessionID, data.SessionID)
		assert.Equal(t, eventbus.ConversationRoleUser, data.Role)
		require.Len(t, data.Message, 1)
		assert.Equal(t, message.CronJobTrigger, data.Message[0].GetType())
		assert.Equal(t, "Ping the server", data.Message[0].(*message.CronJobTriggerMessage).Prompt)
	case <-time.After(time.Second):
		t.Fatal("cronjob trigger was not published")
	}

	stored, err := manager.List(ctx, session.ID)
	require.NoError(t, err)
	require.Len(t, stored, 1)
	require.NotNil(t, stored[0].LastRunTime)
	require.NotNil(t, stored[0].NextRunTime)
	assert.True(t, stored[0].NextRunTime.After(time.Now()))
}
