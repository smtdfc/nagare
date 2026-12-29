package host

import (
	"context"

	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/eventbus"

	ipcContract "github.com/nagare-agent/nagare/v2/internal/transport/ipc/contract"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
	contracts "github.com/nagare-agent/nagare/v2/pkgs/plugin/contracts"
)

func (h *PluginHost) handlePrepareChatChannel(connection ipcContract.Connection, event ipcContract.Event) {
	pluginConn, ok := h.requireScope(connection, domains.ChatFeature)
	if !ok {
		_ = send(connection, contracts.PrepareChatChannelFailedEvent, &contracts.PrepareChatChannelFailedEventPayload{Cause: "plugin not supported this feature"}, event.RequestID)
		return
	}

	data, err := getPayloadData[contracts.PrepareChatChannelEventPayload](event.Data)
	if err != nil {
		_ = send(connection, contracts.PrepareChatChannelFailedEvent, &contracts.PrepareChatChannelFailedEventPayload{Cause: "failed to parse payload"}, event.RequestID)
		return
	}

	if _, err := h.sessionMgr.PreparePluginSession(context.Background(), data.ChannelID, pluginConn.pluginID); err != nil {
		_ = send(connection, contracts.PrepareChatChannelFailedEvent, &contracts.PrepareChatChannelFailedEventPayload{ChannelID: data.ChannelID, Cause: err.Error()}, event.RequestID)
		return
	}

	_ = send(connection, contracts.PrepareChatChannelSuccessEvent, &contracts.PrepareChatChannelSuccessEventPayload{ChannelID: data.ChannelID}, event.RequestID)
}

func (h *PluginHost) handleRegisterChatListener(connection ipcContract.Connection, event ipcContract.Event) {
	pluginConn, ok := h.requireScope(connection, domains.ChatFeature)
	if !ok {
		_ = send(connection, contracts.RegisterChatListenerFailedEvent, &contracts.RegisterChaListenerFailedEventPayload{Cause: "plugin not supported this feature"}, event.RequestID)
		return
	}

	data, err := getPayloadData[contracts.RegisterChatListenerEventPayload](event.Data)
	if err != nil {
		_ = send(connection, contracts.RegisterChatListenerFailedEvent, &contracts.RegisterChaListenerFailedEventPayload{Cause: "failed to parse payload"}, event.RequestID)
		return
	}

	if _, err := h.sessionMgr.GetSession(context.Background(), data.SessionID); err != nil {
		_ = send(connection, contracts.RegisterChatListenerFailedEvent, &contracts.RegisterChaListenerFailedEventPayload{Cause: err.Error()}, event.RequestID)
		return
	}

	h.mu.Lock()
	if _, exists := h.chatListeners[data.SessionID]; exists {
		h.mu.Unlock()
		_ = send(connection, contracts.RegisterChatListenerFailedEvent, &contracts.RegisterChaListenerFailedEventPayload{Cause: apperrors.ErrMultipleChatListeners.Error()}, event.RequestID)
		return
	}
	h.chatListeners[data.SessionID] = pluginConn
	h.mu.Unlock()

	_ = send(connection, contracts.RegisterChatListenerSuccessEvent, &contracts.RegisterChaListenerSuccessEventPayload{}, event.RequestID)
}

