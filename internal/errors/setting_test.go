package apperrors

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSettingErrors(t *testing.T) {
	assert.Equal(t, "Cannot get settings at this time", ErrGetSettingsFailed.Message)
	assert.Equal(t, 400, ErrGetSettingsFailed.Code)
	assert.Equal(t, "Cannot update settings at this time", ErrUpdateSettingsFailed.Message)
	assert.Equal(t, 400, ErrUpdateSettingsFailed.Code)
}
