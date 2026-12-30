package manager

import (
	"context"
	"crypto/ed25519"
	"crypto/subtle"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"github.com/google/uuid"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/shirou/gopsutil/v4/process"

	"github.com/nagare-agent/nagare/v2/internal/plugin/resource"
	"github.com/nagare-agent/nagare/v2/internal/plugin/settings"
	"github.com/nagare-agent/nagare/v2/pkgs/helpers"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/nagare-agent/nagare/v2/pkgs/paths"
	"github.com/nagare-agent/nagare/v2/pkgs/plugin/metadata"
	"github.com/nagare-agent/nagare/v2/pkgs/security"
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

func (p *PluginManager) verifyPluginChecksum(plg *domains.Plugin) error {
	expected := strings.TrimSpace(plg.BinChecksum)
	if expected == "" {
		p.logger.Warn("plugin checksum is missing, skipping binary integrity check", "package_name", plg.PackageName)
		return nil
	}

	actual, err := security.ComputeFileChecksum(plg.Bin)
	if err != nil {
		p.logger.Error("compute plugin binary checksum failed", "err", err, "package_name", plg.PackageName)
		return fmt.Errorf("plugin binary checksum mismatch")
	}

	if subtle.ConstantTimeCompare([]byte(strings.ToLower(expected)), []byte(actual)) != 1 {
		p.logger.Error("plugin binary checksum mismatch", "package_name", plg.PackageName, "expected", expected, "actual", actual)
		return fmt.Errorf("plugin binary checksum mismatch")
	}

	return nil
}

func (p *PluginManager) ensureChecksum(ctx context.Context, plg *domains.Plugin) {
	if strings.TrimSpace(plg.BinChecksum) != "" {
		return
	}

	checksum, err := security.ComputeFileChecksum(plg.Bin)
	if err != nil {
		p.logger.Warn("backfill plugin checksum failed", "err", err, "package_name", plg.PackageName)
		return
	}

	plg.BinChecksum = checksum
	if err := p.pluginRepo.Update(ctx, plg); err != nil {
		p.logger.Warn("persist plugin checksum failed", "err", err, "package_name", plg.PackageName)
	}
}

func (p *PluginManager) setLastStatus(ctx context.Context, plg *domains.Plugin, status string) {
	plg.LastStatus = status
	if err := p.pluginRepo.Update(ctx, plg); err != nil {
		p.logger.Warn("persist plugin status failed", "err", err, "package_name", plg.PackageName, "status", status)
	}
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

func (p *PluginManager) loadTrustedPublicKeys() ([]ed25519.PublicKey, error) {
	entries, err := os.ReadDir(paths.TrustedDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("read trusted key directory: %w", err)
	}

	keys := make([]ed25519.PublicKey, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}

		raw, err := os.ReadFile(filepath.Join(paths.TrustedDir, entry.Name()))
		if err != nil {
			p.logger.Warn("read trusted plugin key failed", "file", entry.Name(), "err", err)
			continue
		}

		key, err := metadata.ParsePublicKey(string(raw))
		if err != nil {
			p.logger.Warn("skip invalid trusted plugin key", "file", entry.Name(), "err", err)
			continue
		}
		keys = append(keys, key)
	}

	return keys, nil
}

func (p *PluginManager) verifyArchiveSignature(archivePath string, detachedSignaturePath ...string) (string, error) {
	signaturePath := archivePath + ".sig"
	if len(detachedSignaturePath) > 0 && strings.TrimSpace(detachedSignaturePath[0]) != "" {
		signaturePath = detachedSignaturePath[0]
	}

	rawSignature, err := os.ReadFile(signaturePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			p.logger.Warn("plugin archive is not signed", "archive", archivePath)
			return domains.SignatureStatusUnsigned, nil
		}
		return "", fmt.Errorf("read signature file: %w", err)
	}

	signature, err := metadata.ParseSignatureFile(rawSignature)
	if err != nil {
		return "", fmt.Errorf("parse signature file: %w", err)
	}

	trustedKeys, err := p.loadTrustedPublicKeys()
	if err != nil {
		return "", err
	}
	if len(trustedKeys) == 0 {
		p.logger.Warn("plugin archive is signed but no trusted key is available", "archive", archivePath)
		return domains.SignatureStatusUnverified, nil
	}

	for _, publicKey := range trustedKeys {
		err := metadata.VerifyArchive(archivePath, signature, publicKey)
		if err == nil {
			return domains.SignatureStatusVerified, nil
		}
		if !errors.Is(err, metadata.ErrInvalidSignature) {
			return "", err
		}
	}

	return "", metadata.ErrInvalidSignature
}

