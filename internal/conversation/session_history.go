package conversation

import (
	"context"
	"errors"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
)

const prepareMessageLimit = 40

func (m *SessionManager) getSessionWithMessages(
	ctx context.Context,
	id string,
	cursor *string,
	sessionType domains.SessionType,
) (*domains.Session, []message.Message, error) {
	session, messages, err := m.sessionRepo.GetByIDWithMessages(ctx, id, cursor, sessionType)
	if errors.Is(err, repositories.ErrMessageCursorNotFound) {
		return nil, nil, apperrors.ErrMessageNotFound
	}
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, nil, apperrors.ErrSessionNotFound
	}
	if err != nil {
		m.logError("get session with messages failed", "err", err, "id", id, "type", sessionType)
		return nil, nil, apperrors.ErrGetSessionFailed
	}
	if sessionType != "" && session.Type != sessionType {
		return nil, nil, apperrors.ErrSessionNotFound
	}

	return session, messages, nil
}

func (m *SessionManager) getSessionWithAllMessages(
	ctx context.Context,
	id string,
	sessionType domains.SessionType,
) (*domains.Session, []message.Message, error) {
	session, messages, err := m.sessionRepo.GetAllMessages(ctx, id, sessionType)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, nil, apperrors.ErrSessionNotFound
	}
	if err != nil {
		m.logError("get all session messages failed", "err", err, "id", id, "type", sessionType)
		return nil, nil, apperrors.ErrGetSessionFailed
	}
	if sessionType != "" && session.Type != sessionType {
		return nil, nil, apperrors.ErrSessionNotFound
	}

	return session, messages, nil
}

func (m *SessionManager) GetUserSessionWithMessages(
	ctx context.Context,
	id string,
	cursor *string,
) (*domains.Session, []message.Message, error) {
	return m.getSessionWithMessages(ctx, id, cursor, domains.UserSession)
}

func (m *SessionManager) GetPluginSessionWithMessages(
	ctx context.Context,
	id string,
	cursor *string,
) (*domains.Session, []message.Message, error) {
	return m.getSessionWithMessages(ctx, id, cursor, domains.PluginSession)
}

func (m *SessionManager) prepareConversation(ctx context.Context, sessionID string) (*domains.Conversation, error) {
	session, err := m.getSession(ctx, sessionID, "")
	if err != nil {
		return nil, err
	}

	messages, err := m.sessionRepo.GetRecentMessages(ctx, sessionID, prepareMessageLimit)
	if err != nil {
		m.logError("get recent messages failed", "err", err, "id", sessionID)
		return nil, apperrors.ErrGetHistoryFailed
	}

	return &domains.Conversation{
		Session:  session,
		Messages: messages,
	}, nil
}
