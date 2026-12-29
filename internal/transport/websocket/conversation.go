package ws

import (
	"context"
	"fmt"

	"github.com/olahol/melody"
	"github.com/nagare-agent/nagare/v2/internal/conversation"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	dtos "github.com/nagare-agent/nagare/v2/pkgs/dtos/websocket"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
)

func buildConversationRoomName(t string, id string) string {
	return fmt.Sprintf("room:conversation:%s:%s", t, id)
}

type ConversationHandler struct {
	sessionMgr *conversation.SessionManager
	logger     *logger.Logger
}

func (c *ConversationHandler) OnListen(s *melody.Session, w *Coordinator, payload *dtos.Payload[any]) {
	ctx := context.Background()
	data, err := GetData[dtos.ListenConversationPayload](payload)
	if err != nil {
		_ = SendMessage(s, dtos.ListenConversationError, dtos.ListenConversationErrorPayload{
			Cause: apperrors.ErrPayloadInvalid.Message,
		}, payload.RequestID)
		return
	}

	_, err = c.sessionMgr.GetUserSession(ctx, data.SessionID)
	if err != nil {
		_ = SendMessage(s, dtos.ListenConversationError, dtos.ListenConversationErrorPayload{
			Cause: err.Error(),
		}, payload.RequestID)
		return
	}

	w.JoinRoom(buildConversationRoomName("user", data.SessionID), s)
	c.logger.Info("Conversation listener registered", "session_id", data.SessionID)

	_ = SendMessage(s, dtos.ListenConversationSuccess, dtos.EmptyData, payload.RequestID)
}

func (c *ConversationHandler) OnUnlisten(s *melody.Session, w *Coordinator, payload *dtos.Payload[any]) {
	data, err := GetData[dtos.UnlistenConversationPayload](payload)
	if err != nil {
		_ = SendMessage(s, dtos.UnlistenConversationError, dtos.UnlistenConversationErrorPayload{
			Cause: apperrors.ErrPayloadInvalid.Message,
		}, payload.RequestID)
		return
	}

	w.LeaveRoom(buildConversationRoomName("user", data.SessionID), s)
	c.logger.Info("Conversation listener removed", "session_id", data.SessionID)

	_ = SendMessage(s, dtos.UnlistenConversationSuccess, dtos.EmptyData, payload.RequestID)
}

// @Injectable
func NewConversationHandler(sessionMgr *conversation.SessionManager, logger *logger.Logger) *ConversationHandler {
	return &ConversationHandler{
		sessionMgr: sessionMgr,
		logger:     logger,
	}
}
