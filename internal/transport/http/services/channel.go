package services

import (
	"context"

	"github.com/nagare-agent/nagare/v2/internal/conversation"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/mappers"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
)

type ChannelService struct {
	sessionMgr *conversation.SessionManager
	mapper     *mappers.ChannelMapper
}

func (s *ChannelService) List(ctx context.Context) (*rest.ListChannelsResponse, error) {
	channels, err := s.sessionMgr.ListChannels(ctx)
	if err != nil {
		return nil, err
	}

	return &rest.ListChannelsResponse{Channels: s.mapper.ToDtoList(channels)}, nil
}

func (s *ChannelService) Update(ctx context.Context, request *rest.UpdateChannelRequest) (*rest.UpdateChannelResponse, error) {
	if request == nil || request.ID == "" {
		return nil, apperrors.ErrBadRequest
	}

	channel, err := s.sessionMgr.UpdateChannel(ctx, request.ID, request.IsActive, request.AllowMessages)
	if err != nil {
		return nil, err
	}

	return &rest.UpdateChannelResponse{Channel: s.mapper.ToDto(channel)}, nil
}

// @Injectable
func NewChannelService(sessionMgr *conversation.SessionManager, mapper *mappers.ChannelMapper) *ChannelService {
	return &ChannelService{sessionMgr: sessionMgr, mapper: mapper}
}
