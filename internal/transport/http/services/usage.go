package services

import (
	"context"
	"errors"
	"time"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/mappers"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
)

type UsageService struct {
	usageRepo   *repositories.TokenUsageRepository
	sessionRepo *repositories.SessionRepository
	mapper      *mappers.UsageMapper
	logger      *logger.Logger
}

var usageGroupByValues = map[string]bool{
	"":                           true,
	domains.UsageGroupByDay:      true,
	domains.UsageGroupByModel:    true,
	domains.UsageGroupByProvider: true,
	domains.UsageGroupBySession:  true,
	domains.UsageGroupByKind:     true,
}

func parseUsageTime(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}

	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, apperrors.ErrBadRequest
	}

	return &parsed, nil
}

func (s *UsageService) Summary(ctx context.Context, request *rest.GetUsageSummaryRequest) (*rest.UsageSummaryResponse, error) {
	if request == nil {
		return nil, apperrors.ErrBadRequest
	}
	if !usageGroupByValues[request.GroupBy] {
		return nil, apperrors.ErrBadRequest
	}

	from, err := parseUsageTime(request.From)
	if err != nil {
		return nil, err
	}
	to, err := parseUsageTime(request.To)
	if err != nil {
		return nil, err
	}
	if from != nil && to != nil && from.After(*to) {
		return nil, apperrors.ErrBadRequest
	}

	rows, err := s.usageRepo.Summary(ctx, domains.UsageFilter{
		From:       from,
		To:         to,
		ProviderID: request.ProviderID,
		Model:      request.Model,
		SessionID:  request.SessionID,
		Kind:       request.Kind,
	}, request.GroupBy)
	if err != nil {
		s.warn("query usage summary failed", "err", err, "group_by", request.GroupBy)
		return nil, apperrors.ErrGetUsageFailed
	}

	return &rest.UsageSummaryResponse{Rows: s.mapper.ToDtoList(rows)}, nil
}

func (s *UsageService) SessionUsage(ctx context.Context, sessionID string) (*rest.SessionUsageResponse, error) {
	if sessionID == "" {
		return nil, apperrors.ErrBadRequest
	}

	if _, err := s.sessionRepo.GetByID(ctx, sessionID); err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, apperrors.ErrSessionNotFound
		}
		s.warn("load session for usage failed", "err", err, "session_id", sessionID)
		return nil, apperrors.ErrGetUsageFailed
	}

	summary, err := s.usageRepo.SessionSummary(ctx, sessionID)
	if err != nil {
		s.warn("query session usage failed", "err", err, "session_id", sessionID)
		return nil, apperrors.ErrGetUsageFailed
	}

	return s.mapper.ToSessionDto(summary), nil
}

func (s *UsageService) warn(message string, args ...any) {
	if s.logger != nil {
		s.logger.Warn(message, args...)
	}
}

// @Injectable
func NewUsageService(
	usageRepo *repositories.TokenUsageRepository,
	sessionRepo *repositories.SessionRepository,
	mapper *mappers.UsageMapper,
	log *logger.Logger,
) *UsageService {
	return &UsageService{
		usageRepo:   usageRepo,
		sessionRepo: sessionRepo,
		mapper:      mapper,
		logger:      log,
	}
}
