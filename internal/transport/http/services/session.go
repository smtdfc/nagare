package services

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/nagare-agent/nagare/v2/internal/conversation"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/eventbus"
	"github.com/nagare-agent/nagare/v2/internal/hil"
	"github.com/nagare-agent/nagare/v2/internal/resource"
	"github.com/nagare-agent/nagare/v2/internal/settings"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/mappers"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
)

type SessionService struct {
	sessionMapper      *mappers.SessionMapper
	sessionMgr         *conversation.SessionManager
	conversationMgr    *conversation.ConversationManager
	eventBus           *eventbus.EventBus
	settingMgr         *settings.SettingManager
	hilMgr             *hil.Manager
	resourceMgr        *resource.Manager
	invocationRegistry *conversation.InvocationRegistry
}

func (m *SessionService) CreateSession(ctx context.Context, request *rest.CreateSessionRequest) (*rest.CreateSessionResponse, error) {
	if request == nil {
		return nil, apperrors.ErrBadRequest
	}

	entity := m.sessionMapper.ToDomainFromCreateDto(&request.Session)
	if entity.CurrentProviderID == "" {
		if m.settingMgr == nil {
			return nil, apperrors.ErrGetSettingsFailed
		}

		defaults, err := m.settingMgr.GetConversationSetting(ctx)
		if err != nil {
			return nil, err
		}

		entity.CurrentProviderID = defaults.DefaultChatModelProvider
		if entity.CurrentModel == "" {
			entity.CurrentModel = defaults.DefaultChatModel
		}
	}

	data, err := m.sessionMgr.CreateUserSession(ctx, entity)
	if err != nil {
		return nil, err
	}

	return &rest.CreateSessionResponse{
		Session: m.sessionMapper.ToDto(data),
	}, nil
}

func (m *SessionService) GetSession(ctx context.Context, request *rest.GetSessionRequest) (*rest.GetSessionResponse, error) {
	if request == nil || request.ID == "" {
		return nil, apperrors.ErrBadRequest
	}

	data, err := m.sessionMgr.GetUserSession(ctx, request.ID)
	if err != nil {
		return nil, err
	}

	return &rest.GetSessionResponse{
		Session: m.sessionMapper.ToDto(data),
	}, nil
}

func (m *SessionService) ListSessions(ctx context.Context) (*rest.ListSessionsResponse, error) {
	data, err := m.sessionMgr.ListUserSessions(ctx)
	if err != nil {
		return nil, err
	}

	return &rest.ListSessionsResponse{
		Sessions: m.sessionMapper.ToDtoList(data),
	}, nil
}

func (m *SessionService) UpdateSession(ctx context.Context, request *rest.UpdateSessionRequest) (*rest.UpdateSessionResponse, error) {
	if request == nil || request.ID == "" {
		return nil, apperrors.ErrBadRequest
	}

	entity := m.sessionMapper.ToDomainFromUpdateDto(&request.Session)
	entity.ID = request.ID
	data, err := m.sessionMgr.UpdateUserSession(ctx, entity)
	if err != nil {
		return nil, err
	}

	return &rest.UpdateSessionResponse{
		Session: m.sessionMapper.ToDto(data),
	}, nil
}

func (m *SessionService) RenameSession(ctx context.Context, request *rest.RenameSessionRequest) (*rest.RenameSessionResponse, error) {
	if request == nil || request.ID == "" || strings.TrimSpace(request.Title) == "" {
		return nil, apperrors.ErrBadRequest
	}

	data, err := m.sessionMgr.RenameUserSession(ctx, request.ID, request.Title)
	if err != nil {
		return nil, err
	}

	return &rest.RenameSessionResponse{
		Session: m.sessionMapper.ToDto(data),
	}, nil
}

func (m *SessionService) DeleteSession(ctx context.Context, request *rest.DeleteSessionRequest) (*rest.DeleteSessionResponse, error) {
	if request == nil || request.ID == "" {
		return nil, apperrors.ErrBadRequest
	}

	_, err := m.sessionMgr.DeleteUserSession(ctx, request.ID)
	if err != nil {
		return nil, err
	}

	return &rest.DeleteSessionResponse{}, nil
}

func (m *SessionService) GetHistory(ctx context.Context, request *rest.GetHistoryRequest) (*rest.GetHistoryResponse, error) {
	if request == nil || request.ID == "" {
		return nil, apperrors.ErrBadRequest
	}
	if m.conversationMgr == nil {
		return nil, apperrors.ErrGetSessionFailed
	}

	data, err := m.conversationMgr.GetUserHistory(ctx, request.ID, request.Cursor)
	if err != nil {
		return nil, err
	}

	return &rest.GetHistoryResponse{
		Messages: data.Messages,
	}, nil
}

func (m *SessionService) GetSnapshot(ctx context.Context, request *rest.GetConversationSnapshotRequest) (*rest.GetConversationSnapshotResponse, error) {
	if request == nil || request.ID == "" {
		return nil, apperrors.ErrBadRequest
	}
	if m.conversationMgr == nil {
		return nil, apperrors.ErrGetSessionFailed
	}

	data, err := m.conversationMgr.GetSnapshot(ctx, request.ID, request.AfterSeq)
	if err != nil {
		return nil, err
	}

	response := &rest.GetConversationSnapshotResponse{Messages: data.Messages}
	if data.ActiveInvocation != nil {
		response.ActiveInvocation = &rest.ActiveInvocation{
			InvokeID:  data.ActiveInvocation.ID,
			Kind:      data.ActiveInvocation.Kind,
			Status:    data.ActiveInvocation.Status,
			LastSeq:   data.ActiveInvocation.LastSeq,
			StartedAt: data.ActiveInvocation.StartedAt,
		}
	}

	return response, nil
}

