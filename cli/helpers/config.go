package helpers

import (
	"os"
	"path/filepath"
	"time"
)

const (
	AuthKeyName  = "nagare:authentication"
	TokenIssuer  = "nagare"
	DefaultOwner = "user"
)

var DefaultTTL = 48 * time.Hour

func DataDir() string {
	if dir := os.Getenv("NAGARE_DATA_DIR"); dir != "" {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ".nagare"
	}
	return filepath.Join(home, ".nagare")
}
