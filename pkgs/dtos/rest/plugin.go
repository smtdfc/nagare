package rest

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
