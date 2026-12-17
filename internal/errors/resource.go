package apperrors

var (
	ErrResourceNotFound        = NewError("Resource not found", 404)
	ErrResourceInvalid         = NewError("Invalid resource", 400)
	ErrResourceTooLarge        = NewError("Resource exceeds the size limit", 413)
	ErrResourceUnsupportedType = NewError("Unsupported resource type", 400)
	ErrSaveResourceFailed      = NewError("Cannot save the resource at this time", 400)
	ErrGetResourceFailed       = NewError("Cannot get the resource at this time", 400)
	ErrDeleteResourceFailed    = NewError("Cannot delete the resource at this time", 400)
)
