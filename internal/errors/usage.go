package apperrors

var (
	ErrGetUsageFailed = NewError("Cannot get token usage at this time", 400)
)
