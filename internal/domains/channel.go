package domains

// Channel is the messaging link bound 1:1 to a plugin session. ExternalID
// is the identifier the plugin addresses its messages by (for example a
// Telegram chat id). User sessions have no channel.
type Channel struct {
	ID            string
	SessionID     string
	SessionTitle  string
	PluginID      string
	ExternalID    string
	IsActive      bool
	AllowMessages bool

	PluginName string
}
