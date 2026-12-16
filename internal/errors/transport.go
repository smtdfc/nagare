package apperrors

var (
	ErrRequestBodyInvalid = NewError("Invalid request body", 400)
	ErrPayloadInvalid     = NewError("Invalid payload", 400)
	ErrInternal           = NewError("Internal error", 500)
	ErrBadRequest         = NewError("Bad request", 400)
	ErrUnauthorized       = NewError("Unauthorized", 401)
)
