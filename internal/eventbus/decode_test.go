package eventbus

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type decodeTestPayload struct {
	Name string `json:"name"`
}

func TestDecodePayload_DirectAndPointerValues(t *testing.T) {
	value := decodeTestPayload{Name: "nagare"}
	got, err := DecodePayload[decodeTestPayload](Payload{Data: value})
	require.NoError(t, err)
	assert.Equal(t, value, got)

	got, err = DecodePayload[decodeTestPayload](Payload{Data: &value})
	require.NoError(t, err)
	assert.Equal(t, value, got)

	pointer, err := DecodePayload[*decodeTestPayload](Payload{Data: value})
	require.NoError(t, err)
	require.NotNil(t, pointer)
	assert.Equal(t, value, *pointer)
}

func TestDecodePayload_DecodesJSONCompatibleValues(t *testing.T) {
	got, err := DecodePayload[decodeTestPayload](Payload{Data: map[string]any{"name": "nagare"}})
	require.NoError(t, err)
	assert.Equal(t, "nagare", got.Name)
}

func TestDecodePayload_RejectsNilAndMalformedValues(t *testing.T) {
	_, err := DecodePayload[decodeTestPayload](Payload{})
	assert.ErrorContains(t, err, "payload data is nil")

	_, err = DecodePayload[decodeTestPayload](Payload{Data: make(chan int)})
	assert.ErrorContains(t, err, "encode payload")

	_, err = DecodePayload[decodeTestPayload](Payload{Data: map[string]any{"name": make(chan int)}})
	assert.ErrorContains(t, err, "encode payload")

	_, err = DecodePayload[decodeTestPayload](Payload{Data: []string{"not an object"}})
	assert.ErrorContains(t, err, "decode payload into")
}
