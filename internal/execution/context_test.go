package execution

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewContext(t *testing.T) {
	ctx := NewContext(context.Background())
	assert.NotNil(t, ctx)
}

func TestContext_Session(t *testing.T) {
	ctx := NewContext(context.Background()).WithSession("session-1", "invoke-1")

	assert.Equal(t, "session-1", ctx.GetSessionID())
	assert.Equal(t, "invoke-1", ctx.GetInvokeID())
}
