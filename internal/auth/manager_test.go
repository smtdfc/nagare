package auth

import (
	"testing"

	"github.com/nagare-agent/nagare/v2/internal/configuration"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/security"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestAuthManager(t *testing.T) *AuthenticationManager {
	t.Helper()
	km := security.NewKeyManager(&configuration.Configuration{DataDir: t.TempDir()})
	mgr, err := NewAuthenticationManager(km, logger.NewLogger())
	require.NoError(t, err)
	return mgr
}

func TestAuthenticationManager_GenerateToken_RoundTrips(t *testing.T) {
	mgr := newTestAuthManager(t)

	token, err := mgr.GenerateToken()
	require.NoError(t, err)
	require.NotEmpty(t, token)

	// The token must verify with the manager's own public key.
	assert.NoError(t, mgr.Verify(token))
}

func TestAuthenticationManager_Verify_RejectsGarbage(t *testing.T) {
	mgr := newTestAuthManager(t)

	assert.ErrorIs(t, mgr.Verify("not.a.jwt"), apperrors.ErrTokenInvalid)
}

func TestAuthenticationManager_Verify_RejectsForeignKey(t *testing.T) {
	// A token signed by one keypair must fail verification under a different
	// manager (different keypair).
	mgrA := newTestAuthManager(t)
	mgrB := newTestAuthManager(t)

	token, err := mgrA.GenerateToken()
	require.NoError(t, err)

	assert.ErrorIs(t, mgrB.Verify(token), apperrors.ErrTokenInvalid)
}

func TestNewAuthenticationManager_CreatesKeys(t *testing.T) {
	km := security.NewKeyManager(&configuration.Configuration{DataDir: t.TempDir()})

	mgr, err := NewAuthenticationManager(km, nil)
	require.NoError(t, err)
	require.NotNil(t, mgr)
}