func loadMetadata(metadataFile string) (*metadata.PluginMetadata, error) {
	content, err := os.ReadFile(metadataFile)
	if err != nil {
		return nil, err
	}

	return helpers.UnmarshalJson[metadata.PluginMetadata](string(content))
}

type stagedArchive struct {
	metadata        *metadata.PluginMetadata
	tempDir         string
	binaryRelPath   string
	binaryChecksum  string
	signatureStatus string
}

func (p *PluginManager) stageArchive(pluginPath, signaturePath string) (*stagedArchive, func(), error) {
	cleanup := func() {}

	if _, err := os.Stat(pluginPath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			p.logger.Warn("plugin archive not found", "archive", pluginPath)
			return nil, cleanup, apperrors.ErrPluginNotFound
		}
		p.logger.Error("stat plugin archive failed", "err", err, "archive", pluginPath)
		return nil, cleanup, apperrors.ErrInstallPluginFailed
	}

	signatureStatus, err := p.verifyArchiveSignature(pluginPath, signaturePath)
	if err != nil {
		p.logger.Error("archive signature verification failed", "err", err, "archive", pluginPath)
		return nil, cleanup, apperrors.ErrPluginSignatureInvalid
	}

	tempDir := filepath.Join(paths.TempDir, uuid.NewString())
	if err := os.MkdirAll(tempDir, 0775); err != nil {
		p.logger.Error("create plugin temp directory failed", "err", err, "path", tempDir)
		return nil, cleanup, apperrors.ErrInstallPluginFailed
	}
	cleanup = func() {
		if err := os.RemoveAll(tempDir); err != nil && !errors.Is(err, os.ErrNotExist) {
			p.logger.Warn("remove plugin temp directory failed", "err", err, "path", tempDir)
		}
	}

	if err := unpackPlugin(pluginPath, tempDir); err != nil {
		p.logger.Error("unpack plugin failed", "err", err, "archive", pluginPath)
		return nil, cleanup, apperrors.ErrUnpackPluginFailed
	}

	pluginMetadata, err := loadMetadata(filepath.Join(tempDir, "metadata.json"))
	if err != nil {
		p.logger.Error("load plugin metadata failed", "err", err, "archive", pluginPath)
		return nil, cleanup, apperrors.ErrLoadPluginMetadataFailed
	}
	if err := pluginMetadata.Validate(); err != nil {
		p.logger.Error("plugin metadata invalid", "err", err, "archive", pluginPath)
		return nil, cleanup, apperrors.ErrPluginMetadataInvalid
	}

	if pluginMetadata.ConfigSchema != "" {
		schemaPath := filepath.Join(tempDir, filepath.FromSlash(pluginMetadata.ConfigSchema))
		if _, err := metadata.LoadConfigSchema(schemaPath); err != nil {
			p.logger.Error("plugin config schema invalid", "err", err, "archive", pluginPath)
			return nil, cleanup, apperrors.ErrPluginSettingsInvalid
		}
	}

	binaryRelPath, ok := pluginMetadata.Bin[runtime.GOOS]
	if !ok {
		p.logger.Warn("plugin archive has no binary for this platform", "package_name", pluginMetadata.PackageName, "os", runtime.GOOS, "archive", pluginPath)
		return nil, cleanup, apperrors.ErrPluginBinaryMissing
	}

	cleanRelPath := filepath.Clean(binaryRelPath)
	normalized := strings.ReplaceAll(cleanRelPath, "\\", "/")
	if filepath.IsAbs(cleanRelPath) || strings.HasPrefix(normalized, "../") ||
		normalized == ".." || strings.Contains(normalized, "/../") {
		p.logger.Error("plugin binary path attempts traversal", "bin", binaryRelPath)
		return nil, cleanup, apperrors.ErrPluginMetadataInvalid
	}

	tempBinary := filepath.Join(tempDir, cleanRelPath)
	tempSignature := filepath.Join(tempDir, pluginMetadata.PackageName+".sig")
	if err := security.VerifyFileSignature(tempBinary, tempSignature); err != nil {
		p.logger.Error("plugin binary signature verification failed", "err", err, "archive", pluginPath)
		return nil, cleanup, apperrors.ErrPluginSignatureInvalid
	}

	checksum, err := security.ComputeFileChecksum(tempBinary)
	if err != nil {
		p.logger.Error("compute plugin binary checksum failed", "err", err, "archive", pluginPath)
		return nil, cleanup, apperrors.ErrInstallPluginFailed
	}

	return &stagedArchive{
		metadata:        pluginMetadata,
		tempDir:         tempDir,
		binaryRelPath:   cleanRelPath,
		binaryChecksum:  checksum,
		signatureStatus: signatureStatus,
	}, cleanup, nil
}

