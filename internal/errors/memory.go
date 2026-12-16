package apperrors

var (
	ErrMemoryManagerUnavailable = NewError("Memory manager is unavailable", 400)
	ErrMemoryMessageNotFound    = NewError("Memory message not found", 404)
)
