package ws

import (
	"context"
	"fmt"

	"github.com/nagare-agent/nagare/v2/internal/conversation"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	dtos "github.com/nagare-agent/nagare/v2/pkgs/dtos/websocket"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/olahol/melody"
)

func buildConversationRoomName(t string, id string) string {
	return fmt.Sprintf("room:conversation:%s:%s", t, id)
}

type ConversationHandler struct {
	sessionMgr *conversation.SessionManager
	logger     *logger.Logger
}

func (c *ConversationHandler) sendMessage(s *melody.Session, event dtos.Event, data any, requestID string) {
	if err := SendMessage(s, event, data, requestID); err != nil && c.logger != nil {
		c.logger.Warn("send websocket message failed", "event", event, "request_id", requestID, "err", err)
	}
}

func (c *ConversationHandler) OnListen(s *melody.Session, w *Coordinator, payload *dtos.Payload[any]) {
	ctx := context.Background()
	data, err := GetData[dtos.ListenConversationPayload](payload)
	if err != nil {
		if c.logger != nil {
			c.logger.Warn("decode listen conversation payload failed", "request_id", payload.RequestID, "err", err)
		}
		c.sendMessage(s, dtos.ListenConversationError, dtos.ListenConversationErrorPayload{
			Cause: apperrors.ErrPayloadInvalid.Message,
		}, payload.RequestID)
		return
	}

	_, err = c.sessionMgr.GetUserSession(ctx, data.SessionID)
	if err != nil {
		if c.logger != nil {
			c.logger.Warn("resolve websocket conversation session failed", "session_id", data.SessionID, "request_id", payload.RequestID, "err", err)
		}
		c.sendMessage(s, dtos.ListenConversationError, dtos.ListenConversationErrorPayload{
			Cause: err.Error(),
		}, payload.RequestID)
		return
	}

	w.JoinRoom(buildConversationRoomName("user", data.SessionID), s)
	c.logger.Info("Conversation listener registered", "session_id", data.SessionID)

	c.sendMessage(s, dtos.ListenConversationSuccess, dtos.EmptyData, payload.RequestID)
}

func (c *ConversationHandler) OnUnlisten(s *melody.Session, w *Coordinator, payload *dtos.Payload[any]) {
	data, err := GetData[dtos.UnlistenConversationPayload](payload)
	if err != nil {
		if c.logger != nil {
			c.logger.Warn("decode unlisten conversation payload failed", "request_id", payload.RequestID, "err", err)
		}
		c.sendMessage(s, dtos.UnlistenConversationError, dtos.UnlistenConversationErrorPayload{
			Cause: apperrors.ErrPayloadInvalid.Message,
		}, payload.RequestID)
		return
	}

	w.LeaveRoom(buildConversationRoomName("user", data.SessionID), s)
	c.logger.Info("Conversation listener removed", "session_id", data.SessionID)

	c.sendMessage(s, dtos.UnlistenConversationSuccess, dtos.EmptyData, payload.RequestID)
}

// @Injectable
func NewConversationHandler(sessionMgr *conversation.SessionManager, log *logger.Logger) *ConversationHandler {
	return &ConversationHandler{
		sessionMgr: sessionMgr,
		logger:     &logger.Logger{Logger: log.Logger.With("module", "websocket-conversation")},
	}
}
