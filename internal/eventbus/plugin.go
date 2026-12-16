package eventbus

const (
	PluginToolCallEvent       = "eventbus:plugin:tool:call"
	PluginToolCallResultEvent = "eventbus:plugin:tool:result"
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