func (m *SessionService) SendMessage(ctx context.Context, request *rest.SendMessageRequest) (*rest.SendMessageResponse, error) {
	if request == nil || request.ID == "" {
		return nil, apperrors.ErrBadRequest
	}

	data, err := m.sessionMgr.GetUserSession(ctx, request.ID)
	if err != nil {
		return nil, err
	}

	attachments := make([]message.FileAttachment, 0, len(request.Message.ResourceIDs))
	for _, resourceID := range request.Message.ResourceIDs {
		if m.resourceMgr == nil {
			return nil, apperrors.ErrBadRequest
		}
		entity, err := m.resourceMgr.Get(ctx, resourceID)
		if err != nil {
			return nil, err
		}
		if entity.Kind != domains.ResourceKindImage {
			return nil, apperrors.ErrResourceUnsupportedType
		}
		attachments = append(attachments, message.FileAttachment{
			ResourceID: entity.ID,
			Name:       entity.OriginalName,
			MimeType:   entity.MimeType,
			Kind:       entity.Kind,
		})
	}

	var outgoing message.Message
	if len(attachments) > 0 {
		outgoing = message.NewFileMessage(request.Message.Text, message.User, attachments)
	} else {
		outgoing = message.NewTextMessage(request.Message.Text, message.User)
	}

	invokeID := uuid.NewString()
	payload := eventbus.Payload{
		Data: eventbus.SendConversationMessage{
			InvokeID:  invokeID,
			SessionID: data.ID,
			Role:      eventbus.ConversationRoleUser,
			Message:   []message.Message{outgoing},
		},
	}

	err = m.eventBus.Publish(eventbus.SendConversationMessageEvent, payload)
	if err != nil {
		return nil, err
	}

	return &rest.SendMessageResponse{
		InvokeID: invokeID,
	}, nil
}

func (m *SessionService) CancelInvocation(ctx context.Context, request *rest.CancelInvocationRequest) (*rest.CancelInvocationResponse, error) {
	if request == nil || request.ID == "" || request.InvokeID == "" {
		return nil, apperrors.ErrBadRequest
	}
	if m.invocationRegistry == nil {
		return nil, apperrors.ErrInternal
	}

	if _, err := m.sessionMgr.GetUserSession(ctx, request.ID); err != nil {
		return nil, err
	}

	m.invocationRegistry.Cancel(request.InvokeID, request.ID)

	return &rest.CancelInvocationResponse{}, nil
}

func (m *SessionService) Approve(ctx context.Context, request *rest.ApproveHILRequest) (*rest.ApproveHILResponse, error) {
	if request == nil || request.ID == "" {
		return nil, apperrors.ErrBadRequest
	}
	if m.hilMgr == nil {
		return nil, apperrors.ErrInternal
	}

	err := m.hilMgr.Respond(ctx, eventbus.Approval{
		RequestID: request.ID,
		Approved:  request.Approved,
		Reason:    request.Reason,
		SessionID: request.SessionID,
	})
	if err != nil {
		return nil, err
	}

	return &rest.ApproveHILResponse{}, nil
}

func (m *SessionService) SwitchModel(ctx context.Context, request *rest.SwitchModelRequest) (*rest.SwitchModelResponse, error) {
	if request == nil || request.ID == "" {
		return nil, apperrors.ErrBadRequest
	}

	session, err := m.sessionMgr.ChangeCurrentModelOfUserSession(ctx, request.ID, request.ModelProvider, request.Model)
	if err != nil {
		return nil, err
	}

	return &rest.SwitchModelResponse{
		Session: m.sessionMapper.ToDto(session),
	}, nil
}

func (m *SessionService) Compact(ctx context.Context, request *rest.CompactSessionRequest) (*rest.CompactSessionResponse, error) {
	if request == nil || request.ID == "" {
		return nil, apperrors.ErrBadRequest
	}

	session, err := m.sessionMgr.GetUserSession(ctx, request.ID)
	if err != nil {
		return nil, err
	}

	invokeID := uuid.NewString()
	err = m.eventBus.Publish(eventbus.CompactConversationEvent, eventbus.Payload{
		Data: eventbus.CompactConversation{
			InvokeID:  invokeID,
			SessionID: session.ID,
		},
	})
	if err != nil {
		return nil, err
	}

	return &rest.CompactSessionResponse{
		SessionID: session.ID,
		InvokeID:  invokeID,
	}, nil
}

// @Injectable
func NewSessionService(
	sessionMapper *mappers.SessionMapper,
	sessionMgr *conversation.SessionManager,
	conversationMgr *conversation.ConversationManager,
	eventBus *eventbus.EventBus,
	settingMgr *settings.SettingManager,
	hilMgr *hil.Manager,
	resourceMgr *resource.Manager,
	invocationRegistry *conversation.InvocationRegistry,
) *SessionService {
	return &SessionService{
		sessionMapper:      sessionMapper,
		sessionMgr:         sessionMgr,
		conversationMgr:    conversationMgr,
		eventBus:           eventBus,
		settingMgr:         settingMgr,
		hilMgr:             hilMgr,
		resourceMgr:        resourceMgr,
		invocationRegistry: invocationRegistry,
	}
}
