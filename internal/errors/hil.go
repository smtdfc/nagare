package apperrors

var ErrApprovalTimeout = NewError("approval timed out", 400)

var (
	ErrApprovalRequestNotFound   = NewError("approval request not found", 404)
	ErrApprovalPrincipalMismatch = NewError("approval principal mismatch", 400)
)
