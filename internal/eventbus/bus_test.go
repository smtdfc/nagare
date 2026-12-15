package eventbus

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSubscribe_ValidatesEventAndHandler(t *testing.T) {
	bus := New()
	t.Cleanup(bus.Close)

	_, err := bus.Subscribe("", func(any) {})
	assert.ErrorIs(t, err, ErrInvalidHandler)

	_, err = bus.Subscribe("event", nil)
	assert.ErrorIs(t, err, ErrInvalidHandler)
}

func TestPublish_DeliversOnlyToMatchingSubscribers(t *testing.T) {
	bus := New()
	t.Cleanup(bus.Close)

	var first, second atomic.Int32
	_, err := bus.Subscribe("a", func(payload any) {
		assert.Equal(t, "hello", payload)
		first.Add(1)
	})
	require.NoError(t, err)
	_, err = bus.Subscribe("b", func(any) { second.Add(1) })
	require.NoError(t, err)

	require.NoError(t, bus.Publish("a", "hello"))

	assert.Equal(t, int32(1), first.Load())
	assert.Equal(t, int32(0), second.Load())
}

func TestPublish_MultipleHandlersForSameEvent(t *testing.T) {
	bus := New()
	t.Cleanup(bus.Close)

	var count atomic.Int32
	for i := 0; i < 3; i++ {
		_, err := bus.Subscribe("event", func(any) { count.Add(1) })
		require.NoError(t, err)
	}

	require.NoError(t, bus.Publish("event", 1))
	assert.Equal(t, int32(3), count.Load())
}

func TestUnsubscribe_StopsDelivery(t *testing.T) {
	bus := New()
	t.Cleanup(bus.Close)

	var count atomic.Int32
	sub, err := bus.Subscribe("event", func(any) { count.Add(1) })
	require.NoError(t, err)

	require.NoError(t, bus.Publish("event", nil))
	sub.Unsubscribe()
	sub.Unsubscribe()
	require.NoError(t, bus.Publish("event", nil))

	assert.Equal(t, int32(1), count.Load())
}

func TestPublish_AfterClose(t *testing.T) {
	bus := New()
	bus.Close()

	assert.ErrorIs(t, bus.Publish("event", nil), ErrClosed)
	_, err := bus.Subscribe("event", func(any) {})
	assert.ErrorIs(t, err, ErrClosed)

	bus.Close()
}

func TestPublish_HandlerPanicBecomesError(t *testing.T) {
	bus := New()
	t.Cleanup(bus.Close)

	_, err := bus.Subscribe("event", func(any) { panic("boom") })
	require.NoError(t, err)

	err = bus.Publish("event", nil)
	assert.ErrorContains(t, err, "handler panic: boom")
}

func TestPublish_ConcurrentCallsAreSafe(t *testing.T) {
	bus := New()
	t.Cleanup(bus.Close)

	var total atomic.Int32
	_, err := bus.Subscribe("event", func(any) { total.Add(1) })
	require.NoError(t, err)

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(value int) {
			defer wg.Done()
			assert.NoError(t, bus.Publish("event", fmt.Sprintf("payload-%d", value)))
		}(i)
	}
	wg.Wait()

	assert.Equal(t, int32(50), total.Load())
}
