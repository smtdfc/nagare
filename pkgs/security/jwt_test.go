package security

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newKeyPair(t *testing.T) (privateKey, publicKey []byte, privKey, pubKey interface{}) {
	t.Helper()
	pair, err := GenerateKeyPair()
	require.NoError(t, err)
	privateKey = pair.Private
	publicKey = pair.Public
	privKey, err = ParsePrivateKey(pair.Private)
	require.NoError(t, err)
	pubKey, err = ParsePublicKey(pair.Public)
	require.NoError(t, err)
	return
}

func TestParseKeys(t *testing.T) {
	privPEM, pubPEM, priv, pub := newKeyPair(t)

	assert.NotNil(t, priv)
	assert.NotNil(t, pub)
	assert.NotEmpty(t, privPEM)
	assert.NotEmpty(t, pubPEM)
}

func TestParsePrivateKey_InvalidPEM(t *testing.T) {
	_, err := ParsePrivateKey([]byte("not-a-pem"))
	require.Error(t, err)
}

func TestParsePublicKey_InvalidPEM(t *testing.T) {
	_, err := ParsePublicKey([]byte("not-a-pem"))
	require.Error(t, err)
}

func TestSignAndVerify(t *testing.T) {
	_, _, priv, pub := newKeyPair(t)

	token, err := Sign(priv, "user-1", "nagare", 10*time.Minute)
	require.NoError(t, err)
	require.NotEmpty(t, token)

	assert.NoError(t, Verify(pub, token))
}

func TestVerify_RejectsWrongKey(t *testing.T) {
	_, _, priv, _ := newKeyPair(t)
	_, _, _, otherPub := newKeyPair(t)

	token, err := Sign(priv, "user-1", "nagare", 10*time.Minute)
	require.NoError(t, err)

	assert.ErrorIs(t, Verify(otherPub, token), ErrTokenInvalid)
}

func TestVerify_RejectsGarbage(t *testing.T) {
	_, _, _, pub := newKeyPair(t)
	assert.ErrorIs(t, Verify(pub, "not.a.jwt"), ErrTokenInvalid)
}

func TestParsePrivateKey_Nil(t *testing.T) {
	_, err := ParsePrivateKey(nil)
	require.Error(t, err)
}
