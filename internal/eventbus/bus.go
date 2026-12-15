package eventbus

import (
	"errors"
	"fmt"
	"sync"
)

var (
	ErrClosed         = errors.New("eventbus: closed")
	ErrInvalidHandler = errors.New("eventbus: invalid subscription")
)

type Handler func(payload any)

type Subscription struct {
	bus   *Bus
	event string
	id    uint64
	once  sync.Once
}

func (s *Subscription) Unsubscribe() {
	if s == nil {
		return
	}
	s.once.Do(func() {
		s.bus.unsubscribe(s.event, s.id)
	})
}

type Bus struct {
	mu       sync.RWMutex
	handlers map[string]map[uint64]Handler
	nextID   uint64
	closed   bool
	wg       sync.WaitGroup
}

func New() *Bus {
	return &Bus{
		handlers: make(map[string]map[uint64]Handler),
	}
}

func (b *Bus) Subscribe(event string, handler Handler) (*Subscription, error) {
	if event == "" || handler == nil {
		return nil, ErrInvalidHandler
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	if b.closed {
		return nil, ErrClosed
	}

	if b.handlers[event] == nil {
		b.handlers[event] = make(map[uint64]Handler)
	}

	id := b.nextID
	b.nextID++
	b.handlers[event][id] = handler

	return &Subscription{bus: b, event: event, id: id}, nil
}

func (b *Bus) unsubscribe(event string, id uint64) {
	b.mu.Lock()
	defer b.mu.Unlock()

	handlers := b.handlers[event]
	delete(handlers, id)
	if len(handlers) == 0 {
		delete(b.handlers, event)
	}
}

func (b *Bus) Publish(event string, payload any) error {
	b.mu.RLock()
	if b.closed {
		b.mu.RUnlock()
		return ErrClosed
	}

	handlers := make([]Handler, 0, len(b.handlers[event]))
	for _, handler := range b.handlers[event] {
		handlers = append(handlers, handler)
	}

	b.wg.Add(1)
	b.mu.RUnlock()
	defer b.wg.Done()

	var firstErr error
	for _, handler := range handlers {
		if err := invoke(handler, payload); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func invoke(handler Handler, payload any) (err error) {
	defer func() {
		if value := recover(); value != nil {
			err = fmt.Errorf("eventbus: handler panic: %v", value)
		}
	}()

	handler(payload)
	return nil
}

func (b *Bus) Close() {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		b.wg.Wait()
		return
	}
	b.closed = true
	b.handlers = nil
	b.mu.Unlock()

	b.wg.Wait()
}
