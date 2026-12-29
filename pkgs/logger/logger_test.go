package logger_test

import (
	"testing"

	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/stretchr/testify/assert"
)

func Test_NewLogger(t *testing.T) {
	l := logger.NewLogger()

	assert.NotNil(t, l.Logger, "logger not nil")
}
