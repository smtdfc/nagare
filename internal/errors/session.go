package apperrors

var (
	ErrSessionNotFound          = NewError("Session not found", 404)
	ErrCurrentProviderNotFound  = NewError("Current provider not found", 400)
	ErrCreateSessionFailed      = NewError("Cannot create a new session at this time", 400)
	ErrGetSessionFailed         = NewError("Cannot get the session at this time", 400)
	ErrListSessionsFailed       = NewError("Cannot list sessions at this time", 400)
	ErrUpdateSessionFailed      = NewError("Cannot update the session at this time", 400)
	ErrChangeCurrentModelFailed = NewError("Cannot change current model at this time", 400)
	ErrDeleteSessionFailed      = NewError("Cannot delete the session at this time", 400)
)
