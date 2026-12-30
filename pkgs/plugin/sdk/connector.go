package sdk

import (
	"context"
	"encoding/json"
	"log/slog"
	"net"
	"sync"

	"github.com/nagare-agent/nagare/v2/pkgs/ipc"
	contracts "github.com/nagare-agent/nagare/v2/pkgs/plugin/contracts"
)

type Connector struct {
	conn     net.Conn
	mu       sync.Mutex
	onEvent  func(*contracts.Payload[any])
	logger   *slog.Logger
	done     chan struct{}
	doneOnce sync.Once
}

func NewConnector(onEvent func(*contracts.Payload[any]), log ...*slog.Logger) *Connector {
	var logger *slog.Logger
	if len(log) > 0 {
		logger = log[0]
	}
	return &Connector{
		onEvent: onEvent,
		logger:  logger,
		done:    make(chan struct{}),
	}
}

func (c *Connector) Connect(ctx context.Context, path string) error {
	conn, err := ipc.Dial(ctx, path)
	if err != nil {
		return err
	}
	c.conn = conn
	go c.listenLoop()

	return nil
}

func (c *Connector) listenLoop() {
	defer func() {
		if err := c.Close(); err != nil && c.logger != nil {
			c.logger.Debug("close plugin connector failed", "err", err)
		}
		c.doneOnce.Do(func() { close(c.done) })
	}()

	for {
		msg, err := ipc.ReadMessage(c.conn)
		if err != nil {
			if c.logger != nil {
				c.logger.Warn("read plugin event failed", "err", err)
			}
			break
		}

		if c.onEvent != nil {
			var payload contracts.Payload[any]
			if err := json.Unmarshal(msg, &payload); err != nil {
				if c.logger != nil {
					c.logger.Warn("decode plugin event failed", "err", err)
				}
				continue
			}
			c.onEvent(&payload)
		}
	}
}

func (c *Connector) Wait(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-c.done:
		return nil
	}
}

func (c *Connector) Send(eventType contracts.Event, data any, requestID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn == nil {
		return ErrConnectionNotReady
	}

	payload := contracts.Payload[any]{
		Event:     eventType,
		Data:      data,
		RequestID: requestID,
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return ErrCreatePayloadFailed
	}

	return ipc.WriteMessage(c.conn, payloadBytes)
}

func (c *Connector) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn != nil {
		err := c.conn.Close()
		c.conn = nil
		return err
	}
	return nil
}
