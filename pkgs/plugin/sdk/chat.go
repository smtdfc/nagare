package sdk

import (
	"context"
	"errors"

	contracts "github.com/nagare-agent/nagare/v2/pkgs/plugin/contracts"
)

func (p *PluginClient) PrepareChatChannel(ctx context.Context, channelID string, channelName string) error {
	payload := contracts.PrepareChatChannelEventPayload{
		ChannelID:   channelID,
		ChannelName: channelName,
	}

	resp, err := sendAndWait[contracts.PrepareChatChannelSuccessEventPayload, contracts.PrepareChatChannelFailedEventPayload](
		ctx,
		p,
		contracts.PrepareChatChannelEvent,
		payload,
		contracts.PrepareChatChannelFailedEvent,
		contracts.PrepareChatChannelSuccessEvent,
	)
	if err != nil {
		p.Logger.Error("failed to prepare chat channel", "channelID", channelID, "error", err)
		return err
	}

	if !resp.IsSuccess {
		p.Logger.Error("failed to prepare chat channel", "channelID", channelID, "error", resp.Error)
		return errors.New(resp.Error.Cause)
	}

	return nil
}

func (p *PluginClient) RegisterChatListener(ctx context.Context, sessionID string) error {
	payload := contracts.RegisterChatListenerEventPayload{
		SessionID: sessionID,
	}

	resp, err := sendAndWait[contracts.RegisterChaListenerSuccessEventPayload, contracts.RegisterChaListenerFailedEventPayload](
		ctx,
		p,
		contracts.RegisterChatListenerEvent,
		payload,
		contracts.RegisterChatListenerFailedEvent,
		contracts.RegisterChatListenerSuccessEvent,
	)
	if err != nil {
		p.Logger.Error("failed to register chat listener", "sessionID", sessionID, "error", err)
		return err
	}

	if !resp.IsSuccess {
		p.Logger.Error("failed to register chat listener", "sessionID", sessionID, "error", err)
		return errors.New(resp.Error.Cause)
	}

	return nil
}

func (p *PluginClient) SendChatMessage(ctx context.Context, channelID string, text string) error {
	payload := contracts.SendChatMessageEventPayload{
		ChannelID: channelID,
		Text:      text,
	}

	resp, err := sendAndWait[contracts.SendChatMessageSuccessEventPayload, contracts.SendChatMessageFailedEventPayload](
		ctx,
		p,
		contracts.SendChatMessageEvent,
		payload,
		contracts.SendChatMessageFailedEvent,
		contracts.SendChatMessageSuccessEvent,
	)
	if err != nil {
		p.Logger.Error("failed to send chat message", "channelID", channelID, "error", err)
		return err
	}

	if !resp.IsSuccess {
		p.Logger.Error("failed to send chat message", "channelID", channelID, "error", resp.Error)
		return errors.New(resp.Error.Cause)
	}

	return nil
}

func (p *PluginClient) ResetChatChannel(ctx context.Context, channelID string) error {
	payload := contracts.ResetChatChannelEventPayload{
		ChannelID: channelID,
	}

	resp, err := sendAndWait[contracts.ResetChatChannelSuccessEventPayload, contracts.ResetChatChannelFailedEventPayload](
		ctx,
		p,
		contracts.ResetChatChannelEvent,
		payload,
		contracts.ResetChatChannelFailedEvent,
		contracts.ResetChatChannelSuccessEvent,
	)
	if err != nil {
		p.Logger.Error("failed to reset chat channel", "error", err)
		return err
	}

	if !resp.IsSuccess {
		p.Logger.Error("failed to reset chat channel", "error", resp.Error)
		return errors.New(resp.Error.Cause)
	}

	return nil
}

func (p *PluginClient) SubmitToolApproval(ctx context.Context, channelID, approvalRequestID string, accept bool) error {
	resp, err := sendAndWait[contracts.SubmitToolApprovalSuccessEventPayload, contracts.SubmitToolApprovalFailedEventPayload](
		ctx,
		p,
		contracts.SubmitToolApprovalEvent,
		contracts.SubmitToolApprovalEventPayload{
			ChannelID:         channelID,
			ApprovalRequestID: approvalRequestID,
			Accept:            accept,
		},
		contracts.SubmitToolApprovalFailedEvent,
		contracts.SubmitToolApprovalSuccessEvent,
	)
	if err != nil {
		return err
	}
	if !resp.IsSuccess {
		return errors.New(resp.Error.Cause)
	}
	return nil
}
