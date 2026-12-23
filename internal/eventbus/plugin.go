package eventbus

const (
	PluginToolCallEvent       = "eventbus:plugin:tool:call"
	PluginToolCallResultEvent = "eventbus:plugin:tool:result"
	PluginConfigUpdatedEvent  = "eventbus:plugin:config_updated"
)

type PluginToolCallEventPayload struct {
	RequestID string
	PluginID  string
	Name      string
	Args      string
}

type PluginToolCallResultEventPayload struct {
	RequestID string
	Result    string
	Error     string
}

type PluginConfigUpdatedEventPayload struct {
	PluginID          string
	Version           int
	ChangedKeys       []string
	DeletedSecretKeys []string
	RestartRequired   bool
}
