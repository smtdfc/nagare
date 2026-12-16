package eventbus

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPayload(t *testing.T) {
	payload := &Payload{Data: map[string]string{"key": "value"}}
	assert.Equal(t, map[string]string{"key": "value"}, payload.Data)
}
