package manager

import (
	"context"
	"errors"
	"os"
	"strconv"
	"strings"

	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/shirou/gopsutil/v4/process"
)

func (p *PluginManager) GetPluginStatus(ctx context.Context, id string) (*domains.PluginStatus, error) {
	plg, err := p.getPluginByID(ctx, id)
	if err != nil {
		if errors.Is(err, apperrors.ErrPluginNotFound) {
			return nil, err
		}
		return nil, apperrors.ErrGetPluginStatusFailed
	}

	status := &domains.PluginStatus{
		PackageName: plg.PackageName,
		Name:        plg.Name,
		Version:     plg.Version,
	}

	data, err := os.ReadFile(plg.Bin + ".pid")
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return status, nil
		}
		p.logger.Warn("read plugin pid file for status failed", "err", err, "package_name", plg.PackageName)
		return nil, apperrors.ErrGetPluginStatusFailed
	}

	pidValue, err := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 32)
	if err != nil {
		p.logger.Warn("parse plugin pid for status failed", "err", err, "package_name", plg.PackageName)
		return nil, apperrors.ErrGetPluginStatusFailed
	}

	proc, err := process.NewProcess(int32(pidValue))
	if err != nil {
		p.logger.Warn("look up plugin process for status failed", "err", err, "package_name", plg.PackageName, "pid", pidValue)
		return nil, apperrors.ErrGetPluginStatusFailed
	}

	status.PID = strconv.FormatInt(pidValue, 10)
	if cpuPercent, err := proc.CPUPercent(); err != nil {
		p.logger.Debug("read plugin cpu percent failed", "err", err, "package_name", plg.PackageName, "pid", pidValue)
	} else {
		status.CPUPercent = cpuPercent
	}
	if memoryInfo, err := proc.MemoryInfo(); err != nil {
		p.logger.Debug("read plugin memory info failed", "err", err, "package_name", plg.PackageName, "pid", pidValue)
	} else if memoryInfo != nil {
		status.MemoryUsage = float64(memoryInfo.RSS) / (1024 * 1024)
	}

	return status, nil
}
