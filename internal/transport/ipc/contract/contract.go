package contract

// Event is the transport envelope every IPC endpoint receives. Handlers route
// on Name and decode Data into their own payload type.
type Event struct {
	Name      string `json:"event"`
	RequestID string `json:"requestID"`
	Data      any    `json:"data"`
}

// Connection is the subset of an IPC connection a handler is allowed to use.
type Connection interface {
	ID() string
	Send(event string, data any, requestID string) error
}

// Handler consumes events from the gateway. HandleEvent reports whether the
// handler owns the event so the gateway can stop dispatching it.
type Handler interface {
	HandleEvent(connection Connection, event Event) bool
	HandleDisconnect(connection Connection)
}
