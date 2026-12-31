package conversation

import (
	"context"
	"errors"
	"strings"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/modelprovider"
	"github.com/nagare-agent/nagare/v2/internal/settings"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
)

type SessionManager struct {
	logger      *logger.Logger
	sessionRepo *repositories.SessionRepository
	channelRepo *repositories.ChannelRepository
	messageRepo *repositories.MessageRepository
	pluginRepo  *repositories.PluginRepository
	providerMgr *modelprovider.Manager
	settingMgr  *settings.SettingManager
}

func (m *SessionManager) logError(message string, args ...any) {
	if m.logger == nil {
		return
	}
	m.logger.Error(message, args...)
}

func (m *SessionManager) ensureCurrentProvider(ctx context.Context, id string) error {
	if id == "" {
		return nil
	}
	if m.providerMgr == nil {
		return apperrors.ErrGetModelProviderFailed
	}

	_, err := m.providerMgr.GetProvider(ctx, id)
	if errors.Is(err, apperrors.ErrModelProviderNotFound) {
		return apperrors.ErrCurrentProviderNotFound
	}
	if err != nil {
		return err
	}

	return nil
}

func (m *SessionManager) createSession(
	ctx context.Context,
	entity *domains.Session,
	sessionType domains.SessionType,
	pluginID string,
	externalChannelID string,
) (*domains.Session, error) {
	entity.Type = sessionType
	entity.PluginID = pluginID

	if err := m.ensureCurrentProvider(ctx, entity.CurrentProviderID); err != nil {
		if errors.Is(err, apperrors.ErrCurrentProviderNotFound) {
			return nil, err
		}
		return nil, apperrors.ErrCreateSessionFailed
	}

	err := m.sessionRepo.Create(ctx, entity)
	if err != nil {
		m.logError("create session failed", "err", err, "type", sessionType, "plugin_id", pluginID)
		return nil, apperrors.ErrCreateSessionFailed
	}

	if m.channelRepo != nil && sessionType == domains.PluginSession {
		channel := &domains.Channel{
			SessionID:     entity.ID,
			PluginID:      pluginID,
			ExternalID:    externalChannelID,
			IsActive:      true,
			AllowMessages: true,
		}
		if err := m.channelRepo.Create(ctx, channel); err != nil {
			m.logError("create session channel failed", "err", err, "session_id", entity.ID)
			return nil, apperrors.ErrCreateChannelFailed
		}
	}

	return entity, nil
}

func (m *SessionManager) CreateUserSession(ctx context.Context, entity *domains.Session) (*domains.Session, error) {
	if entity == nil {
		return nil, apperrors.ErrCreateSessionFailed
	}

	return m.createSession(ctx, entity, domains.UserSession, "", "")
}

func (m *SessionManager) getSession(ctx context.Context, id string, sessionType domains.SessionType) (*domains.Session, error) {
	entity, err := m.sessionRepo.GetByID(ctx, id)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, apperrors.ErrSessionNotFound
	}
	if err != nil {
		m.logError("get session failed", "err", err, "id", id, "type", sessionType)
		return nil, apperrors.ErrGetSessionFailed
	}
	if sessionType != "" && entity.Type != sessionType {
		return nil, apperrors.ErrSessionNotFound
	}

	return entity, nil
}

func (m *SessionManager) GetUserSession(ctx context.Context, id string) (*domains.Session, error) {
	return m.getSession(ctx, id, domains.UserSession)
}

func (m *SessionManager) GetSession(ctx context.Context, id string) (*domains.Session, error) {
	return m.getSession(ctx, id, "")
}

func (m *SessionManager) listSessions(ctx context.Context, sessionType domains.SessionType) ([]*domains.Session, error) {
	entities, err := m.sessionRepo.ListByType(ctx, sessionType)
	if err != nil {
		m.logError("list sessions failed", "err", err, "type", sessionType)
		return nil, apperrors.ErrListSessionsFailed
	}

	return entities, nil
}

func (m *SessionManager) ListUserSessions(ctx context.Context) ([]*domains.Session, error) {
	return m.listSessions(ctx, domains.UserSession)
}

