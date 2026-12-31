package manager

import (
	"context"
	"crypto/ed25519"
	"crypto/subtle"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/pkgs/paths"
	"github.com/nagare-agent/nagare/v2/pkgs/plugin/metadata"
	"github.com/nagare-agent/nagare/v2/pkgs/security"
)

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
