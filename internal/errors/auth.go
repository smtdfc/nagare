package apperrors

var (
	ErrGenerateTokenFailed = NewError("failed to generate token", 400)
	ErrTokenInvalid        = NewError("invalid token", 400)
)
