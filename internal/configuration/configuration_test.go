package configuration

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetEnvOrDefault(t *testing.T) {
	tests := []struct {
		name       string
		envValue   *string
		defaultVal string
		want       string
	}{
		{name: "env set", envValue: ptr("from-env"), defaultVal: "fallback", want: "from-env"},
		{name: "env unset", envValue: nil, defaultVal: "fallback", want: "fallback"},
		{name: "env empty", envValue: ptr(""), defaultVal: "fallback", want: "fallback"},
		{name: "empty default", envValue: nil, defaultVal: "", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue == nil {
				t.Setenv("NAGARE_TEST_KEY", "")
			} else {
				t.Setenv("NAGARE_TEST_KEY", *tt.envValue)
			}

			assert.Equal(t, tt.want, GetEnvOrDefault("NAGARE_TEST_KEY", tt.defaultVal))
		})
	}
}

func TestLoad_UsesEnvDataDir(t *testing.T) {
	t.Setenv("NAGARE_DATA_DIR", "/tmp/nagare-custom")

	config := Load()

	assert.Equal(t, "/tmp/nagare-custom", config.DataDir)
}

func TestLoad_FallsBackToDefault(t *testing.T) {
	t.Setenv("NAGARE_DATA_DIR", "")

	config := Load()

	assert.Equal(t, DefaultConfiguration.DataDir, config.DataDir)
	assert.NotEmpty(t, config.DataDir)
}

func TestGetIntEnvOrDefault(t *testing.T) {
	tests := []struct {
		name  string
		value string
		def   int
		want  int
	}{
		{name: "valid integer", value: "7", def: 3, want: 7},
		{name: "empty uses default", value: "", def: 3, want: 3},
		{name: "invalid uses default", value: "invalid", def: 3, want: 3},
		{name: "negative integer is parsed", value: "-2", def: 3, want: -2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("NAGARE_TEST_INT", tt.value)
			assert.Equal(t, tt.want, GetIntEnvOrDefault("NAGARE_TEST_INT", tt.def))
		})
	}
}

func TestGetEnvList(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		def  []string
		want []string
	}{
		{name: "trim comma-separated values", raw: " https://a.example, https://b.example ", def: []string{"*"}, want: []string{"https://a.example", "https://b.example"}},
		{name: "skip empty entries", raw: "a,, b, ", def: nil, want: []string{"a", "b"}},
		{name: "empty uses default", raw: "  ", def: []string{"*"}, want: []string{"*"}},
		{name: "only separators uses default", raw: ", ,", def: []string{"fallback"}, want: []string{"fallback"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("NAGARE_TEST_LIST", tt.raw)
			assert.Equal(t, tt.want, GetEnvList("NAGARE_TEST_LIST", tt.def))
		})
	}
}

func TestLoad_UsesHTTPConfiguration(t *testing.T) {
	t.Setenv("NAGARE_DATA_DIR", "/tmp/nagare")
	t.Setenv("NAGARE_PORT", "8080")
	t.Setenv("NAGARE_HOST", "127.0.0.1")
	t.Setenv("NAGARE_ALLOW_ORIGINS", "https://app.example.com,https://admin.example.com")
	t.Setenv("NAGARE_AGENT_POOL_SIZE", "5")

	config := Load()

	assert.Equal(t, "8080", config.Port)
	assert.Equal(t, "127.0.0.1", config.Host)
	assert.Equal(t, []string{"https://app.example.com", "https://admin.example.com"}, config.AllowOrigins)
	assert.Equal(t, 5, config.AgentPoolSize)
}

func TestLoad_FallsBackToHTTPDefaults(t *testing.T) {
	t.Setenv("NAGARE_PORT", "")
	t.Setenv("NAGARE_HOST", "")
	t.Setenv("NAGARE_ALLOW_ORIGINS", "")

	config := Load()

	assert.Equal(t, DefaultConfiguration.Port, config.Port)
	assert.Equal(t, DefaultConfiguration.Host, config.Host)
	assert.NotEmpty(t, config.AllowOrigins)
}

func TestDefaultConfiguration_HasDataDir(t *testing.T) {
	assert.NotEmpty(t, DefaultConfiguration.DataDir)
	assert.Equal(t, "127.0.0.1", DefaultConfiguration.Host)
	assert.False(t, DefaultConfiguration.EnableToolPromotion)
}

func TestGetBoolEnvOrDefault(t *testing.T) {
	tests := []struct {
		name  string
		value string
		def   bool
		want  bool
	}{
		{name: "true", value: "true", def: false, want: true},
		{name: "1", value: "1", def: false, want: true},
		{name: "false", value: "false", def: true, want: false},
		{name: "empty uses default", value: "", def: true, want: true},
		{name: "invalid uses default", value: "maybe", def: true, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("NAGARE_TEST_BOOL", tt.value)
			assert.Equal(t, tt.want, GetBoolEnvOrDefault("NAGARE_TEST_BOOL", tt.def))
		})
	}
}

func TestLoad_EnableToolPromotion(t *testing.T) {
	t.Setenv("NAGARE_ENABLE_TOOL_PROMOTION", "")
	assert.False(t, Load().EnableToolPromotion)

	t.Setenv("NAGARE_ENABLE_TOOL_PROMOTION", "true")
	assert.True(t, Load().EnableToolPromotion)
}

func ptr(s string) *string { return &s }
