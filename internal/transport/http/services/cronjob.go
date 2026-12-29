package services

import (
	"context"

	"github.com/nagare-agent/nagare/v2/internal/cronjob"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/mappers"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
)

type CronJobService struct {
	cronJobMgr *cronjob.Manager
	mapper     *mappers.CronJobMapper
}

func (s *CronJobService) List(ctx context.Context, sessionID string) (*rest.ListCronJobsResponse, error) {
	jobs, err := s.cronJobMgr.List(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	return &rest.ListCronJobsResponse{CronJobs: s.mapper.ToDtoList(jobs)}, nil
}

func (s *CronJobService) UpdateStatus(ctx context.Context, request *rest.UpdateCronJobStatusRequest) (*rest.UpdateCronJobStatusResponse, error) {
	if request == nil || request.ID == "" {
		return nil, apperrors.ErrBadRequest
	}

	job, err := s.cronJobMgr.SetActive(ctx, request.ID, request.IsActive)
	if err != nil {
		return nil, err
	}

	return &rest.UpdateCronJobStatusResponse{CronJob: s.mapper.ToDto(job)}, nil
}

func (s *CronJobService) Delete(ctx context.Context, id string) error {
	return s.cronJobMgr.Delete(ctx, id)
}

// @Injectable
func NewCronJobService(cronJobMgr *cronjob.Manager, mapper *mappers.CronJobMapper) *CronJobService {
	return &CronJobService{
		cronJobMgr: cronJobMgr,
		mapper:     mapper,
	}
}
