package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/smtdfc/nagare/pkgs/message"
)

func (tp *TelegramPlugin) OnReceivedChatMessage(channelID, chunk string) {
	chatIntID, err := strconv.ParseInt(channelID, 10, 64)
	if err != nil {
		return
	}

	var head struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal([]byte(chunk), &head); err != nil {
		return
	}

	switch head.Type {
	case string(message.HumanApprovalRequest):
		var approval message.HumanApprovalRequestMessage
		if err := json.Unmarshal([]byte(chunk), &approval); err != nil {
			return
		}

		text := fmt.Sprintf("⚠️ *Approval required*\n\n%s\n\nDo you allow this tool execution?", escapeMarkdownV2(approval.Prompt))

		params := tu.Message(tu.ID(chatIntID), text)
		params.ParseMode = "MarkdownV2"
		params.ReplyMarkup = tp.approvalKeyboard(approval.RequestID)

		sent, err := tp.bot.SendMessage(context.Background(), params)
		if err != nil {
			tp.logger().Error("failed to send approval request", "requestID", approval.RequestID, "channelID", channelID, "error", err)
			return
		}

		tp.setPendingApproval(approval.RequestID, channelID, sent.MessageID)

	case string(message.Text):
		var textMsg message.TextMessage
		if err := json.Unmarshal([]byte(chunk), &textMsg); err != nil {
			return
		}
		if textMsg.Role != message.Agent {
			return
		}
		buf := tp.getOrCreateBuffer(channelID)
		buf.Append(textMsg.Content)

	case string(message.AgentInvocationError), string(message.ResponseFailed):
		var errMsg struct {
			Error string `json:"error"`
		}
		if err := json.Unmarshal([]byte(chunk), &errMsg); err != nil {
			return
		}
		tp.logger().Error("agent error message received", "channelID", channelID, "error", errMsg.Error)
		_ = tp.sendTextMessage(context.Background(), chatIntID, errMsg.Error)
		tp.finishProcessing(channelID)

	case string(message.AgentEnded):
		var ended message.AgentEndedMessage
		if err := json.Unmarshal([]byte(chunk), &ended); err != nil {
			return
		}
		if ended.IsSuccess {
			buf := tp.getOrCreateBuffer(channelID)
			_ = tp.sendTextMessage(context.Background(), chatIntID, buf.String())
		} else if ended.Error != "" {
			_ = tp.sendTextMessage(context.Background(), chatIntID, ended.Error)
		}
		tp.finishProcessing(channelID)
	}
}
