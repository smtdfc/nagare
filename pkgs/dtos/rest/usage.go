package rest

// Summarize token usage by time range and grouping dimension. The from/to
// query parameters are RFC3339 timestamps; group_by=day buckets by UTC date.
const (
	GetUsageSummaryEndpoint = "/api/v1/usage/summary"
	GetUsageSummaryMethod   = GET
)

type GetUsageSummaryRequest struct {
	From       string `json:"-"`
	To         string `json:"-"`
	GroupBy    string `json:"-"`
	ProviderID string `json:"-"`
	Model      string `json:"-"`
	SessionID  string `json:"-"`
	Kind       string `json:"-"`
}

type UsageAggregate struct {
	Key              string `json:"key"`
	SessionID        string `json:"session_id,omitempty"`
	SessionTitle     string `json:"session_title,omitempty"`
	ProviderID       string `json:"provider_id,omitempty"`
	ProviderName     string `json:"provider_name,omitempty"`
	Model            string `json:"model,omitempty"`
	Kind             string `json:"kind,omitempty"`
	InputTokens      int64  `json:"input_tokens"`
	CachedTokens     int64  `json:"cached_tokens"`
	CacheWriteTokens int64  `json:"cache_write_tokens"`
	OutputTokens     int64  `json:"output_tokens"`
	ReasoningTokens  int64  `json:"reasoning_tokens"`
	TotalTokens      int64  `json:"total_tokens"`
	Responses        int64  `json:"responses"`
}

type UsageSummaryResponse struct {
	Rows []*UsageAggregate `json:"rows"`
}

// Get total token usage of one session, with a per-model breakdown.
const (
	GetSessionUsageEndpoint = "/api/v1/sessions/:id/usage"
	GetSessionUsageMethod   = GET
)

type SessionUsageResponse struct {
	SessionID        string            `json:"session_id"`
	InputTokens      int64             `json:"input_tokens"`
	CachedTokens     int64             `json:"cached_tokens"`
	CacheWriteTokens int64             `json:"cache_write_tokens"`
	OutputTokens     int64             `json:"output_tokens"`
	ReasoningTokens  int64             `json:"reasoning_tokens"`
	TotalTokens      int64             `json:"total_tokens"`
	Responses        int64             `json:"responses"`
	Breakdown        []*UsageAggregate `json:"breakdown"`
}
