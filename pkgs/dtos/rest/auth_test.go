package rest

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVerifyAuthEndpointConstants(t *testing.T) {
	assert.Equal(t, "/api/v1/auth/verify", VerifyAuthEndpoint)
	assert.Equal(t, POST, VerifyAuthMethod)
}

func TestVerifyAuthRequestJSON(t *testing.T) {
	raw, err := json.Marshal(&VerifyAuthRequest{Token: "abc"})
	require.NoError(t, err)
	assert.JSONEq(t, `{"token":"abc"}`, string(raw))
}

func TestVerifyAuthResponseJSON(t *testing.T) {
	raw, err := json.Marshal(&VerifyAuthResponse{Valid: true})
	require.NoError(t, err)
	assert.JSONEq(t, `{"valid":true}`, string(raw))
}