func (h *PluginHost) handleSendChatMessage(connection ipcContract.Connection, event ipcContract.Event) {
	pluginConn, ok := h.requireScope(connection, domains.ChatFeature)
	if !ok {
		_ = send(connection, contracts.SendChatMessageFailedEvent, &contracts.SendChatMessageFailedEventPayload{Cause: "plugin not supported this feature"}, event.RequestID)
		return
	}

	data, err := getPayloadData[contracts.SendChatMessageEventPayload](event.Data)
	if err != nil {
		_ = send(connection, contracts.SendChatMessageFailedEvent, &contracts.SendChatMessageFailedEventPayload{Cause: "failed to parse payload"}, event.RequestID)
		return
	}

	session, err := h.sessionMgr.GetPluginSessionByChannel(context.Background(), data.ChannelID, pluginConn.pluginID)
	if err != nil {
		_ = send(connection, contracts.SendChatMessageFailedEvent, &contracts.SendChatMessageFailedEventPayload{Cause: err.Error()}, event.RequestID)
		return
	}

	if err := h.sessionMgr.EnsureChannelAllowsMessages(context.Background(), session.ID); err != nil {
		_ = send(connection, contracts.SendChatMessageFailedEvent, &contracts.SendChatMessageFailedEventPayload{Cause: err.Error()}, event.RequestID)
		return
	}

	err = h.eventBus.Publish(eventbus.SendConversationMessageEvent, eventbus.Payload{
		Data: eventbus.SendConversationMessage{
			InvokeID:  h.newInvokeID(),
			SessionID: session.ID,
			ChannelID: data.ChannelID,
			Role:      eventbus.ConversationRolePlugin,
			Message:   []message.Message{message.NewTextMessage(data.Text, message.User)},
		},
	})
	if err != nil {
		_ = send(connection, contracts.SendChatMessageFailedEvent, &contracts.SendChatMessageFailedEventPayload{Cause: err.Error()}, event.RequestID)
		return
	}

	_ = send(connection, contracts.SendChatMessageSuccessEvent, &contracts.SendChatMessageSuccessEventPayload{ChannelID: data.ChannelID}, event.RequestID)
}

func (h *PluginHost) handleResetChatChannel(connection ipcContract.Connection, event ipcContract.Event) {
	pluginConn, ok := h.requireScope(connection, domains.ChatFeature)
	if !ok {
		_ = send(connection, contracts.ResetChatChannelFailedEvent, &contracts.ResetChatChannelFailedEventPayload{Cause: "plugin not supported this feature"}, event.RequestID)
		return
	}

	data, err := getPayloadData[contracts.ResetChatChannelEventPayload](event.Data)
	if err != nil {
		_ = send(connection, contracts.ResetChatChannelFailedEvent, &contracts.ResetChatChannelFailedEventPayload{Cause: "failed to parse payload"}, event.RequestID)
		return
	}

	if err := h.sessionMgr.ResetChatChannel(context.Background(), data.ChannelID, pluginConn.pluginID); err != nil {
		_ = send(connection, contracts.ResetChatChannelFailedEvent, &contracts.ResetChatChannelFailedEventPayload{Cause: err.Error()}, event.RequestID)
		return
	}

	_ = send(connection, contracts.ResetChatChannelSuccessEvent, &contracts.ResetChatChannelSuccessEventPayload{ChannelID: data.ChannelID}, event.RequestID)
}

func (h *PluginHost) handleSubmitToolApproval(connection ipcContract.Connection, event ipcContract.Event) {
	pluginConn, ok := h.requireScope(connection, domains.ChatFeature)
	if !ok {
		_ = send(connection, contracts.SubmitToolApprovalFailedEvent, &contracts.SubmitToolApprovalFailedEventPayload{Cause: "plugin not supported this feature"}, event.RequestID)
		return
	}

	data, err := getPayloadData[contracts.SubmitToolApprovalEventPayload](event.Data)
	if err != nil || data.ChannelID == "" || data.ApprovalRequestID == "" {
		_ = send(connection, contracts.SubmitToolApprovalFailedEvent, &contracts.SubmitToolApprovalFailedEventPayload{Cause: "invalid approval payload"}, event.RequestID)
		return
	}

	session, err := h.sessionMgr.GetPluginSessionByChannel(context.Background(), data.ChannelID, pluginConn.pluginID)
	if err != nil {
		_ = send(connection, contracts.SubmitToolApprovalFailedEvent, &contracts.SubmitToolApprovalFailedEventPayload{Cause: err.Error()}, event.RequestID)
		return
	}

	err = h.approvalMgr.RespondFromPlugin(context.Background(), pluginConn.pluginID, data.ChannelID, session.ID, eventbus.Approval{
		RequestID: data.ApprovalRequestID,
		Approved:  data.Accept,
	})
	if err != nil {
		_ = send(connection, contracts.SubmitToolApprovalFailedEvent, &contracts.SubmitToolApprovalFailedEventPayload{Cause: err.Error()}, event.RequestID)
		return
	}

	_ = send(connection, contracts.SubmitToolApprovalSuccessEvent, &contracts.SubmitToolApprovalSuccessEventPayload{}, event.RequestID)
}
