package rest

import "time"

// Get live status of the Nagare server process itself: its CPU usage,
// resident memory and uptime, plus a short rolling series for charting.
const (
	GetSystemStatusEndpoint = "/api/v1/status"
	GetSystemStatusMethod   = GET
)

type StatusSample struct {
	Timestamp      time.Time `json:"timestamp"`
	CPUPercent     float64   `json:"cpu_percent"`
	MemoryRSSBytes uint64    `json:"memory_rss_bytes"`
}

type SystemStatusResponse struct {
	CPUPercent     float64        `json:"cpu_percent"`
	MemoryRSSBytes uint64         `json:"memory_rss_bytes"`
	UptimeSeconds  uint64         `json:"uptime_seconds"`
	Samples        []StatusSample `json:"samples"`
}
