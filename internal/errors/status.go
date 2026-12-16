package apperrors

var (
	ErrGetSystemStatusFailed = NewError("Cannot get system status at this time", 400)
)
