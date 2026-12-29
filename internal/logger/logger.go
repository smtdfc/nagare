package logger

import "github.com/nagare-agent/nagare/v2/pkgs/logger"

// @Injectable
func LoggerProvider() *logger.Logger {
	return logger.NewLogger()
}
