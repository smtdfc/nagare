package manager

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/google/uuid"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/pkgs/helpers"
	"github.com/nagare-agent/nagare/v2/pkgs/paths"
)

func (p *PluginManager) setLastStatus(ctx context.Context, plg *domains.Plugin, status string) {
	plg.LastStatus = status
	if err := p.pluginRepo.Update(ctx, plg); err != nil {
		p.logger.Warn("persist plugin status failed", "err", err, "package_name", plg.PackageName, "status", status)
	}
}

func (p *PluginManager) StartPlugin(ctx context.Context, plg *domains.Plugin) error {
	if err := p.verifyPluginChecksum(plg); err != nil {
		p.setLastStatus(ctx, plg, domains.StatusFailed)
		return err
	}

	connectCode := uuid.NewString()

	p.mu.Lock()
	p.connectCodes[plg.PackageName] = connectCode
	socketPath := p.socketPath
	p.mu.Unlock()

	if socketPath == "" {
		socketPath = paths.PluginSocketPath
	}

	if err := os.MkdirAll(paths.PluginLogDir, 0755); err != nil {
		p.logger.Warn("create plugin log dir failed", "err", err)
	}

	cmd := exec.Command(plg.Bin)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = helpers.SanitizedEnv(map[string]string{
		"NAGARE_PLUGIN_CONNECT_CODE": connectCode,
		"NAGARE_PLUGIN_SOCKET_PATH":  socketPath,
		"NAGARE_PLUGIN_LOG_FILE":     filepath.Join(paths.PluginLogDir, plg.PackageName+".log"),
		"NAGARE_PLUGIN_CONFIG_DIR":   filepath.Join(paths.PluginConfigDir, plg.PackageName),
		"NAGARE_PLUGIN_DATA_DIR":     filepath.Join(paths.PluginDataDir, plg.PackageName),
	})

	if err := cmd.Start(); err != nil {
		p.logger.Error("start plugin failed", "err", err, "package_name", plg.PackageName)
		p.setLastStatus(ctx, plg, domains.StatusFailed)
		return apperrors.ErrStartPluginFailed
	}

	pidPath := plg.Bin + ".pid"
	if err := os.WriteFile(pidPath, []byte(fmt.Sprintf("%d", cmd.Process.Pid)), 0644); err != nil {
		p.logger.Warn("write plugin pid file failed", "err", err, "package_name", plg.PackageName)
	}

	// Reap the child when it exits so dead plugins do not linger as
	// zombies under the core.
	go func() {
		if err := cmd.Wait(); err != nil {
			p.logger.Warn("plugin process exited", "package_name", plg.PackageName, "err", err)
		}
	}()

	p.setLastStatus(ctx, plg, domains.StatusRunning)
	return nil
}

func (p *PluginManager) StopPlugin(ctx context.Context, plg *domains.Plugin) error {
	defer p.releaseResources(plg)

	pidPath := plg.Bin + ".pid"
	data, err := os.ReadFile(pidPath)
	if err != nil {
		if os.IsNotExist(err) {
			p.setLastStatus(ctx, plg, domains.StatusStopped)
			return nil
		}

		p.logger.Warn("read plugin pid file failed", "package_name", plg.PackageName, "path", pidPath, "err", err)
		p.setLastStatus(ctx, plg, domains.StatusFailed)
		return apperrors.ErrStopPluginFailed
	}

	var pid int
	if _, err := fmt.Sscanf(string(data), "%d", &pid); err != nil {
		p.logger.Warn("parse plugin pid file failed", "package_name", plg.PackageName, "path", pidPath, "err", err)
		if removeErr := os.Remove(pidPath); removeErr != nil && !os.IsNotExist(removeErr) {
			p.logger.Warn("remove invalid plugin pid file failed", "package_name", plg.PackageName, "path", pidPath, "err", removeErr)
		}
		p.setLastStatus(ctx, plg, domains.StatusFailed)
		return apperrors.ErrStopPluginFailed
	}

	process, err := os.FindProcess(pid)
	if err != nil {
		p.logger.Warn("find plugin process failed", "err", err, "pid", pid, "package_name", plg.PackageName)
	} else if err := process.Kill(); err != nil {
		p.logger.Warn("kill plugin process failed", "err", err, "pid", pid, "package_name", plg.PackageName)
	}

	if err := os.Remove(pidPath); err != nil && !os.IsNotExist(err) {
		p.logger.Warn("remove plugin pid file failed", "package_name", plg.PackageName, "path", pidPath, "err", err)
	}

	p.mu.Lock()
	delete(p.connectCodes, plg.PackageName)
	p.mu.Unlock()

	p.setLastStatus(ctx, plg, domains.StatusStopped)
	return nil
}
