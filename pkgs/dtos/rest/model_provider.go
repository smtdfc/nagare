package rest

type ModelProviderCompatible string

const (
	ModelProviderCompatibleOpenAI ModelProviderCompatible = "openai"
)

type ModelProvider struct {
	ID         string                  `json:"id"`
	Name       string                  `json:"name"`
	BaseURL    string                  `json:"base_url"`
	Compatible ModelProviderCompatible `json:"compatible"`
	Models     []string                `json:"models,omitempty"`
}

type ModelProviderCreate struct {
	Name       string                  `json:"name"`
	BaseURL    string                  `json:"base_url"`
	Compatible ModelProviderCompatible `json:"compatible"`
	APIKey     string                  `json:"api_key"`
	Models     []string                `json:"models,omitempty"`
}

// Add model provider
const (
	AddModelProviderEndpoint = "/api/v1/model-providers"
	AddModelProviderMethod   = POST
)

type AddModelProviderRequest struct {
	ModelProvider ModelProviderCreate `json:"model_provider"`
}

type AddModelProviderResponse struct {
	ModelProvider *ModelProvider `json:"model_provider"`
}

type ModelProviderUpdate struct {
	Name       string                  `json:"name"`
	BaseURL    string                  `json:"base_url"`
	Compatible ModelProviderCompatible `json:"compatible"`
	APIKey     string                  `json:"api_key"`
	// Models is optional on update: omit it to keep the manually added
	// models, send a list (possibly empty) to replace them.
	Models []string `json:"models,omitempty"`
}

// Get model provider
const (
	GetModelProviderEndpoint = "/api/v1/model-providers/:id"
	GetModelProviderMethod   = GET
)

type GetModelProviderRequest struct {
	ID string `json:"id"`
}

type GetModelProviderResponse struct {
	ModelProvider *ModelProvider `json:"model_provider"`
}

// List model providers
const (
	ListModelProvidersEndpoint = "/api/v1/model-providers"
	ListModelProvidersMethod   = GET
)

type ListModelProvidersResponse struct {
	ModelProviders []*ModelProvider `json:"model_providers"`
}

// Update model provider
const (
	UpdateModelProviderEndpoint = "/api/v1/model-providers/:id"
	UpdateModelProviderMethod   = PUT
)

type UpdateModelProviderRequest struct {
	ID            string              `json:"id"`
	ModelProvider ModelProviderUpdate `json:"model_provider"`
}

type UpdateModelProviderResponse struct {
	ModelProvider *ModelProvider `json:"model_provider"`
}

// Delete model provider
const (
	DeleteModelProviderEndpoint = "/api/v1/model-providers/:id"
	DeleteModelProviderMethod   = DELETE
)

type DeleteModelProviderRequest struct {
	ID string `json:"id"`
}

type DeleteModelProviderResponse struct {
}

// Get models
const (
	GetModelsEndpoint = "/api/v1/model-providers/:id/models"
	GetModelsMethod   = GET
)

type GetModelsRequest struct {
	ID string `json:"-"`
}

type GetModelsResponse struct {
	Models []string `json:"models"`
}
