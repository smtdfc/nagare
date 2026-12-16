package system

import (
	"fmt"
	"os/exec"
	"runtime"
)

func OpenPathWithDefaultApp(path string) error {
	var cmd string
	var args []string

	switch runtime.GOOS {
	case "windows":
		cmd = "rundll32"
		args = []string{"url.dll,FileProtocolHandler", path}
	case "darwin":
		cmd = "open"
		args = []string{path}
	case "linux":
		cmd = "xdg-open"
		args = []string{path}
	default:
		return fmt.Errorf("not support OS: %s", runtime.GOOS)
	}

	return exec.Command(cmd, args...).Start()
}
