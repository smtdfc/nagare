package helpers

import (
	"os"
	"runtime"
)

// SanitizedEnv builds a child-process environment from a small allowlist
// of session variables plus caller-supplied extras. HOME (and its
// Windows equivalents) must be included: os.UserHomeDir fails without
// it, which kills Go binaries that resolve paths at startup.
func SanitizedEnv(extra map[string]string) []string {
	env := []string{"PATH=" + os.Getenv("PATH")}
	passthrough := []string{"HOME", "XDG_RUNTIME_DIR", "DBUS_SESSION_BUS_ADDRESS"}
	if runtime.GOOS == "windows" {
		passthrough = append(passthrough, "SystemRoot", "USERPROFILE", "APPDATA", "LOCALAPPDATA")
	}
	for _, key := range passthrough {
		if value := os.Getenv(key); value != "" {
			env = append(env, key+"="+value)
		}
	}
	for k, v := range extra {
		env = append(env, k+"="+v)
	}
	return env
}
