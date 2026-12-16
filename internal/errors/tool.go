package apperrors

var (
	ErrToolArgsIncorrect       = NewError("Incorrect tool args", 400)
	ErrToolNotFound            = NewError("Tool not found", 404)
	ErrToolArgsSchemaMalformed = NewError("Incorrect tool args schema", 400)
	ErrMarshalToolResultFailed = NewError("Failed to marshal tool result", 400)
)
