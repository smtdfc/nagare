package websocket

type Event string
type Payload[T any] struct {
	Event     Event  `json:"event"`
	RequestID string `json:"request_id"`
	Data      T      `json:"data"`
}

var EmptyData = map[any]any{}
