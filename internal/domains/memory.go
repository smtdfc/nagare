package domains

import "time"

type MemoryFilter struct {
	Query     string
	SessionID string
	Limit     int
	After     *time.Time
	Before    *time.Time
}

type MemoryHit struct {
	MessageID    string
	SessionID    string
	SessionTitle string
	Type         string
	Role         string
	Snippet      string
	CreatedAt    time.Time
}

type SessionSearchHit struct {
	ID        string
	Title     string
	UpdatedAt time.Time
}
