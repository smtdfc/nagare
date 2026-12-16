package eventbus

type EventBus struct {
	*Bus
}

// @Injectable
func ProvideEventBus() *EventBus {
	return &EventBus{Bus: New()}
}
