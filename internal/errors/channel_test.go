package apperrors

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestChannelErrors(t *testing.T) {
	tests := []struct {
		name string
		err  *BaseError
		code int
		msg  string
	}{
		{"not found", ErrChannelNotFound, 404, "Channel not found"},
		{"disabled", ErrChannelDisabled, 403, "Channel is disabled"},
		{"messages not allowed", ErrChannelMessagesNotAllowed, 403, "Channel does not allow messages"},
		{"create", ErrCreateChannelFailed, 400, "Cannot create a channel at this time"},
		{"get", ErrGetChannelFailed, 400, "Cannot get the channel at this time"},
		{"list", ErrListChannelsFailed, 400, "Cannot list channels at this time"},
		{"update", ErrUpdateChannelFailed, 400, "Cannot update the channel at this time"},
		{"delete", ErrDeleteChannelFailed, 400, "Cannot delete the channel at this time"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.code, tt.err.Code)
			assert.Equal(t, tt.msg, tt.err.Message)
		})
	}
}
