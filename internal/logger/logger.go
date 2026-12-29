package logger

import "github.com/nagare-agent/nagare/pkgs/logger"

// @Injectable
func LoggerProvider() *logger.Logger {
	return logger.NewLogger()
}
