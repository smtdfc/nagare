package services

import (
	"context"
	"testing"

	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStatusService_StatusAndSampling(t *testing.T) {
	service := NewStatusService(logger.NewLogger())
	ctx := context.Background()

	status, err := service.Status(ctx)
	require.NoError(t, err)
	assert.Greater(t, status.MemoryRSSBytes, uint64(0))
	assert.GreaterOrEqual(t, status.CPUPercent, 0.0)
	assert.LessOrEqual(t, status.CPUPercent, 100.0)
	require.Len(t, status.Samples, 1)

	again, err := service.Status(ctx)
	require.NoError(t, err)
	assert.Len(t, again.Samples, 1, "samples inside the interval must not duplicate")
}
