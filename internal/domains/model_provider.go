package domains

type ModelProviderCompatible string

const (
	OpenAI ModelProviderCompatible = "openai"
)

type ModelProvider struct {
	ID         string
	Name       string
	BaseURL    string
	APIKey     string
	Compatible ModelProviderCompatible
	// Models are model IDs added manually by the user, merged into the
	// list returned by the provider's /models endpoint (which some
	// providers do not implement).
	Models []string
}
