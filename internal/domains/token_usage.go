package domains

import "time"

const (
	TokenUsageKindChat       = "chat"
	TokenUsageKindCompaction = "compaction"
)

const (
	UsageGroupByDay      = "day"
	UsageGroupByModel    = "model"
	UsageGroupByProvider = "provider"
	UsageGroupBySession  = "session"
	UsageGroupByKind     = "kind"
)

type TokenUsage struct {
	ID               string
	SessionID        string
	InvokeID         string
	ProviderID       string
	Model            string
	Kind             string
	Status           string
	InputTokens      int64
	CachedTokens     int64
	CacheWriteTokens int64
	OutputTokens     int64
	ReasoningTokens  int64
	TotalTokens      int64
	CreatedAt        time.Time
}

type UsageFilter struct {
	From       *time.Time
	To         *time.Time
	ProviderID string
	Model      string
	SessionID  string
	Kind       string
}

type TokenUsageAggregate struct {
	Key              string
	SessionID        string
	SessionTitle     string
	ProviderID       string
	ProviderName     string
	Model            string
	Kind             string
	InputTokens      int64
	CachedTokens     int64
	CacheWriteTokens int64
	OutputTokens     int64
	ReasoningTokens  int64
	TotalTokens      int64
	Responses        int64
}

type SessionUsage struct {
	SessionID        string
	InputTokens      int64
	CachedTokens     int64
	CacheWriteTokens int64
	OutputTokens     int64
	ReasoningTokens  int64
	TotalTokens      int64
	Responses        int64
	Breakdown        []*TokenUsageAggregate
}
