package manager

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/google/uuid"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/pkgs/helpers"
	"github.com/nagare-agent/nagare/v2/pkgs/paths"
	"github.com/nagare-agent/nagare/v2/pkgs/plugin/metadata"
	"github.com/nagare-agent/nagare/v2/pkgs/security"
)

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

func (p *PluginManager) deployStagedPlugin(staged *stagedArchive, pluginDir, destBinary, packageName string, opErr error) error {
	if err := helpers.CopyDir(staged.tempDir, pluginDir); err != nil {
		p.logger.Error("copy plugin files failed", "err", err, "package_name", packageName)
		return opErr
	}
	if err := os.Chmod(destBinary, 0755); err != nil {
		p.logger.Error("chmod plugin binary failed", "err", err, "package_name", packageName, "path", destBinary)
		return opErr
	}
	if err := p.verifyInstalledBinary(destBinary, staged.binaryChecksum); err != nil {
		return err
	}
	return nil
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

	if err := p.deployStagedPlugin(staged, pluginDir, destBinary, staged.metadata.PackageName, apperrors.ErrInstallPluginFailed); err != nil {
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
	if err := p.deployStagedPlugin(staged, pluginDir, destBinary, existing.PackageName, apperrors.ErrUpdatePluginFailed); err != nil {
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
