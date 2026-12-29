package security

import (
	"path/filepath"
	"testing"

	"github.com/nagare-agent/nagare/v2/internal/configuration"
	"github.com/nagare-agent/nagare/v2/pkgs/security"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestKeyManager(t *testing.T) *KeyManager {
	t.Helper()
	dataDir := t.TempDir()
	km := NewKeyManager(&configuration.Configuration{DataDir: dataDir})
	require.NotNil(t, km)
	assert.DirExists(t, filepath.Join(dataDir, "keys"))
	return km
}

func TestKeyManager_EnsureKey_GeneratesWhenMissing(t *testing.T) {
	km := newTestKeyManager(t)

	pair, err := km.EnsureKey("nagare:auth")
	require.NoError(t, err)
	require.NotEmpty(t, pair.Public)
	require.NotEmpty(t, pair.Private)

	// The key material must be parseable as a PEM keypair.
	_, err = security.ParsePrivateKey(pair.Private)
	require.NoError(t, err)
	_, err = security.ParsePublicKey(pair.Public)
	require.NoError(t, err)
}

func TestKeyManager_EnsureKey_ReusesExistingKey(t *testing.T) {
	km := newTestKeyManager(t)

	first, err := km.EnsureKey("nagare:auth")
	require.NoError(t, err)
	second, err := km.EnsureKey("nagare:auth")
	require.NoError(t, err)

	assert.Equal(t, string(first.Private), string(second.Private), "EnsureKey must return the persisted key")
}

func TestKeyManager_SaveAndLoad(t *testing.T) {
	km := newTestKeyManager(t)
	pair, err := security.GenerateKeyPair()
	require.NoError(t, err)

	require.NoError(t, km.Save("mykey", pair))

	loaded, err := km.Load("mykey")
	require.NoError(t, err)
	assert.Equal(t, pair.Public, loaded.Public)
	assert.Equal(t, pair.Private, loaded.Private)
}

func TestKeyManager_Load_Missing(t *testing.T) {
	km := newTestKeyManager(t)

	_, err := km.Load("never-saved")
	require.Error(t, err)
}

func TestKeyManager_PersistenceAcrossInstances(t *testing.T) {
	dataDir := t.TempDir()
	km1 := NewKeyManager(&configuration.Configuration{DataDir: dataDir})

	created, err := km1.EnsureKey("nagare:auth")
	require.NoError(t, err)

	// A fresh manager over the same DataDir must read back the same key.
	km2 := NewKeyManager(&configuration.Configuration{DataDir: dataDir})
	reloaded, err := km2.Load("nagare:auth")
	require.NoError(t, err)
	assert.Equal(t, created.Public, reloaded.Public)

	// Confirm the key directory actually landed on disk.
	require.DirExists(t, filepath.Join(dataDir, "keys"))
}
