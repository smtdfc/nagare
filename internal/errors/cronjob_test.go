package apperrors

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCronJobErrors(t *testing.T) {
	tests := []struct {
		name string
		err  *BaseError
		code int
		msg  string
	}{
		{"not found", ErrCronJobNotFound, 404, "Cronjob not found"},
		{"create", ErrCreateCronJobFailed, 400, "Cannot create a cronjob at this time"},
		{"list", ErrListCronJobsFailed, 400, "Cannot list cronjobs at this time"},
		{"delete", ErrDeleteCronJobFailed, 400, "Cannot delete the cronjob at this time"},
		{"advance", ErrAdvanceCronJobFailed, 400, "Cannot advance the cronjob at this time"},
		{"invalid expression", ErrCronJobExpressionInvalid, 400, "The cron expression is invalid"},
		{"missing session", ErrCronJobSessionMissing, 400, "A cronjob must belong to a session"},
		{"empty name", ErrCronJobNameEmpty, 400, "The cronjob name cannot be empty"},
		{"empty prompt", ErrCronJobPromptEmpty, 400, "The cronjob prompt cannot be empty"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.code, tt.err.Code)
			assert.Equal(t, tt.msg, tt.err.Message)
		})
	}
}
