package apperrors

var (
	ErrCronJobNotFound          = NewError("Cronjob not found", 404)
	ErrCreateCronJobFailed      = NewError("Cannot create a cronjob at this time", 400)
	ErrListCronJobsFailed       = NewError("Cannot list cronjobs at this time", 400)
	ErrDeleteCronJobFailed      = NewError("Cannot delete the cronjob at this time", 400)
	ErrAdvanceCronJobFailed     = NewError("Cannot advance the cronjob at this time", 400)
	ErrUpdateCronJobFailed      = NewError("Cannot update the cronjob at this time", 400)
	ErrCronJobExpressionInvalid = NewError("The cron expression is invalid", 400)
	ErrCronJobSessionMissing    = NewError("A cronjob must belong to a session", 400)
	ErrCronJobNameEmpty         = NewError("The cronjob name cannot be empty", 400)
	ErrCronJobPromptEmpty       = NewError("The cronjob prompt cannot be empty", 400)
)