func installDestination(pluginDir, binaryRelPath string) (string, error) {
	cleanDir := filepath.Clean(pluginDir)
	destBinary := filepath.Clean(filepath.Join(cleanDir, binaryRelPath))
	if !strings.HasPrefix(destBinary, cleanDir+string(filepath.Separator)) {
		return "", apperrors.ErrInstallPluginFailed
	}

	return destBinary, nil
}

func (p *PluginManager) Install(ctx context.Context, pluginPath string) (*domains.Plugin, error) {
	return p.install(ctx, pluginPath, "")
}

func (p *PluginManager) InstallWithSignature(ctx context.Context, pluginPath, signaturePath string) (*domains.Plugin, error) {
	return p.install(ctx, pluginPath, signaturePath)
}

func (p *PluginManager) install(ctx context.Context, pluginPath, signaturePath string) (*domains.Plugin, error) {
	staged, cleanup, err := p.stageArchive(pluginPath, signaturePath)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	pluginDir := filepath.Join(paths.PluginDir, staged.metadata.PackageName)
	destBinary, err := installDestination(pluginDir, staged.binaryRelPath)
	if err != nil {
		p.logger.Error("resolve plugin install destination failed", "err", err, "package_name", staged.metadata.PackageName, "binary", staged.binaryRelPath)
		return nil, err
	}

	if err := helpers.CopyDir(staged.tempDir, pluginDir); err != nil {
		p.logger.Error("copy plugin files failed", "err", err, "package_name", staged.metadata.PackageName)
		return nil, apperrors.ErrInstallPluginFailed
	}
	if err := os.Chmod(destBinary, 0755); err != nil {
		p.logger.Error("chmod plugin binary failed", "err", err, "package_name", staged.metadata.PackageName, "path", destBinary)
		return nil, apperrors.ErrInstallPluginFailed
	}
	if err := p.verifyInstalledBinary(destBinary, staged.binaryChecksum); err != nil {
		return nil, err
	}

	installed := &domains.Plugin{
		PackageName:     staged.metadata.PackageName,
		Name:            staged.metadata.Name,
		Author:          staged.metadata.Author,
		Features:        domains.ParseFeatures(staged.metadata.GetFeatures()),
		Version:         staged.metadata.Version,
		Bin:             destBinary,
		BinChecksum:     staged.binaryChecksum,
		SignatureStatus: staged.signatureStatus,
		IsActive:        true,
		LastStatus:      domains.StatusUnknown,
	}

	existing, err := p.pluginRepo.GetByPackageName(ctx, staged.metadata.PackageName)
	if err != nil && !errors.Is(err, repositories.ErrNotFound) {
		p.logger.Error("look up installed plugin failed", "err", err, "package_name", staged.metadata.PackageName)
		return nil, apperrors.ErrInstallPluginFailed
	}
	if errors.Is(err, repositories.ErrNotFound) {
		if err := p.pluginRepo.Create(ctx, installed); err != nil {
			p.logger.Error("persist installed plugin failed", "err", err, "package_name", staged.metadata.PackageName)
			return nil, apperrors.ErrInstallPluginFailed
		}
	} else {
		installed.ID = existing.ID
		if err := p.pluginRepo.Update(ctx, installed); err != nil {
			p.logger.Error("persist installed plugin failed", "err", err, "package_name", staged.metadata.PackageName)
			return nil, apperrors.ErrInstallPluginFailed
		}
	}

	stored, err := p.pluginRepo.GetByPackageName(ctx, staged.metadata.PackageName)
	if err != nil {
		p.logger.Error("reload installed plugin failed", "err", err, "package_name", staged.metadata.PackageName)
		return nil, apperrors.ErrInstallPluginFailed
	}
	p.enrichConfigSchema(stored)
	if p.settingsMgr != nil {
		if err := p.settingsMgr.EnsureDefaults(ctx, stored); err != nil {
			p.logger.Warn("ensure plugin config defaults failed", "err", err, "package_name", stored.PackageName)
		}
	}

	if err := p.StartPlugin(ctx, stored); err != nil {
		return nil, apperrors.ErrStartPluginFailed
	}

	return stored, nil
}

