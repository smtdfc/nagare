package domains

import (
	"strings"
)

type Feature string

const (
	ChatFeature          Feature = "chat"
	ModelProviderFeature Feature = "model_provider"
	SystemPromptFeature  Feature = "system_prompt"
	ToolFeature          Feature = "plugin_tool"
	NotificationFeature  Feature = "notification"
	SettingsFeature      Feature = "settings"
)

func (f Feature) ToString() string {
	return string(f)
}

func ParseFeatures(raw string) []Feature {
	parts := strings.Split(raw, ",")
	features := make([]Feature, 0, len(parts))
	for _, part := range parts {
		switch Feature(strings.TrimSpace(part)) {
		case ChatFeature:
			features = append(features, ChatFeature)
		case ModelProviderFeature:
			features = append(features, ModelProviderFeature)
		case SystemPromptFeature:
			features = append(features, SystemPromptFeature)
		case ToolFeature:
			features = append(features, ToolFeature)
		case NotificationFeature:
			features = append(features, NotificationFeature)
		case SettingsFeature:
			features = append(features, SettingsFeature)
		}
	}

	return features
}

type Plugin struct {
	ID              string
	PackageName     string
	Name            string
	Author          string
	Features        []Feature
	Version         string
	Bin             string
	BinChecksum     string
	SignatureStatus string
	IsActive        bool
	LastStatus      string
	// ConfigSchema is transient: the package-relative config schema path
	// from the installed metadata.json, enriched by the plugin manager.
	// It is not stored in the database.
	ConfigSchema string
}

const (
	SignatureStatusVerified   = "verified"
	SignatureStatusUnverified = "unverified"
	SignatureStatusUnsigned   = "unsigned"
)

const (
	StatusRunning = "running"
	StatusStopped = "stopped"
	StatusFailed  = "failed"
	StatusUnknown = "unknown"
)

func (p *Plugin) FeaturesString() string {
	values := make([]string, len(p.Features))
	for i, feature := range p.Features {
		values[i] = feature.ToString()
	}

	return strings.Join(values, ",")
}

func (p *Plugin) HasFeature(feature Feature) bool {
	for _, value := range p.Features {
		if value == feature {
			return true
		}
	}

	return false
}

type PluginStatus struct {
	PID         string
	PackageName string
	Name        string
	Version     string
	CPUPercent  float64
	MemoryUsage float64
}
