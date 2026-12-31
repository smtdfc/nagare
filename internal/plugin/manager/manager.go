package manager

import (
	"context"
	"crypto/subtle"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"sync"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/plugin/resource"
	"github.com/nagare-agent/nagare/v2/internal/plugin/settings"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/nagare-agent/nagare/v2/pkgs/paths"
)

type PluginManager struct {
	mu           sync.RWMutex
	pluginRepo   *repositories.PluginRepository
	resourceMgr  *resource.Manager
	settingsMgr  *settings.Manager
	connectCodes map[string]string
	socketPath   string
	logger       *slog.Logger
}

func (p *PluginManager) enrichConfigSchema(plg *domains.Plugin) {
	if plg == nil {
		return
	}
	meta, err := loadMetadata(filepath.Join(paths.PluginDir, plg.PackageName, "metadata.json"))
	if err != nil {
		p.logger.Warn("load plugin metadata for config schema failed", "package_name", plg.PackageName, "err", err)
		return
	}
	plg.ConfigSchema = meta.ConfigSchema
}

func (p *PluginManager) Get(ctx context.Context, id string) (*domains.Plugin, error) {
	plg, err := p.pluginRepo.GetByID(ctx, id)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, apperrors.ErrPluginNotFound
	}
	if err != nil {
		return nil, err
	}

	p.enrichConfigSchema(plg)
	return plg, nil
}

func (p *PluginManager) List(ctx context.Context) ([]*domains.Plugin, error) {
	entities, err := p.pluginRepo.List(ctx)
	if err != nil {
		return nil, err
	}
	for _, entity := range entities {
		p.enrichConfigSchema(entity)
	}
	return entities, nil
}

func (p *PluginManager) StartAll(ctx context.Context) error {
	active, err := p.pluginRepo.ListActive(ctx)
	if err != nil {
		return err
	}

	for _, plg := range active {
		p.ensureChecksum(ctx, plg)
		if err := p.StartPlugin(ctx, plg); err != nil {
			p.logger.Warn("start plugin failed, continuing", "err", err, "package_name", plg.PackageName)
		}
	}

	return nil
}

func (p *PluginManager) StopAll(ctx context.Context) error {
	active, err := p.pluginRepo.ListActive(ctx)
	if err != nil {
		return err
	}

	for _, plg := range active {
		if err := p.StopPlugin(ctx, plg); err != nil {
			p.logger.Warn("stop plugin failed, continuing", "err", err, "package_name", plg.PackageName)
		}
	}

	return nil
}

func (p *PluginManager) ValidConnect(ctx context.Context, packageName string, connectCode string) (*domains.Plugin, error) {
	plg, err := p.pluginRepo.GetByPackageName(ctx, packageName)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, apperrors.ErrPluginNotFound
	}
	if err != nil {
		return nil, apperrors.ErrCheckPluginConnectionFailed
	}

	p.mu.RLock()
	code, ok := p.connectCodes[packageName]
	p.mu.RUnlock()
	if !ok {
		return nil, apperrors.ErrPluginConnectionInvalid
	}
	if subtle.ConstantTimeCompare([]byte(code), []byte(connectCode)) != 1 {
		return nil, apperrors.ErrPluginConnectionInvalid
	}

	return plg, nil
}

func (p *PluginManager) getPluginByID(ctx context.Context, id string) (*domains.Plugin, error) {
	plg, err := p.pluginRepo.GetByID(ctx, id)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, apperrors.ErrPluginNotFound
	}
	if err != nil {
		return nil, err
	}

	return plg, nil
}

func (p *PluginManager) Uninstall(ctx context.Context, id string) error {
	plg, err := p.getPluginByID(ctx, id)
	if err != nil {
		if errors.Is(err, apperrors.ErrPluginNotFound) {
			return err
		}
		return apperrors.ErrUninstallPluginFailed
	}

	if err := p.StopPlugin(ctx, plg); err != nil {
		p.logger.Warn("stop plugin before uninstall failed", "err", err, "package_name", plg.PackageName)
	}

	if err := p.pluginRepo.Delete(ctx, plg.ID); err != nil {
		p.logger.Error("delete plugin record failed", "err", err, "package_name", plg.PackageName, "plugin_id", plg.ID)
		return apperrors.ErrUninstallPluginFailed
	}

	p.releaseResources(plg)

	if err := os.RemoveAll(filepath.Join(paths.PluginDir, plg.PackageName)); err != nil {
		p.logger.Warn("remove plugin directory failed", "err", err, "package_name", plg.PackageName)
	}

	if p.settingsMgr != nil {
		if err := p.settingsMgr.RemoveConfig(ctx, plg.PackageName); err != nil {
			p.logger.Warn("remove plugin config directory failed", "err", err, "package_name", plg.PackageName)
		}
	}

	return nil
}

func (p *PluginManager) Activate(ctx context.Context, id string) error {
	plg, err := p.getPluginByID(ctx, id)
	if err != nil {
		if errors.Is(err, apperrors.ErrPluginNotFound) {
			return err
		}
		return apperrors.ErrActivatePluginFailed
	}

	if plg.IsActive {
		return apperrors.ErrPluginAlreadyActive
	}

	p.ensureChecksum(ctx, plg)

	plg.IsActive = true
	if err := p.pluginRepo.Update(ctx, plg); err != nil {
		p.logger.Error("persist plugin activation failed", "err", err, "package_name", plg.PackageName, "plugin_id", plg.ID)
		return apperrors.ErrActivatePluginFailed
	}

	return p.StartPlugin(ctx, plg)
}

func (p *PluginManager) Deactivate(ctx context.Context, id string) error {
	plg, err := p.getPluginByID(ctx, id)
	if err != nil {
		if errors.Is(err, apperrors.ErrPluginNotFound) {
			return err
		}
		return apperrors.ErrDeactivatePluginFailed
	}

	if !plg.IsActive {
		return apperrors.ErrPluginNotActive
	}

	if err := p.StopPlugin(ctx, plg); err != nil {
		return apperrors.ErrDeactivatePluginFailed
	}

	plg.IsActive = false
	if err := p.pluginRepo.Update(ctx, plg); err != nil {
		p.logger.Error("persist plugin deactivation failed", "err", err, "package_name", plg.PackageName, "plugin_id", plg.ID)
		return apperrors.ErrDeactivatePluginFailed
	}

	return nil
}

func (p *PluginManager) SetSocketPath(path string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.socketPath = path
}

func (p *PluginManager) SetConnectCode(packageName string, code string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.connectCodes[packageName] = code
}

func (p *PluginManager) releaseResources(plg *domains.Plugin) {
	if p.resourceMgr == nil || plg == nil {
		return
	}

	p.resourceMgr.Release(plg.ID)
}

// @Injectable
func NewPluginManager(
	pluginRepo *repositories.PluginRepository,
	resourceMgr *resource.Manager,
	settingsMgr *settings.Manager,
	logger *logger.Logger,
) *PluginManager {
	return &PluginManager{
		pluginRepo:   pluginRepo,
		resourceMgr:  resourceMgr,
		settingsMgr:  settingsMgr,
		connectCodes: map[string]string{},
		socketPath:   paths.PluginSocketPath,
		logger:       logger.With("module", "plugin-manager"),
	}
}