func (p *PluginManager) Update(ctx context.Context, pluginPath string) (*domains.Plugin, error) {
	return p.update(ctx, pluginPath, "")
}

func (p *PluginManager) UpdateWithSignature(ctx context.Context, pluginPath, signaturePath string) (*domains.Plugin, error) {
	return p.update(ctx, pluginPath, signaturePath)
}

func (p *PluginManager) update(ctx context.Context, pluginPath, signaturePath string) (*domains.Plugin, error) {
	staged, cleanup, err := p.stageArchive(pluginPath, signaturePath)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	existing, err := p.pluginRepo.GetByPackageName(ctx, staged.metadata.PackageName)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, apperrors.ErrPluginNotFound
	}
	if err != nil {
		p.logger.Error("look up plugin for update failed", "err", err, "package_name", staged.metadata.PackageName)
		return nil, apperrors.ErrUpdatePluginFailed
	}

	if err := p.StopPlugin(ctx, existing); err != nil {
		p.logger.Warn("stop plugin before update failed", "err", err, "package_name", existing.PackageName)
	}

	pluginDir := filepath.Join(paths.PluginDir, staged.metadata.PackageName)
	destBinary, err := installDestination(pluginDir, staged.binaryRelPath)
	if err != nil {
		p.logger.Error("resolve plugin update destination failed", "err", err, "package_name", existing.PackageName, "binary", staged.binaryRelPath)
		return nil, apperrors.ErrUpdatePluginFailed
	}

	if err := os.RemoveAll(pluginDir); err != nil {
		p.logger.Error("remove old plugin directory failed", "err", err, "package_name", existing.PackageName, "path", pluginDir)
		return nil, apperrors.ErrUpdatePluginFailed
	}
	if err := os.MkdirAll(pluginDir, 0775); err != nil {
		p.logger.Error("create plugin directory failed", "err", err, "package_name", existing.PackageName, "path", pluginDir)
		return nil, apperrors.ErrUpdatePluginFailed
	}
	if err := helpers.CopyDir(staged.tempDir, pluginDir); err != nil {
		p.logger.Error("copy plugin files failed", "err", err, "package_name", existing.PackageName)
		return nil, apperrors.ErrUpdatePluginFailed
	}
	if err := os.Chmod(destBinary, 0755); err != nil {
		p.logger.Error("chmod plugin binary failed", "err", err, "package_name", existing.PackageName, "path", destBinary)
		return nil, apperrors.ErrUpdatePluginFailed
	}
	if err := p.verifyInstalledBinary(destBinary, staged.binaryChecksum); err != nil {
		return nil, err
	}

	existing.Name = staged.metadata.Name
	existing.Author = staged.metadata.Author
	existing.Features = domains.ParseFeatures(staged.metadata.GetFeatures())
	existing.Version = staged.metadata.Version
	existing.Bin = destBinary
	existing.BinChecksum = staged.binaryChecksum
	existing.SignatureStatus = staged.signatureStatus
	existing.IsActive = true

	if err := p.pluginRepo.Update(ctx, existing); err != nil {
		p.logger.Error("persist updated plugin failed", "err", err, "package_name", existing.PackageName)
		return nil, apperrors.ErrUpdatePluginFailed
	}
	p.enrichConfigSchema(existing)
	if p.settingsMgr != nil {
		if err := p.settingsMgr.EnsureDefaults(ctx, existing); err != nil {
			p.logger.Warn("ensure plugin config defaults failed", "err", err, "package_name", existing.PackageName)
		}
	}

	if err := p.StartPlugin(ctx, existing); err != nil {
		return nil, apperrors.ErrStartPluginFailed
	}

	return existing, nil
}

