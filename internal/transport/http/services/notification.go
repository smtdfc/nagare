package services

import (
	"context"
	"errors"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/mappers"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
)

type NotificationService struct {
	notificationRepo *repositories.NotificationRepository
	mapper           *mappers.NotificationMapper
	logger           *logger.Logger
}

func (s *NotificationService) List(ctx context.Context, limit, offset int, unreadOnly bool) (*rest.ListNotificationsResponse, error) {
	notifications, err := s.notificationRepo.List(ctx, domains.NotificationFilter{
		Limit:      limit,
		Offset:     offset,
		UnreadOnly: unreadOnly,
	})
	if err != nil {
		s.warn("list notifications failed", "err", err, "limit", limit, "offset", offset, "unread_only", unreadOnly)
		return nil, apperrors.ErrGetNotificationsFailed
	}

	return &rest.ListNotificationsResponse{Notifications: s.mapper.ToDtoList(notifications)}, nil
}

func (s *NotificationService) UnreadCount(ctx context.Context) (*rest.UnreadNotificationCountResponse, error) {
	count, err := s.notificationRepo.UnreadCount(ctx)
	if err != nil {
		s.warn("count unread notifications failed", "err", err)
		return nil, apperrors.ErrGetNotificationsFailed
	}

	return &rest.UnreadNotificationCountResponse{UnreadCount: count}, nil
}

func (s *NotificationService) MarkRead(ctx context.Context, id string) error {
	if id == "" {
		return apperrors.ErrBadRequest
	}

	if err := s.notificationRepo.MarkRead(ctx, id); err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return apperrors.ErrNotificationNotFound
		}
		s.warn("mark notification read failed", "err", err, "notification_id", id)
		return apperrors.ErrGetNotificationsFailed
	}

	return nil
}

func (s *NotificationService) MarkAllRead(ctx context.Context) (*rest.MarkAllNotificationsReadResponse, error) {
	updated, err := s.notificationRepo.MarkAllRead(ctx)
	if err != nil {
		s.warn("mark all notifications read failed", "err", err)
		return nil, apperrors.ErrGetNotificationsFailed
	}

	return &rest.MarkAllNotificationsReadResponse{Updated: updated}, nil
}

func (s *NotificationService) Delete(ctx context.Context, id string) error {
	if id == "" {
		return apperrors.ErrBadRequest
	}

	if err := s.notificationRepo.Delete(ctx, id); err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return apperrors.ErrNotificationNotFound
		}
		s.warn("delete notification failed", "err", err, "notification_id", id)
		return apperrors.ErrGetNotificationsFailed
	}

	return nil
}

func (s *NotificationService) warn(message string, args ...any) {
	if s.logger != nil {
		s.logger.Warn(message, args...)
	}
}

// @Injectable
func NewNotificationService(
	notificationRepo *repositories.NotificationRepository,
	mapper *mappers.NotificationMapper,
	log *logger.Logger,
) *NotificationService {
	return &NotificationService{
		notificationRepo: notificationRepo,
		mapper:           mapper,
		logger:           log,
	}
}
