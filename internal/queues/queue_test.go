package queues

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func TestQueuePushPopFIFO(t *testing.T) {
	q := New[int](2)
	defer q.Close()

	if err := q.Push(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	if err := q.Push(context.Background(), 2); err != nil {
		t.Fatal(err)
	}

	for _, want := range []int{1, 2} {
		got, err := q.Pop(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Fatalf("Pop() = %d, want %d", got, want)
		}
	}
}

func TestQueueNewUsesDefaultCapacityWhenNonPositive(t *testing.T) {
	for _, capacity := range []int{0, -1} {
		q := New[int](capacity)
		if got := cap(q.items); got != 1024 {
			t.Errorf("queue capacity = %d, want 1024 for input %d", got, capacity)
		}
		q.Close()
	}
}

func TestQueuePushAndPopRespectCancellationWhenBlocked(t *testing.T) {
	q := New[int](1)
	defer q.Close()
	if err := q.Push(context.Background(), 1); err != nil {
		t.Fatal(err)
	}

	pushCtx, cancelPush := context.WithCancel(context.Background())
	cancelPush()
	if err := q.Push(pushCtx, 2); !errors.Is(err, context.Canceled) {
		t.Fatalf("Push() error = %v, want context.Canceled", err)
	}

	empty := New[int](1)
	defer empty.Close()
	popCtx, cancelPop := context.WithCancel(context.Background())
	cancelPop()
	if _, err := empty.Pop(popCtx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Pop() error = %v, want context.Canceled", err)
	}
}

func TestQueueConsumeProcessesItemsUntilCanceled(t *testing.T) {
	q := New[int](3)
	defer q.Close()
	for _, item := range []int{3, 5, 8} {
		if err := q.Push(context.Background(), item); err != nil {
			t.Fatal(err)
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	var got []int
	q.Consume(ctx, func(item int) {
		got = append(got, item)
		if len(got) == 3 {
			cancel()
		}
	})

	if !reflect.DeepEqual(got, []int{3, 5, 8}) {
		t.Fatalf("Consume() got %v, want [3 5 8]", got)
	}
}

func TestQueueCloseRejectsPushWhenFull(t *testing.T) {
	q := New[int](1)
	if err := q.Push(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	q.Close()

	if err := q.Push(context.Background(), 2); !errors.Is(err, ErrClosed) {
		t.Fatalf("Push() error = %v, want ErrClosed", err)
	}
	q.Close()
}
