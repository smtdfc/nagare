package system

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

func clipboardReadCandidates() [][]string {
	switch runtime.GOOS {
	case "windows":
		return [][]string{{"powershell", "-NoProfile", "-Command", "Get-Clipboard"}}
	case "darwin":
		return [][]string{{"pbpaste"}}
	default:
		return [][]string{
			{"wl-paste"},
			{"xclip", "-selection", "clipboard", "-o"},
			{"xsel", "--clipboard", "--output"},
		}
	}
}

func clipboardWriteCandidates() [][]string {
	switch runtime.GOOS {
	case "windows":
		return [][]string{{"powershell", "-NoProfile", "-Command", "[Console]::In.ReadToEnd() | Set-Clipboard"}}
	case "darwin":
		return [][]string{{"pbcopy"}}
	default:
		return [][]string{
			{"wl-copy"},
			{"xclip", "-selection", "clipboard"},
			{"xsel", "--clipboard", "--input"},
		}
	}
}

func ReadClipboard() (string, error) {
	for _, candidate := range clipboardReadCandidates() {
		path, err := exec.LookPath(candidate[0])
		if err != nil {
			continue
		}
		out, err := exec.Command(path, candidate[1:]...).Output()
		if err == nil {
			return string(out), nil
		}
	}

	return "", fmt.Errorf("no clipboard read command available on this system")
}

func WriteClipboard(text string) error {
	for _, candidate := range clipboardWriteCandidates() {
		path, err := exec.LookPath(candidate[0])
		if err != nil {
			continue
		}
		cmd := exec.Command(path, candidate[1:]...)
		cmd.Stdin = strings.NewReader(text)
		if err := cmd.Run(); err == nil {
			return nil
		}
	}

	return fmt.Errorf("no clipboard write command available on this system")
}