func (m *SessionManager) updateSession(
	ctx context.Context,
	entity *domains.Session,
	sessionType domains.SessionType,
) (*domains.Session, error) {
	if entity == nil {
		return nil, apperrors.ErrBadRequest
	}

	existing, err := m.getSession(ctx, entity.ID, sessionType)
	if err != nil {
		return nil, err
	}

	existing.Title = entity.Title
	existing.CurrentModel = entity.CurrentModel
	existing.CurrentProviderID = entity.CurrentProviderID

	if err := m.ensureCurrentProvider(ctx, existing.CurrentProviderID); err != nil {
		if errors.Is(err, apperrors.ErrCurrentProviderNotFound) {
			return nil, err
		}
		return nil, apperrors.ErrUpdateSessionFailed
	}

	err = m.sessionRepo.Update(ctx, existing)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, apperrors.ErrSessionNotFound
	}
	if err != nil {
		m.logError("update session failed", "err", err, "id", entity.ID, "type", sessionType)
		return nil, apperrors.ErrUpdateSessionFailed
	}

	return existing, nil
}

func (m *SessionManager) UpdateUserSession(ctx context.Context, entity *domains.Session) (*domains.Session, error) {
	return m.updateSession(ctx, entity, domains.UserSession)
}

func (m *SessionManager) renameSession(
	ctx context.Context,
	id string,
	title string,
	sessionType domains.SessionType,
) (*domains.Session, error) {
	trimmed := strings.TrimSpace(title)
	if id == "" || trimmed == "" {
		return nil, apperrors.ErrBadRequest
	}

	existing, err := m.getSession(ctx, id, sessionType)
	if err != nil {
		return nil, err
	}

	existing.Title = trimmed
	err = m.sessionRepo.Update(ctx, existing)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, apperrors.ErrSessionNotFound
	}
	if err != nil {
		m.logError("rename session failed", "err", err, "id", id, "type", sessionType)
		return nil, apperrors.ErrUpdateSessionFailed
	}

	return existing, nil
}

func (m *SessionManager) changeCurrentModel(
	ctx context.Context,
	id string,
	modelProvider string,
	modelName string,
	sessionType domains.SessionType,
) (*domains.Session, error) {

	existing, err := m.getSession(ctx, id, sessionType)
	if err != nil {
		return nil, err
	}

	existing.CurrentProviderID = modelProvider
	existing.CurrentModel = modelName
	err = m.sessionRepo.Update(ctx, existing)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, apperrors.ErrSessionNotFound
	}
	if err != nil {
		m.logError("change model failed", "err", err, "id", id, "type", sessionType)
		return nil, apperrors.ErrChangeCurrentModelFailed
	}

	return existing, nil
}

func (m *SessionManager) ChangeCurrentModelOfUserSession(ctx context.Context, id string, modelProvider string, modelName string) (*domains.Session, error) {
	return m.changeCurrentModel(ctx, id, modelProvider, modelName, domains.UserSession)
}

func (m *SessionManager) RenameUserSession(ctx context.Context, id, title string) (*domains.Session, error) {
	return m.renameSession(ctx, id, title, domains.UserSession)
}

func (m *SessionManager) deleteSession(ctx context.Context, id string, sessionType domains.SessionType) (*domains.Session, error) {
	entity, err := m.getSession(ctx, id, sessionType)
	if err != nil {
		return nil, err
	}

	if m.channelRepo != nil {
		if err := m.channelRepo.DeleteBySessionID(ctx, id); err != nil {
			m.logError("delete session channel failed", "err", err, "session_id", id)
		}
	}

	err = m.sessionRepo.Delete(ctx, id)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, apperrors.ErrSessionNotFound
	}
	if err != nil {
		m.logError("delete session failed", "err", err, "id", id, "type", sessionType)
		return nil, apperrors.ErrDeleteSessionFailed
	}

	return entity, nil
}

func (m *SessionManager) DeleteUserSession(ctx context.Context, id string) (*domains.Session, error) {
	return m.deleteSession(ctx, id, domains.UserSession)
}

// @Injectable
func NewSessionManager(
	logger *logger.Logger,
	sessionRepo *repositories.SessionRepository,
	messageRepo *repositories.MessageRepository,
	pluginRepo *repositories.PluginRepository,
	channelRepo *repositories.ChannelRepository,
	providerMgr *modelprovider.Manager,
	settingMgr *settings.SettingManager,
) *SessionManager {
	return &SessionManager{
		logger:      logger,
		sessionRepo: sessionRepo,
		channelRepo: channelRepo,
		messageRepo: messageRepo,
		pluginRepo:  pluginRepo,
		providerMgr: providerMgr,
		settingMgr:  settingMgr,
	}
}
