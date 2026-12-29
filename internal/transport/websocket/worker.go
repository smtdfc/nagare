package ws

import (
	"context"

	"github.com/nagare-agent/nagare/v2/internal/queues"
	dtos "github.com/nagare-agent/nagare/v2/pkgs/dtos/websocket"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
)

type WebsocketWorker struct {
	conversationMessageQueue queues.ConversationMessageQueue
	wsCoordinator            *Coordinator
	logger                   *logger.Logger
}

func (w *WebsocketWorker) Do() {
	ctx := context.Background()

	go func() {
		w.conversationMessageQueue.Consume(ctx, func(cmc queues.ConversationMessageChunk) {
			roomID := buildConversationRoomName("user", cmc.SessionID)
			if !w.wsCoordinator.HasRoomClients(roomID) {
				return
			}

			err := BroadcastToRoom(
				w.wsCoordinator,
				roomID,
				dtos.ConversationMessage,
				dtos.ConversationMessagePayload{
					Message:   cmc.Chunk,
					SessionID: cmc.SessionID,
					Seq:       cmc.Seq,
				},
				cmc.InvokeID,
				nil,
			)

			if err != nil {
				w.logger.Warn("Failed to broadcast to room", "room_id", roomID, "err", err, "invoke_id", cmc.InvokeID, "session_id", cmc.SessionID)
			}
		})
	}()
}

// @Injectable
func NewWebsocketWorker(conversationMessageQueue queues.ConversationMessageQueue, wsCoordinator *Coordinator, logger *logger.Logger) *WebsocketWorker {
	return &WebsocketWorker{
		conversationMessageQueue: conversationMessageQueue,
		wsCoordinator:            wsCoordinator,
		logger:                   logger,
	}
}
