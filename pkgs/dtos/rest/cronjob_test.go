package rest

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdateCronJobStatusRequestJSON(t *testing.T) {
	payload, err := json.Marshal(&UpdateCronJobStatusRequest{ID: "cron-1", IsActive: false})
	require.NoError(t, err)
	assert.JSONEq(t, `{"is_active":false}`, string(payload))

	var request UpdateCronJobStatusRequest
	require.NoError(t, json.Unmarshal([]byte(`{"is_active":true}`), &request))
	assert.True(t, request.IsActive)
	assert.Empty(t, request.ID)
}

func TestUpdateCronJobStatusResponseJSON(t *testing.T) {
	payload, err := json.Marshal(&UpdateCronJobStatusResponse{
		CronJob: &CronJob{ID: "cron-1", Name: "Hourly", Status: "paused"},
	})
	require.NoError(t, err)
	assert.JSONEq(t, `{"cronjob":{"id":"cron-1","name":"Hourly","sessionId":"","prompt":"","cronExpr":"","status":"paused","nextRunTime":null,"lastRunTime":null}}`, string(payload))
}

func TestCronJobEndpointConstants(t *testing.T) {
	assert.Equal(t, "/api/v1/cronjobs", ListCronJobsEndpoint)
	assert.Equal(t, GET, ListCronJobsMethod)
	assert.Equal(t, "/api/v1/cronjobs/:id/status", UpdateCronJobStatusEndpoint)
	assert.Equal(t, PATCH, UpdateCronJobStatusMethod)
	assert.Equal(t, "/api/v1/cronjobs/:id", DeleteCronJobEndpoint)
	assert.Equal(t, DELETE, DeleteCronJobMethod)
}
