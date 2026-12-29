package conversation

import (
	"context"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
)

type ConversationManager struct {
	logger      *logger.Logger
	messageRepo *repositories.MessageRepository
	sessionMgr  *SessionManager
}

func (m *ConversationManager) logError(message string, args ...any) {
	if m.logger == nil {
		return
	}
	m.logger.Error(message, args...)
}

func (m *ConversationManager) getSession(ctx context.Context, sessionID string) (*domains.Session, error) {
	if m.sessionMgr == nil {
		return nil, apperrors.ErrGetSessionFailed
	}
	return m.sessionMgr.getSession(ctx, sessionID, "")
}

func (m *ConversationManager) AddBatchMessages(ctx context.Context, sessionID string, messages []message.Message) error {
	if _, err := m.getSession(ctx, sessionID); err != nil {
		return err
	}

	if err := m.messageRepo.CreateBatch(ctx, sessionID, messages); err != nil {
		m.logError("add batch messages failed", "err", err, "session_id", sessionID, "count", len(messages))
		return apperrors.ErrSaveMessagesFailed
	}

	return nil
}

func (m *ConversationManager) getHistory(
	ctx context.Context,
	sessionID string,
	cursor *string,
	sessionType domains.SessionType,
) (*domains.Conversation, error) {
	if m.sessionMgr == nil {
		return nil, apperrors.ErrGetSessionFailed
	}

	if cursor != nil && *cursor == "" {
		cursor = nil
	}

	session, messages, err := m.sessionMgr.getSessionWithMessages(ctx, sessionID, cursor, sessionType)
	if err != nil {
		return nil, err
	}

	return &domains.Conversation{
		Messages: messages,
		Session:  session,
	}, nil
}

func (m *ConversationManager) GetHistory(ctx context.Context, sessionID string, cursor *string) (*domains.Conversation, error) {
	return m.getHistory(ctx, sessionID, cursor, "")
}

func (m *ConversationManager) GetUserHistory(ctx context.Context, sessionID string, cursor *string) (*domains.Conversation, error) {
	return m.getHistory(ctx, sessionID, cursor, domains.UserSession)
}

func (m *ConversationManager) GetPluginHistory(ctx context.Context, sessionID string, cursor *string) (*domains.Conversation, error) {
	return m.getHistory(ctx, sessionID, cursor, domains.PluginSession)
}

func (m *ConversationManager) GetSnapshot(ctx context.Context, sessionID string, afterSeq *int64) (*domains.Conversation, error) {
	if m.sessionMgr == nil {
		return nil, apperrors.ErrGetSessionFailed
	}

	session, err := m.sessionMgr.getSession(ctx, sessionID, domains.UserSession)
	if err != nil {
		return nil, err
	}

	messages, active, err := m.sessionMgr.sessionRepo.GetChatSnapshot(ctx, sessionID, afterSeq)
	if err != nil {
		m.logError("get snapshot failed", "err", err, "session_id", sessionID)
		return nil, apperrors.ErrGetSessionFailed
	}

	return &domains.Conversation{
		Session:          session,
		Messages:         messages,
		ActiveInvocation: active,
	}, nil
}

// @Injectable
func NewConversationManager(
	logger *logger.Logger,
	messageRepo *repositories.MessageRepository,
	sessionMgr *SessionManager,
) *ConversationManager {
	return &ConversationManager{
		logger:      logger,
		messageRepo: messageRepo,
		sessionMgr:  sessionMgr,
	}
}
