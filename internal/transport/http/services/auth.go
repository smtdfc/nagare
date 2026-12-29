package services

import (
	"context"

	"github.com/nagare-agent/nagare/v2/internal/auth"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
)

type AuthService struct {
	authMgr *auth.AuthenticationManager
}

func (m *AuthService) Verify(_ context.Context, request *rest.VerifyAuthRequest) (*rest.VerifyAuthResponse, error) {
	if request == nil || request.Token == "" || m.authMgr == nil {
		return &rest.VerifyAuthResponse{Valid: false}, nil
	}

	return &rest.VerifyAuthResponse{
		Valid: m.authMgr.Verify(request.Token) == nil,
	}, nil
}

// @Injectable
func NewAuthService(authMgr *auth.AuthenticationManager) *AuthService {
	return &AuthService{authMgr: authMgr}
}
