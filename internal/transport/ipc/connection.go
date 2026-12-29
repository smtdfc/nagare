package ipc

import (
	"encoding/json"
	"errors"
	"net"
	"sync"

	"github.com/nagare-agent/nagare/v2/pkgs/ipc"
)

var ErrConnectionClosed = errors.New("ipc: connection closed")

type Connection struct {
	id string

	conn   net.Conn
	mu     sync.Mutex
	closed bool
}

func NewConnection(conn net.Conn) *Connection {
	return &Connection{
		id:   newConnectionID(),
		conn: conn,
	}
}

func (c *Connection) ID() string {
	return c.id
}

func (c *Connection) Send(event string, data any, requestID string) error {
	raw, err := json.Marshal(Event{
		Name:      event,
		RequestID: requestID,
		Data:      data,
	})
	if err != nil {
		return err
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return ErrConnectionClosed
	}

	return ipc.WriteMessage(c.conn, raw)
}

func (c *Connection) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return nil
	}
	c.closed = true

	return c.conn.Close()
}
