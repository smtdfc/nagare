package rest

import "time"

type Notification struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Level     string    `json:"level"`
	SessionID string    `json:"session_id,omitempty"`
	IsRead    bool      `json:"is_read"`
	CreatedAt time.Time `json:"created_at"`
}

// List notifications, newest first
const (
	ListNotificationsEndpoint = "/api/v1/notifications"
	ListNotificationsMethod   = GET
)

type ListNotificationsResponse struct {
	Notifications []*Notification `json:"notifications"`
}

// Get the number of unread notifications
const (
	GetUnreadNotificationCountEndpoint = "/api/v1/notifications/unread-count"
	GetUnreadNotificationCountMethod   = GET
)

type UnreadNotificationCountResponse struct {
	UnreadCount int64 `json:"unread_count"`
}

// Mark one notification as read
const (
	MarkNotificationReadEndpoint = "/api/v1/notifications/:id/read"
	MarkNotificationReadMethod   = PATCH
)

// Mark every notification as read
const (
	MarkAllNotificationsReadEndpoint = "/api/v1/notifications/read-all"
	MarkAllNotificationsReadMethod   = PATCH
)

type MarkAllNotificationsReadResponse struct {
	Updated int64 `json:"updated"`
}

// Delete a notification
const (
	DeleteNotificationEndpoint = "/api/v1/notifications/:id"
	DeleteNotificationMethod   = DELETE
)
