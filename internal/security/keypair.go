package security

import (
	"log/slog"
	"os"
	"path/filepath"

	"github.com/nagare-agent/nagare/v2/internal/configuration"
	"github.com/nagare-agent/nagare/v2/pkgs/helpers"
	"github.com/nagare-agent/nagare/v2/pkgs/security"
)

type KeyPair = security.Pair

type KeyManager struct {
	keyStorePath string
}

func (k *KeyManager) getPaths(name string) (string, string, string) {
	keyPath := filepath.Join(k.keyStorePath, helpers.Base64(name))
	publicKeyPath := filepath.Join(keyPath, helpers.Base64(name+"_pub"))
	privateKeyPath := filepath.Join(keyPath, helpers.Base64(name+"_private"))

	return keyPath, publicKeyPath, privateKeyPath
}

func (k *KeyManager) Save(name string, keyPair *KeyPair) error {
	_, pubKeyPath, priKeyPath := k.getPaths(name)
	if err := os.MkdirAll(filepath.Dir(pubKeyPath), 0700); err != nil {
		return err
	}

	if err := os.WriteFile(pubKeyPath, keyPair.Public, 0600); err != nil {
		return err
	}

	return os.WriteFile(priKeyPath, keyPair.Private, 0600)
}

func (k *KeyManager) Load(name string) (*KeyPair, error) {
	_, pubKeyPath, priKeyPath := k.getPaths(name)

	publicKey, err := os.ReadFile(pubKeyPath)
	if err != nil {
		return nil, err
	}

	privateKey, err := os.ReadFile(priKeyPath)
	if err != nil {
		return nil, err
	}

	return &KeyPair{
		Public:  publicKey,
		Private: privateKey,
	}, nil
}

func (k *KeyManager) EnsureKey(name string) (*KeyPair, error) {
	keyPath, _, _ := k.getPaths(name)
	exist, err := helpers.PathExists(keyPath)
	if err != nil {
		return nil, err
	}

	if !exist {
		newKeyPair, err := security.GenerateKeyPair()
		if err != nil {
			return nil, err
		}

		if err := k.Save(name, newKeyPair); err != nil {
			return nil, err
		}

		return newKeyPair, nil
	}

	return k.Load(name)
}

// @Injectable
func NewKeyManager(config *configuration.Configuration) *KeyManager {
	keyStorePath := filepath.Join(config.DataDir, "keys")
	if err := os.MkdirAll(keyStorePath, 0700); err != nil {
		slog.Warn("create key store directory failed", "path", keyStorePath, "err", err)
	}
	return &KeyManager{
		keyStorePath: keyStorePath,
	}
}
