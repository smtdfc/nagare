package mappers

import (
	"testing"
	"time"

	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCronJobMapper_ToDto(t *testing.T) {
	next := time.Now().Add(time.Hour)
	last := time.Now().Add(-time.Hour)
	entity := &domains.CronJob{
		ID:          "cronjob-1",
		Name:        "Morning report",
		SessionID:   "session-1",
		Prompt:      "Summarize yesterday",
		CronExpr:    "0 9 * * *",
		IsActive:    true,
		NextRunTime: &next,
		LastRunTime: &last,
	}

	dto := NewCronJobMapper().ToDto(entity)

	require.NotNil(t, dto)
	assert.Equal(t, entity.ID, dto.ID)
	assert.Equal(t, entity.Name, dto.Name)
	assert.Equal(t, entity.SessionID, dto.SessionID)
	assert.Equal(t, entity.Prompt, dto.Prompt)
	assert.Equal(t, entity.CronExpr, dto.CronExpr)
	assert.Equal(t, string(domains.CronJobStatusScheduled), dto.Status)
	assert.Equal(t, &next, dto.NextRunTime)
	assert.Equal(t, &last, dto.LastRunTime)
}

func TestCronJobMapper_ToDtoPausedAndNil(t *testing.T) {
	mapper := NewCronJobMapper()

	assert.Nil(t, mapper.ToDto(nil))

	dto := mapper.ToDto(&domains.CronJob{IsActive: false})
	assert.Equal(t, string(domains.CronJobStatusPaused), dto.Status)
}
