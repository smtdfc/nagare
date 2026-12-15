package helpers

import (
	"os"
	"runtime"
)

func SanitizedEnv(extra map[string]string) []string {
	env := []string{"PATH=" + os.Getenv("PATH")}
	if runtime.GOOS == "windows" {
		if systemRoot := os.Getenv("SystemRoot"); systemRoot != "" {
			env = append(env, "SystemRoot="+systemRoot)
		}
	}
	for k, v := range extra {
		env = append(env, k+"="+v)
	}
	return env
}
