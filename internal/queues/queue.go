package queues

import (
	"context"
	"errors"
	"sync"
)

var ErrClosed = errors.New("queue: closed")

type Queue[T any] struct {
	items chan T
	done  chan struct{}
	once  sync.Once
}

func New[T any](capacity int) *Queue[T] {
	if capacity < 1 {
		capacity = 1024
	}
	return &Queue[T]{
		items: make(chan T, capacity),
		done:  make(chan struct{}),
	}
}

func (q *Queue[T]) Push(ctx context.Context, item T) error {
	select {
	case q.items <- item:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-q.done:
		return ErrClosed
	}
}

func (q *Queue[T]) Pop(ctx context.Context) (T, error) {
	var zero T
	select {
	case item := <-q.items:
		return item, nil
	case <-ctx.Done():
		return zero, ctx.Err()
	case <-q.done:
		return zero, ErrClosed
	}
}

func (q *Queue[T]) Consume(ctx context.Context, handle func(T)) {
	if handle == nil {
		return
	}
	for {
		item, err := q.Pop(ctx)
		if err != nil {
			return
		}
		handle(item)
	}
}

func (q *Queue[T]) Close() {
	q.once.Do(func() { close(q.done) })
}
