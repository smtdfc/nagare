package rest

type Channel struct {
	ID            string `json:"id"`
	SessionID     string `json:"session_id"`
	SessionTitle  string `json:"session_title,omitempty"`
	PluginID      string `json:"plugin_id,omitempty"`
	PluginName    string `json:"plugin_name"`
	ExternalID    string `json:"external_id"`
	IsActive      bool   `json:"is_active"`
	AllowMessages bool   `json:"allow_messages"`

	CurrentProviderID string `json:"current_provider_id,omitempty"`
	CurrentModel      string `json:"current_model,omitempty"`
}

// List channels
const (
	ListChannelsEndpoint = "/api/v1/channels"
	ListChannelsMethod   = GET
)

type ListChannelsResponse struct {
	Channels []*Channel `json:"channels"`
}

// Update channel settings
const (
	UpdateChannelEndpoint = "/api/v1/channels/:id"
	UpdateChannelMethod   = PATCH
)

type UpdateChannelRequest struct {
	ID                string  `json:"-"`
	IsActive          *bool   `json:"is_active,omitempty"`
	AllowMessages     *bool   `json:"allow_messages,omitempty"`
	CurrentProviderID *string `json:"current_provider_id,omitempty"`
	CurrentModel      *string `json:"current_model,omitempty"`
}

type UpdateChannelResponse struct {
	Channel *Channel `json:"channel"`
}

// Delete channel
const (
	DeleteChannelEndpoint = "/api/v1/channels/:id"
	DeleteChannelMethod   = DELETE
)

type DeleteChannelRequest struct {
	ID string `json:"-"`
}

type DeleteChannelResponse struct{}
