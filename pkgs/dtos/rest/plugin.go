package rest

import "encoding/json"

type Plugin struct {
	ID              string   `json:"id"`
	PackageName     string   `json:"packageName"`
	Name            string   `json:"name"`
	Author          string   `json:"author"`
	Features        []string `json:"features"`
	Version         string   `json:"version"`
	SignatureStatus string   `json:"signatureStatus"`
	LastStatus      string   `json:"lastStatus"`
	IsActive        bool     `json:"isActive"`
	HasConfigSchema bool     `json:"has_config_schema"`
}

type PluginStatus struct {
	PID         string  `json:"pid"`
	PackageName string  `json:"packageName"`
	Name        string  `json:"name"`
	Version     string  `json:"version"`
	CPUPercent  float64 `json:"cpuPercent"`
	MemoryUsage float64 `json:"memoryUsage"`
}

// List plugins
const (
	ListPluginsEndpoint = "/api/v1/plugins"
	ListPluginsMethod   = GET
)

type ListPluginsResponse struct {
	Plugins []*Plugin `json:"plugins"`
}

// Install plugin from an uploaded archive
const (
	InstallPluginEndpoint = "/api/v1/plugins/install"
	InstallPluginMethod   = POST
)

type InstallPluginResponse struct {
	Plugin  *Plugin `json:"plugin"`
	Warning string  `json:"warning,omitempty"`
}

// Install plugin from a local path
const (
	InstallLocalPluginEndpoint = "/api/v1/plugins/install-local"
	InstallLocalPluginMethod   = POST
)

type InstallLocalPluginRequest struct {
	Path string `json:"path"`
}

type InstallLocalPluginResponse struct {
	Plugin  *Plugin `json:"plugin"`
	Warning string  `json:"warning,omitempty"`
}

// Update plugin from an uploaded archive
const (
	UpdatePluginEndpoint = "/api/v1/plugins/update"
	UpdatePluginMethod   = POST
)

type UpdatePluginResponse struct {
	Plugin  *Plugin `json:"plugin"`
	Warning string  `json:"warning,omitempty"`
}

// Update plugin from a local path
const (
	UpdateLocalPluginEndpoint = "/api/v1/plugins/update-local"
	UpdateLocalPluginMethod   = POST
)

type UpdateLocalPluginRequest struct {
	Path string `json:"path"`
}

type UpdateLocalPluginResponse struct {
	Plugin  *Plugin `json:"plugin"`
	Warning string  `json:"warning,omitempty"`
}

// Uninstall plugin
const (
	UninstallPluginEndpoint = "/api/v1/plugins/:id"
	UninstallPluginMethod   = DELETE
)

// Activate plugin
const (
	ActivatePluginEndpoint = "/api/v1/plugins/:id/activate"
	ActivatePluginMethod   = POST
)

// Deactivate plugin
const (
	DeactivatePluginEndpoint = "/api/v1/plugins/:id/deactivate"
	DeactivatePluginMethod   = POST
)

// Get plugin status
const (
	GetPluginStatusEndpoint = "/api/v1/plugins/:id/status"
	GetPluginStatusMethod   = GET
)

type GetPluginStatusResponse struct {
	Status *PluginStatus `json:"status"`
}

// Plugin settings
const (
	GetPluginSettingsMethod    = GET
	GetPluginSettingsEndpoint  = "/api/v1/plugins/:id/settings"
	UpdatePluginSettingsMethod = PUT
	UpdatePluginSettingsEndpoint = "/api/v1/plugins/:id/settings"
)

type PluginConfigSchema struct {
	Version  int                   `json:"version"`
	Sections []PluginConfigSection `json:"sections"`
}

type PluginConfigSection struct {
	ID          string              `json:"id,omitempty"`
	Title       string              `json:"title"`
	Description string              `json:"description,omitempty"`
	Fields      []PluginConfigField `json:"fields"`
}

type PluginConfigField struct {
	Key         string               `json:"key"`
	Type        string               `json:"type"`
	Label       string               `json:"label"`
	Description string               `json:"description,omitempty"`
	Placeholder string               `json:"placeholder,omitempty"`
	Secret      bool                 `json:"secret,omitempty"`
	Required    bool                 `json:"required,omitempty"`
	Default     json.RawMessage      `json:"default,omitempty"`
	Options     []PluginConfigOption `json:"options,omitempty"`
	Min         *float64             `json:"min,omitempty"`
	Max         *float64             `json:"max,omitempty"`
	MinLength   *int                 `json:"min_length,omitempty"`
	MaxLength   *int                 `json:"max_length,omitempty"`
	Pattern     string               `json:"pattern,omitempty"`
}

type PluginConfigOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type PluginSecretStatus struct {
	IsSet bool `json:"is_set"`
}

type GetPluginSettingsRequest struct {
	ID string `json:"-"`
}

type GetPluginSettingsResponse struct {
	PluginID     string                       `json:"plugin_id"`
	Schema       *PluginConfigSchema          `json:"schema"`
	Values       map[string]json.RawMessage   `json:"values"`
	SecretStatus map[string]PluginSecretStatus `json:"secrets"`
}

type PluginSecretUpdate struct {
	Action string `json:"action"`
	Value  string `json:"value,omitempty"`
}

type UpdatePluginSettingsRequest struct {
	Values  map[string]json.RawMessage    `json:"values"`
	Secrets map[string]PluginSecretUpdate `json:"secrets,omitempty"`
}

type UpdatePluginSettingsResponse struct {
	Settings        *GetPluginSettingsResponse `json:"settings"`
	RestartRequired bool                       `json:"restart_required"`
}
