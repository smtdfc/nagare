package apperrors

var (
	ErrGetNotificationsFailed   = NewError("Cannot get notifications at this time", 400)
	ErrNotificationNotFound     = NewError("Notification not found", 404)
	ErrCreateNotificationFailed = NewError("Cannot create notification at this time", 400)
)