func (p *PluginManager) verifyInstalledBinary(destBinary, expectedChecksum string) error {
	actual, err := security.ComputeFileChecksum(destBinary)
	if err != nil {
		p.logger.Error("compute installed plugin checksum failed", "err", err, "path", destBinary)
		return apperrors.ErrInstallPluginFailed
	}
	if subtle.ConstantTimeCompare([]byte(expectedChecksum), []byte(actual)) != 1 {
		p.logger.Error("installed binary checksum mismatch", "expected", expectedChecksum, "actual", actual)
		return apperrors.ErrPluginChecksumMismatch
	}

	return nil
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

func (p *PluginManager) GetPluginStatus(ctx context.Context, id string) (*domains.PluginStatus, error) {
	plg, err := p.getPluginByID(ctx, id)
	if err != nil {
		if errors.Is(err, apperrors.ErrPluginNotFound) {
			return nil, err
		}
		return nil, apperrors.ErrGetPluginStatusFailed
	}

	status := &domains.PluginStatus{
		PackageName: plg.PackageName,
		Name:        plg.Name,
		Version:     plg.Version,
	}

	data, err := os.ReadFile(plg.Bin + ".pid")
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return status, nil
		}
		p.logger.Warn("read plugin pid file for status failed", "err", err, "package_name", plg.PackageName)
		return nil, apperrors.ErrGetPluginStatusFailed
	}

	pidValue, err := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 32)
	if err != nil {
		p.logger.Warn("parse plugin pid for status failed", "err", err, "package_name", plg.PackageName)
		return nil, apperrors.ErrGetPluginStatusFailed
	}

	proc, err := process.NewProcess(int32(pidValue))
	if err != nil {
		p.logger.Warn("look up plugin process for status failed", "err", err, "package_name", plg.PackageName, "pid", pidValue)
		return nil, apperrors.ErrGetPluginStatusFailed
	}

	status.PID = strconv.FormatInt(pidValue, 10)
	if cpuPercent, err := proc.CPUPercent(); err != nil {
		p.logger.Debug("read plugin cpu percent failed", "err", err, "package_name", plg.PackageName, "pid", pidValue)
	} else {
		status.CPUPercent = cpuPercent
	}
	if memoryInfo, err := proc.MemoryInfo(); err != nil {
		p.logger.Debug("read plugin memory info failed", "err", err, "package_name", plg.PackageName, "pid", pidValue)
	} else if memoryInfo != nil {
		status.MemoryUsage = float64(memoryInfo.RSS) / (1024 * 1024)
	}

	return status, nil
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
