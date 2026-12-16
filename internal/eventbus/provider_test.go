package eventbus

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProvideEventBus(t *testing.T) {
	bus := ProvideEventBus()
	require.NotNil(t, bus)
	assert.NotNil(t, bus)
	bus.Close()
}
