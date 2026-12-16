package rest

const (
	VerifyAuthEndpoint = "/api/v1/auth/verify"
	VerifyAuthMethod   = POST
)

type VerifyAuthRequest struct {
	Token string `json:"token"`
}

type VerifyAuthResponse struct {
	Valid bool `json:"valid"`
}
