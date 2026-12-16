package apperrors

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSessionErrors(t *testing.T) {
	tests := []struct {
		name string
		err  *BaseError
		code int
		msg  string
	}{
		{"not found", ErrSessionNotFound, 404, "Session not found"},
		{"create", ErrCreateSessionFailed, 400, "Cannot create a new session at this time"},
		{"get", ErrGetSessionFailed, 400, "Cannot get the session at this time"},
		{"list", ErrListSessionsFailed, 400, "Cannot list sessions at this time"},
		{"update", ErrUpdateSessionFailed, 400, "Cannot update the session at this time"},
		{"delete", ErrDeleteSessionFailed, 400, "Cannot delete the session at this time"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.code, tt.err.Code)
			assert.Equal(t, tt.msg, tt.err.Message)
		})
	}
}
