package conversation

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
)

func pluginSessionTitle(channelID, channelName string) string {
	if name := strings.TrimSpace(channelName); name != "" {
		return fmt.Sprintf("%s (%s)", channelID, name)
	}
	return channelID
}

func (m *SessionManager) PreparePluginSession(
	ctx context.Context,
	channelID string,
	channelName string,
	pluginID string,
) (*domains.Session, error) {
	if channelID == "" || pluginID == "" {
		return nil, apperrors.ErrBadRequest
	}

	pluginEntity, err := m.pluginRepo.GetByID(ctx, pluginID)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, apperrors.ErrPluginNotFound
	}
	if err != nil {
		m.logError("get plugin failed", "err", err, "plugin_id", pluginID)
		return nil, apperrors.ErrPreparePluginSessionFailed
	}

	existingChannel, err := m.findChannelByPluginAndExternalID(ctx, pluginEntity.ID, channelID)
	if err != nil && !errors.Is(err, repositories.ErrNotFound) {
		m.logError("find plugin channel failed", "err", err, "channel_id", channelID)
		return nil, apperrors.ErrPreparePluginSessionFailed
	}
	if existingChannel != nil {
		session, err := m.getSession(ctx, existingChannel.SessionID, domains.PluginSession)
		if err != nil {
			return nil, err
		}
		if session.PluginID != pluginEntity.ID {
			return nil, apperrors.ErrSessionNotFound
		}
		if name := strings.TrimSpace(channelName); name != "" {
			title := pluginSessionTitle(channelID, name)
			if session.Title != title {
				session.Title = title
				if m.sessionRepo != nil {
					if err := m.sessionRepo.Update(ctx, session); err != nil {
						m.logError("update plugin session channel name failed", "err", err, "session_id", session.ID, "channel_id", channelID)
					}
				}
			}
		}
		return session, nil
	}

	entity := &domains.Session{
		Title: pluginSessionTitle(channelID, channelName),
	}
	if m.settingMgr != nil {
		defaults, err := m.settingMgr.GetConversationSetting(ctx)
		if err != nil {
			return nil, err
		}
		entity.CurrentProviderID = defaults.DefaultChatModelProvider
		entity.CurrentModel = defaults.DefaultChatModel
	}

	created, err := m.createSession(ctx, entity, domains.PluginSession, pluginEntity.ID, channelID)
	if err != nil {
		m.logError("create plugin session failed", "err", err, "channel_id", channelID)
		return nil, err
	}

	return created, nil
}

func (m *SessionManager) GetPluginSessionByChannel(
	ctx context.Context,
	channelID string,
	pluginID string,
) (*domains.Session, error) {
	pluginEntity, err := m.pluginRepo.GetByID(ctx, pluginID)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, apperrors.ErrPluginNotFound
	}
	if err != nil {
		m.logError("get plugin failed", "err", err, "plugin_id", pluginID)
		return nil, apperrors.ErrGetSessionFailed
	}

	channel, err := m.findChannelByPluginAndExternalID(ctx, pluginEntity.ID, channelID)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, apperrors.ErrSessionNotFound
	}
	if err != nil {
		m.logError("find plugin channel failed", "err", err, "channel_id", channelID)
		return nil, apperrors.ErrGetSessionFailed
	}

	session, err := m.getSession(ctx, channel.SessionID, domains.PluginSession)
	if err != nil {
		return nil, err
	}
	if session.PluginID != pluginEntity.ID {
		return nil, apperrors.ErrSessionNotFound
	}

	return session, nil
}

func (m *SessionManager) ResetChatChannel(ctx context.Context, channelID string, pluginID string) error {
	session, err := m.GetPluginSessionByChannel(ctx, channelID, pluginID)
	if err != nil {
		return err
	}

	if err := m.messageRepo.DeleteBySessionID(ctx, session.ID); err != nil {
		m.logError("delete session messages failed", "err", err, "session_id", session.ID)
		return apperrors.ErrResetSessionFailed
	}

	return nil
}

func (m *SessionManager) findChannelByPluginAndExternalID(ctx context.Context, pluginID, externalID string) (*domains.Channel, error) {
	if m.channelRepo == nil {
		return nil, repositories.ErrNotFound
	}

	return m.channelRepo.FindByPluginAndExternalID(ctx, pluginID, externalID)
}

func (m *SessionManager) GetChannelBySessionID(ctx context.Context, sessionID string) (*domains.Channel, error) {
	if m.channelRepo == nil {
		return nil, apperrors.ErrChannelNotFound
	}

	channel, err := m.channelRepo.GetBySessionID(ctx, sessionID)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, apperrors.ErrChannelNotFound
	}
	if err != nil {
		m.logError("get channel failed", "err", err, "session_id", sessionID)
		return nil, apperrors.ErrGetChannelFailed
	}

	return channel, nil
}

