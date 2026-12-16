package contracts

const (
	SendNotificationEvent        Event = "plugin:send_notification"
	SendNotificationSuccessEvent Event = "plugin:send_notification:success"
	SendNotificationFailedEvent  Event = "plugin:send_notification:failed"
)

type SendNotificationEventPayload struct {
	Title     string `json:"title"`
	Body      string `json:"body"`
	Level     string `json:"level"`
	Type      string `json:"type"`
	SessionID string `json:"sessionID"`
}

type SendNotificationSuccessEventPayload struct{}

type SendNotificationFailedEventPayload struct {
	Cause string `json:"cause"`
}
