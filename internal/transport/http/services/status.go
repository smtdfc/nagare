package services

import (
	"context"
	"os"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/process"

	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
)

const (
	statusSampleInterval = 2 * time.Second
	statusMaxSamples     = 150
)

// StatusService reports metrics of the current Nagare server process,
// sampled lazily as clients poll the endpoint.
type StatusService struct {
	proc         *process.Process
	startedAt    time.Time
	mu           sync.Mutex
	lastSampleAt time.Time
	samples      []rest.StatusSample
}

func (s *StatusService) sampleLocked(now time.Time) {
	if !s.lastSampleAt.IsZero() && now.Sub(s.lastSampleAt) < statusSampleInterval {
		return
	}

	cpuPercent, _ := s.proc.Percent(0)

	var rss uint64
	if info, err := s.proc.MemoryInfo(); err == nil && info != nil {
		rss = info.RSS
	}

	s.samples = append(s.samples, rest.StatusSample{
		Timestamp:      now,
		CPUPercent:     cpuPercent,
		MemoryRSSBytes: rss,
	})
	if len(s.samples) > statusMaxSamples {
		s.samples = s.samples[len(s.samples)-statusMaxSamples:]
	}
	s.lastSampleAt = now
}

func (s *StatusService) Status(_ context.Context) (*rest.SystemStatusResponse, error) {
	if s.proc == nil {
		return nil, apperrors.ErrGetSystemStatusFailed
	}

	now := time.Now()

	s.mu.Lock()
	s.sampleLocked(now)
	samples := append([]rest.StatusSample(nil), s.samples...)
	s.mu.Unlock()

	cpuPercent := 0.0
	var rss uint64
	if len(samples) > 0 {
		last := samples[len(samples)-1]
		cpuPercent = last.CPUPercent
		rss = last.MemoryRSSBytes
	}

	return &rest.SystemStatusResponse{
		CPUPercent:     cpuPercent,
		MemoryRSSBytes: rss,
		UptimeSeconds:  uint64(now.Sub(s.startedAt).Seconds()),
		Samples:        samples,
	}, nil
}

// @Injectable
func NewStatusService() *StatusService {
	proc, err := process.NewProcess(int32(os.Getpid()))
	if err != nil {
		return &StatusService{
			startedAt: time.Now(),
			samples:   make([]rest.StatusSample, 0, statusMaxSamples),
		}
	}

	_, _ = proc.Percent(0)

	return &StatusService{
		proc:      proc,
		startedAt: time.Now(),
		samples:   make([]rest.StatusSample, 0, statusMaxSamples),
	}
}
