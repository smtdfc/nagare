package security

import (
	"crypto"
	"errors"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

var (
	ErrSignFailed   = errors.New("jwt: sign failed")
	ErrTokenInvalid = errors.New("jwt: invalid token")
)

func ParsePrivateKey(pemData []byte) (crypto.PrivateKey, error) {
	return jwtlib.ParseEdPrivateKeyFromPEM(pemData)
}

func ParsePublicKey(pemData []byte) (crypto.PublicKey, error) {
	return jwtlib.ParseEdPublicKeyFromPEM(pemData)
}

func Sign(privateKey crypto.PrivateKey, subject, issuer string, ttl time.Duration) (string, error) {
	now := time.Now()
	token := jwtlib.NewWithClaims(jwtlib.SigningMethodEdDSA, jwtlib.MapClaims{
		"sub": subject,
		"iss": issuer,
		"iat": now.Unix(),
		"exp": now.Add(ttl).Unix(),
	})

	tokenString, err := token.SignedString(privateKey)
	if err != nil {
		return "", errors.Join(ErrSignFailed, err)
	}
	return tokenString, nil
}

func Verify(publicKey crypto.PublicKey, tokenString string) error {
	token, err := jwtlib.Parse(tokenString, func(token *jwtlib.Token) (any, error) {
		if token.Method != jwtlib.SigningMethodEdDSA {
			return nil, ErrTokenInvalid
		}
		return publicKey, nil
	})
	if err != nil || !token.Valid {
		return ErrTokenInvalid
	}
	return nil
}