func (m *SessionManager) ListChannels(ctx context.Context) ([]*domains.Channel, error) {
	if m.channelRepo == nil {
		return nil, apperrors.ErrListChannelsFailed
	}

	channels, err := m.channelRepo.List(ctx)
	if err != nil {
		m.logError("list channels failed", "err", err)
		return nil, apperrors.ErrListChannelsFailed
	}

	return channels, nil
}

func (m *SessionManager) UpdateChannel(ctx context.Context, id string, update domains.ChannelUpdate) (*domains.Channel, error) {
	if m.channelRepo == nil {
		return nil, apperrors.ErrUpdateChannelFailed
	}

	channel, err := m.channelRepo.GetByID(ctx, id)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, apperrors.ErrChannelNotFound
	}
	if err != nil {
		m.logError("get channel failed", "err", err, "channel_id", id)
		return nil, apperrors.ErrUpdateChannelFailed
	}

	if update.IsActive != nil {
		channel.IsActive = *update.IsActive
	}
	if update.AllowMessages != nil {
		channel.AllowMessages = *update.AllowMessages
	}

	var session *domains.Session
	modelChanged := update.CurrentProviderID != nil || update.CurrentModel != nil
	if modelChanged {
		if m.sessionRepo == nil {
			return nil, apperrors.ErrUpdateChannelFailed
		}

		session, err = m.getSession(ctx, channel.SessionID, "")
		if err != nil {
			return nil, err
		}
		if update.CurrentProviderID != nil {
			session.CurrentProviderID = *update.CurrentProviderID
		}
		if update.CurrentModel != nil {
			session.CurrentModel = *update.CurrentModel
		}
		if err := m.ensureCurrentProvider(ctx, session.CurrentProviderID); err != nil {
			if errors.Is(err, apperrors.ErrCurrentProviderNotFound) {
				return nil, err
			}
			m.logError("validate channel model provider failed", "err", err, "channel_id", id, "provider_id", session.CurrentProviderID)
			return nil, apperrors.ErrUpdateChannelFailed
		}
	}

	if err := m.channelRepo.Update(ctx, channel); err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, apperrors.ErrChannelNotFound
		}
		m.logError("update channel failed", "err", err, "channel_id", id)
		return nil, apperrors.ErrUpdateChannelFailed
	}

	if modelChanged {
		if err := m.sessionRepo.Update(ctx, session); err != nil {
			m.logError("update channel session model failed", "err", err, "channel_id", id, "session_id", channel.SessionID)
			return nil, apperrors.ErrUpdateChannelFailed
		}
		channel.CurrentProviderID = session.CurrentProviderID
		channel.CurrentModel = session.CurrentModel
	}

	return channel, nil
}

func (m *SessionManager) DeleteChannel(ctx context.Context, id string) error {
	if m.channelRepo == nil {
		return apperrors.ErrDeleteChannelFailed
	}

	channel, err := m.channelRepo.GetByID(ctx, id)
	if errors.Is(err, repositories.ErrNotFound) {
		return apperrors.ErrChannelNotFound
	}
	if err != nil {
		m.logError("get channel failed", "err", err, "channel_id", id)
		return apperrors.ErrDeleteChannelFailed
	}

	if err := m.channelRepo.DeleteBySessionID(ctx, channel.SessionID); err != nil {
		m.logError("delete channel failed", "err", err, "channel_id", id, "session_id", channel.SessionID)
		return apperrors.ErrDeleteChannelFailed
	}

	if m.sessionRepo != nil {
		if err := m.sessionRepo.Delete(ctx, channel.SessionID); err != nil && !errors.Is(err, repositories.ErrNotFound) {
			m.logError("delete channel session failed", "err", err, "channel_id", id, "session_id", channel.SessionID)
			return apperrors.ErrDeleteChannelFailed
		}
	}

	if m.messageRepo != nil {
		if err := m.messageRepo.DeleteBySessionID(ctx, channel.SessionID); err != nil {
			m.logError("delete channel session messages failed", "err", err, "channel_id", id, "session_id", channel.SessionID)
		}
	}

	return nil
}

func (m *SessionManager) EnsureChannelAllowsMessages(ctx context.Context, sessionID string) error {
	channel, err := m.GetChannelBySessionID(ctx, sessionID)
	if err != nil {
		return err
	}
	if !channel.IsActive {
		return apperrors.ErrChannelDisabled
	}
	if !channel.AllowMessages {
		return apperrors.ErrChannelMessagesNotAllowed
	}

	return nil
}
