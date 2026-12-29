package helpers

import (
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"

	"github.com/nagare-agent/nagare/v2/pkgs/security"
)

type KeyStore struct {
	dir string
}

func NewKeyStore(dataDir string) *KeyStore {
	return &KeyStore{dir: filepath.Join(dataDir, "keys")}
}

func (s *KeyStore) paths(name string) (string, string) {
	encoded := base64.StdEncoding.EncodeToString([]byte(name))
	return filepath.Join(s.dir, encoded, base64.StdEncoding.EncodeToString([]byte(name+"_pub"))),
		filepath.Join(s.dir, encoded, base64.StdEncoding.EncodeToString([]byte(name+"_private")))
}

func (s *KeyStore) load(name string) (*security.Pair, error) {
	publicPath, privatePath := s.paths(name)

	public, err := os.ReadFile(publicPath)
	if err != nil {
		return nil, err
	}
	private, err := os.ReadFile(privatePath)
	if err != nil {
		return nil, err
	}

	return &security.Pair{Public: public, Private: private}, nil
}

func (s *KeyStore) save(name string, pair *security.Pair) error {
	publicPath, privatePath := s.paths(name)
	if err := os.MkdirAll(filepath.Dir(publicPath), 0700); err != nil {
		return err
	}
	if err := os.WriteFile(publicPath, pair.Public, 0600); err != nil {
		return err
	}
	return os.WriteFile(privatePath, pair.Private, 0600)
}

func (s *KeyStore) Ensure(name string) (*security.Pair, error) {
	pair, err := s.load(name)
	if err == nil {
		return pair, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	pair, err = security.GenerateKeyPair()
	if err != nil {
		return nil, err
	}
	if err := s.save(name, pair); err != nil {
		return nil, err
	}
	return pair, nil
}
