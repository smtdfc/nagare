package builtins

import (
	"context"
	"runtime"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/mem"

	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	"github.com/nagare-agent/nagare/v2/pkgs/system"
)

type GetSystemStatsInput struct {
	Path string `json:"path,omitempty" jsonschema_description:"Directory to report disk usage for, defaults to the current directory"`
}

type GetSystemStatsOutput struct {
	Path              string   `json:"path"`
	DiskTotal         uint64   `json:"disk_total"`
	DiskFree          uint64   `json:"disk_free"`
	DiskUsed          uint64   `json:"disk_used"`
	DiskUsedPercent   float64  `json:"disk_used_percent"`
	MemoryTotal       uint64   `json:"memory_total"`
	MemoryUsed        uint64   `json:"memory_used"`
	MemoryAvailable   uint64   `json:"memory_available"`
	MemoryUsedPercent float64  `json:"memory_used_percent"`
	CPUCount          int      `json:"cpu_count"`
	LoadAverage1m     float64  `json:"load_average_1m"`
	UptimeSeconds     uint64   `json:"uptime_seconds"`
	BatteryPercent    *float64 `json:"battery_percent,omitempty"`
	BatteryCharging   *bool    `json:"battery_charging,omitempty"`
}

var GetSystemStatsTool = DefineTool(
	"get_system_stats",
	"Returns disk, memory, CPU load, uptime and battery statistics of this machine",
	func(_ context.Context, input *GetSystemStatsInput) (GetSystemStatsOutput, error) {
		path := input.Path
		if path == "" {
			path = "."
		}

		diskUsage, err := disk.Usage(path)
		if err != nil {
			return GetSystemStatsOutput{}, err
		}

		memory, err := mem.VirtualMemory()
		if err != nil {
			return GetSystemStatsOutput{}, err
		}

		uptime, err := host.Uptime()
		if err != nil {
			return GetSystemStatsOutput{}, err
		}

		counts, err := cpu.Counts(false)
		if err != nil || counts == 0 {
			counts = runtime.NumCPU()
		}

		var loadAverage1m float64
		if avg, err := load.Avg(); err == nil {
			loadAverage1m = avg.Load1
		}

		batteryPercent, batteryCharging := system.BatteryStatus()

		return GetSystemStatsOutput{
			Path:              path,
			DiskTotal:         diskUsage.Total,
			DiskFree:          diskUsage.Free,
			DiskUsed:          diskUsage.Used,
			DiskUsedPercent:   diskUsage.UsedPercent,
			MemoryTotal:       memory.Total,
			MemoryUsed:        memory.Used,
			MemoryAvailable:   memory.Available,
			MemoryUsedPercent: memory.UsedPercent,
			CPUCount:          counts,
			LoadAverage1m:     loadAverage1m,
			UptimeSeconds:     uptime,
			BatteryPercent:    batteryPercent,
			BatteryCharging:   batteryCharging,
		}, nil
	},
	[]base.ToolCategory{base.System},
)
