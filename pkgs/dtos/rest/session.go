package rest

type SessionType string

const (
	SessionTypeUser   SessionType = "user"
	SessionTypePlugin SessionType = "plugin"
)

type Session struct {
	ID       string      `json:"id"`
	Title    string      `json:"title"`
	Type     SessionType `json:"type"`
	PluginID string      `json:"plugin_id,omitempty"`

	CurrentModel      string `json:"current_model,omitempty"`
	CurrentProviderID string `json:"current_provider_id,omitempty"`
}

type SessionCreate struct {
	Title             string `json:"title"`
	CurrentModel      string `json:"current_model,omitempty"`
	CurrentProviderID string `json:"current_provider_id,omitempty"`
}

type SessionUpdate struct {
	Title             string `json:"title"`
	CurrentModel      string `json:"current_model,omitempty"`
	CurrentProviderID string `json:"current_provider_id,omitempty"`
}

// Create session
const (
	CreateSessionEndpoint = "/api/v1/sessions"
	CreateSessionMethod   = POST
)

type CreateSessionRequest struct {
	Session SessionCreate `json:"session"`
}

type CreateSessionResponse struct {
	Session *Session `json:"session"`
}

// Get session
const (
	GetSessionEndpoint = "/api/v1/sessions/:id"
	GetSessionMethod   = GET
)

type GetSessionRequest struct {
	ID string `json:"-"`
}

type GetSessionResponse struct {
	Session *Session `json:"session"`
}

// List sessions
const (
	ListSessionsEndpoint = "/api/v1/sessions"
	ListSessionsMethod   = GET
)

type ListSessionsResponse struct {
	Sessions []*Session `json:"sessions"`
}

// Update session
const (
	UpdateSessionEndpoint = "/api/v1/sessions/:id"
	UpdateSessionMethod   = PUT
)

type UpdateSessionRequest struct {
	ID      string        `json:"-"`
	Session SessionUpdate `json:"session"`
}

type UpdateSessionResponse struct {
	Session *Session `json:"session"`
}

// Rename session
const (
	RenameSessionEndpoint = "/api/v1/sessions/:id/rename"
	RenameSessionMethod   = PUT
)

type RenameSessionRequest struct {
	ID    string `json:"-"`
	Title string `json:"title"`
}

type RenameSessionResponse struct {
	Session *Session `json:"session"`
}

// Delete session
const (
	DeleteSessionEndpoint = "/api/v1/sessions/:id"
	DeleteSessionMethod   = DELETE
)

type DeleteSessionRequest struct {
	ID string `json:"id"`
}

type DeleteSessionResponse struct {
}

// HIL Approve
const (
	ApproveHILEndpoint = "/api/v1/sessions/:id/hil/:request_id/approve"
	ApproveHILMethod   = POST
)

type ApproveHILRequest struct {
	ID        string `json:"-"`
	SessionID string `json:"-"`
	Approved  bool   `json:"approved"`
	Reason    string `json:"reason,omitempty"`
}

type ApproveHILResponse struct{}

// Switch model
const (
	SwitchModelEndpoint = "/api/v1/sessions/:id/switch-model"
	SwitchModelMethod   = PUT
)

type SwitchModelRequest struct {
	ID            string `json:"-"`
	Model         string `json:"model,omitempty"`
	ModelProvider string `json:"model_provider,omitempty"`
}

type SwitchModelResponse struct {
	Session *Session `json:"session"`
}

// Compact conversation
const (
	CompactSessionEndpoint = "/api/v1/sessions/:id/compact"
	CompactSessionMethod   = POST
)

type CompactSessionRequest struct {
	ID string `json:"-"`
}

type CompactSessionResponse struct {
	SessionID string `json:"session_id"`
	InvokeID  string `json:"invoke_id"`
}
