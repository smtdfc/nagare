package ws

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"

	dtos "github.com/nagare-agent/nagare/v2/pkgs/dtos/websocket"
	"github.com/nagare-agent/nagare/v2/pkgs/helpers"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/olahol/melody"
)

type EventHandler func(s *melody.Session, w *Coordinator, payload *dtos.Payload[any])

type Coordinator struct {
	mu             sync.RWMutex
	melodyInstance *melody.Melody
	rooms          map[string]map[*melody.Session]bool
	handlers       map[dtos.Event]EventHandler
	logger         *logger.Logger

	conversationHandler *ConversationHandler
}

func (w *Coordinator) JoinRoom(roomID string, s *melody.Session) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if _, exists := w.rooms[roomID]; !exists {
		w.rooms[roomID] = make(map[*melody.Session]bool)
	}
	w.rooms[roomID][s] = true
}

func (w *Coordinator) HasRoomClients(roomID string) bool {
	w.mu.RLock()
	defer w.mu.RUnlock()

	clients, exists := w.rooms[roomID]
	return exists && len(clients) > 0
}

func (w *Coordinator) LeaveRoom(roomID string, s *melody.Session) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if clients, exists := w.rooms[roomID]; exists {
		delete(clients, s)
		if len(clients) == 0 {
			delete(w.rooms, roomID)
		}
	}
}

func (w *Coordinator) LeaveAllRooms(s *melody.Session) {
	w.mu.Lock()
	defer w.mu.Unlock()

	for roomID, clients := range w.rooms {
		if _, exists := clients[s]; exists {
			delete(clients, s)
			if len(clients) == 0 {
				delete(w.rooms, roomID)
			}
		}
	}
}

func BroadcastToRoom[T any](w *Coordinator, roomID string, event dtos.Event, data T, requestID string, exclude *melody.Session) error {
	w.mu.RLock()
	defer w.mu.RUnlock()

	clients, exists := w.rooms[roomID]
	if !exists || len(clients) == 0 {
		return fmt.Errorf("websocket room %q has no clients", roomID)
	}

	raw, err := helpers.MarshalJson(&dtos.Payload[T]{
		Event:     event,
		Data:      data,
		RequestID: requestID,
	})
	if err != nil {
		return err
	}

	msgBytes := []byte(raw)

	var writeErrors []error
	for client := range clients {
		if exclude != nil && client == exclude {
			continue
		}
		if err := client.Write(msgBytes); err != nil {
			writeErrors = append(writeErrors, fmt.Errorf("write to websocket client: %w", err))
		}
	}

	return errors.Join(writeErrors...)
}

func (w *Coordinator) parseMessage(msg []byte) (*dtos.Payload[any], error) {
	return helpers.UnmarshalJson[dtos.Payload[any]](string(msg))
}

func (w *Coordinator) handleMessage(s *melody.Session, msg []byte) {
	message, err := w.parseMessage(msg)
	if err != nil {
		if w.logger != nil {
			w.logger.Warn("parse websocket message failed", "err", err)
		}
		if s != nil {
			if closeErr := s.Close(); closeErr != nil && w.logger != nil {
				w.logger.Debug("close websocket session after parse failure failed", "err", closeErr)
			}
		}
		return
	}

	w.mu.RLock()
	handler, exists := w.handlers[message.Event]
	w.mu.RUnlock()

	if exists && handler != nil {
		handler(s, w, message)
		return
	}
	if w.logger != nil {
		w.logger.Debug("no handler for websocket event", "event", message.Event)
	}
}

func SendMessage[T any](s *melody.Session, event dtos.Event, data T, requestID string) error {
	if s == nil {
		return fmt.Errorf("websocket session is nil")
	}

	raw, err := helpers.MarshalJson(&dtos.Payload[T]{
		Event:     event,
		Data:      data,
		RequestID: requestID,
	})

	if err != nil {
		return fmt.Errorf("failed to marshal websocket payload: %w", err)
	}

	if err := s.Write([]byte(raw)); err != nil {
		return fmt.Errorf("failed to write messages to session: %w", err)
	}

	return nil
}

func GetData[T any](payload *dtos.Payload[any]) (*T, error) {
	if payload == nil || payload.Data == nil {
		return nil, fmt.Errorf("payload or data is nil")
	}

	bytesData, err := json.Marshal(payload.Data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload data: %w", err)
	}

	var result T
	if err := json.Unmarshal(bytesData, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal into target type %T: %w", (*T)(nil), err)
	}

	return &result, nil
}

func (w *Coordinator) handleDisconnect(s *melody.Session) {
	w.LeaveAllRooms(s)
}

func (w *Coordinator) On(event dtos.Event, handler EventHandler) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.handlers[event] = handler
}

func (w *Coordinator) Start() {
	if w.conversationHandler != nil {
		w.On(dtos.ListenConversation, w.conversationHandler.OnListen)
		w.On(dtos.UnlistenConversation, w.conversationHandler.OnUnlisten)
	}

	w.melodyInstance.HandleMessage(w.handleMessage)
	w.melodyInstance.HandleDisconnect(w.handleDisconnect)
}

// @Injectable
func NewWebsocketCoordinator(melodyInstance *melody.Melody, conversationHandler *ConversationHandler, log *logger.Logger) *Coordinator {
	return &Coordinator{
		melodyInstance:      melodyInstance,
		rooms:               make(map[string]map[*melody.Session]bool),
		handlers:            make(map[dtos.Event]EventHandler),
		logger:              &logger.Logger{Logger: log.Logger.With("module", "websocket")},
		conversationHandler: conversationHandler,
	}
}
