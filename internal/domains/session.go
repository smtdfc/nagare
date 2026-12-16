package domains

type SessionType string

const (
	UserSession   SessionType = "user"
	PluginSession SessionType = "plugin"
)

type Session struct {
	ID       string
	Title    string
	Type     SessionType
	PluginID string

	CurrentModel      string
	CurrentProviderID string
}
