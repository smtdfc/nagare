package domains

import "time"

const (
	NotificationLevelInfo    = "info"
	NotificationLevelSuccess = "success"
	NotificationLevelWarning = "warning"
	NotificationLevelError   = "error"
)

type Notification struct {
	ID        string
	Type      string
	Title     string
	Body      string
	Level     string
	SessionID string
	IsRead    bool
	Metadata  string
	CreatedAt time.Time
}

type NotificationFilter struct {
	Limit      int
	Offset     int
	UnreadOnly bool
}
