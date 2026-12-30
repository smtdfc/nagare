package service

import (
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/nagare-agent/nagare/v2/pkgs/paths"
)

// StartCore launches nagare-core detached from the terminal, recording
// its pid in the gateway pid file and appending its output to core.log.
func StartCore() error {
	if pid, ok := readPidFile(); ok && processAlive(pid) {
		return fmt.Errorf("nagare-core is already running (pid %d)", pid)
	}
	if corePortOpen() {
		return fmt.Errorf("nagare-core is already running (port %s is listening)", corePort())
	}

	binary, err := findBinary("nagare-core")
	if err != nil {
		return err
	}

	if err := os.MkdirAll(paths.LogDir, 0o755); err != nil {
		slog.Warn("create log directory failed", "path", paths.LogDir, "err", err)
	}
	logFile, err := os.OpenFile(filepath.Join(paths.LogDir, "core.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("open core log: %w", err)
	}
	defer func() { _ = logFile.Close() }()

	cmd := exec.Command(binary)
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	cmd.SysProcAttr = detachSysProcAttr()
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start nagare-core: %w", err)
	}

	pid := cmd.Process.Pid
	if err := os.WriteFile(paths.GatewayPIDFile, []byte(strconv.Itoa(pid)+"\n"), 0o644); err != nil {
		return fmt.Errorf("write pid file: %w", err)
	}
	fmt.Printf("nagare-core started (pid %d, log: %s)\n", pid, filepath.Join(paths.LogDir, "core.log"))
	return nil
}

// StopCore stops the nagare-core recorded in the gateway pid file with a
// graceful termination signal, escalating to a kill after a grace period.
func StopCore() error {
	pid, ok := readPidFile()
	if !ok {
		return fmt.Errorf("nagare-core is not running (no pid file at %s)", paths.GatewayPIDFile)
	}
	if !processAlive(pid) {
		if err := os.Remove(paths.GatewayPIDFile); err != nil && !os.IsNotExist(err) {
			slog.Warn("remove stale pid file failed", "path", paths.GatewayPIDFile, "err", err)
		}
		return fmt.Errorf("nagare-core (pid %d) was not running; stale pid file removed", pid)
	}

	proc, err := os.FindProcess(pid)
	if err != nil {
		return fmt.Errorf("find nagare-core process %d: %w", pid, err)
	}
	if err := terminateProcess(proc); err != nil {
		return fmt.Errorf("stop nagare-core (pid %d): %w", pid, err)
	}
	for range 100 {
		if !processAlive(pid) {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if processAlive(pid) {
		if err := killProcess(proc); err != nil {
			slog.Warn("force kill nagare-core failed", "pid", pid, "err", err)
		}
	}
	if err := os.Remove(paths.GatewayPIDFile); err != nil && !os.IsNotExist(err) {
		slog.Warn("remove pid file failed", "path", paths.GatewayPIDFile, "err", err)
	}
	fmt.Printf("nagare-core (pid %d) stopped\n", pid)
	return nil
}

// LaunchDesktop starts the nagare-desktop app detached.
func LaunchDesktop() error {
	binary, err := findBinary("nagare-desktop")
	if err != nil {
		return err
	}
	cmd := exec.Command(binary)
	cmd.SysProcAttr = detachSysProcAttr()
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start nagare-desktop: %w", err)
	}
	fmt.Printf("nagare-desktop started (pid %d)\n", cmd.Process.Pid)
	return nil
}

func findBinary(name string) (string, error) {
	if path, err := exec.LookPath(name); err == nil {
		return path, nil
	}

	for _, dir := range fallbackBinDirs() {
		candidates := []string{filepath.Join(dir, name)}
		if runtime.GOOS == "windows" {
			candidates = append(candidates, filepath.Join(dir, name+".exe"))
		}
		for _, candidate := range candidates {
			if info, statErr := os.Stat(candidate); statErr == nil && !info.IsDir() {
				return candidate, nil
			}
		}
	}
	return "", fmt.Errorf("%s not found in PATH or user install directory; build and install Nagare first", name)
}

func fallbackBinDirs() []string {
	var dirs []string
	if runtime.GOOS == "windows" {
		if localAppData := os.Getenv("LOCALAPPDATA"); localAppData != "" {
			dirs = append(dirs, filepath.Join(localAppData, "Programs", "Nagare", "bin"))
		}
	}
	if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, filepath.Join(home, ".local", "bin"))
	}
	return dirs
}

func corePort() string {
	if port := os.Getenv("NAGARE_PORT"); port != "" {
		return port
	}
	return "9832"
}

func readPidFile() (int, bool) {
	data, err := os.ReadFile(paths.GatewayPIDFile)
	if err != nil {
		return 0, false
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil || pid <= 0 {
		return 0, false
	}
	return pid, true
}

func corePortOpen() bool {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", corePort()), 300*time.Millisecond)
	if err != nil {
		return false
	}
	if err := conn.Close(); err != nil {
		slog.Debug("close port probe connection failed", "err", err)
	}
	return true
}
