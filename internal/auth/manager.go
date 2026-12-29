package auth

import (
	"crypto"
	"time"

	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	coresecurity "github.com/nagare-agent/nagare/v2/internal/security"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/nagare-agent/nagare/v2/pkgs/security"
)

const (
	authKeyName  = "nagare:authentication"
	tokenSubject = "user-123"
	tokenIssuer  = "nagare"
	tokenTTL     = 48 * time.Hour
)

type AuthenticationManager struct {
	privateKey crypto.PrivateKey
	publicKey  crypto.PublicKey
	logger     *logger.Logger
}

func (a *AuthenticationManager) GenerateToken() (string, error) {
	token, err := security.Sign(a.privateKey, tokenSubject, tokenIssuer, tokenTTL)
	if err != nil {
		if a.logger != nil {
			a.logger.Error("failed to generate token", "err", err)
		}
		return "", apperrors.ErrGenerateTokenFailed
	}

	return token, nil
}

func (a *AuthenticationManager) Verify(tokenString string) error {
	if err := security.Verify(a.publicKey, tokenString); err != nil {
		return apperrors.ErrTokenInvalid
	}

	return nil
}

// @Injectable
func NewAuthenticationManager(keyMgr *coresecurity.KeyManager, logger *logger.Logger) (*AuthenticationManager, error) {
	pair, err := keyMgr.EnsureKey(authKeyName)
	if err != nil {
		return nil, err
	}

	privateKey, err := security.ParsePrivateKey(pair.Private)
	if err != nil {
		return nil, err
	}

	publicKey, err := security.ParsePublicKey(pair.Public)
	if err != nil {
		return nil, err
	}

	return &AuthenticationManager{
		privateKey: privateKey,
		publicKey:  publicKey,
		logger:     logger,
	}, nil
}
