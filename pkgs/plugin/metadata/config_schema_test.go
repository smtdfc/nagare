package metadata

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const validSchemaJSON = `{
  "version": 1,
  "sections": [
    {
      "id": "telegram",
      "title": "Telegram Bot",
      "fields": [
        {"key": "bot_token", "type": "string", "label": "Bot Token", "secret": true, "required": true},
        {"key": "allowed_user_ids", "type": "number_array", "label": "Allowed User IDs", "default": []},
        {"key": "enabled", "type": "boolean", "label": "Enable polling", "default": true},
        {"key": "mode", "type": "enum", "label": "Mode", "options": [{"value": "auto", "label": "Auto"}], "default": "auto"}
      ]
    }
  ]
}`

func loadSchemaFromString(t *testing.T, content string) (*ConfigSchema, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.schema.json")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return LoadConfigSchema(path)
}

func TestLoadConfigSchemaValid(t *testing.T) {
	schema, err := loadSchemaFromString(t, validSchemaJSON)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if schema.Version != 1 || len(schema.Sections) != 1 {
		t.Fatalf("unexpected schema: %+v", schema)
	}
	field := schema.FieldByKey("bot_token")
	if field == nil || !field.Secret {
		t.Fatalf("expected secret bot_token field, got %+v", field)
	}
}

func TestLoadConfigSchemaRejectsInvalid(t *testing.T) {
	cases := map[string]string{
		"unknown field":      `{"version":1,"sections":[{"title":"T","fields":[{"key":"a","type":"string","label":"A","bogus":1}]}]}`,
		"wrong version":      `{"version":2,"sections":[{"title":"T","fields":[{"key":"a","type":"string","label":"A"}]}]}`,
		"duplicate key":      `{"version":1,"sections":[{"title":"T","fields":[{"key":"a","type":"string","label":"A"},{"key":"a","type":"string","label":"B"}]}]}`,
		"bad key":            `{"version":1,"sections":[{"title":"T","fields":[{"key":"Bad-Key","type":"string","label":"A"}]}]}`,
		"unsupported type":   `{"version":1,"sections":[{"title":"T","fields":[{"key":"a","type":"object","label":"A"}]}]}`,
		"secret non-string":  `{"version":1,"sections":[{"title":"T","fields":[{"key":"a","type":"number","label":"A","secret":true}]}]}`,
		"secret default":     `{"version":1,"sections":[{"title":"T","fields":[{"key":"a","type":"string","label":"A","secret":true,"default":"x"}]}]}`,
		"enum no options":    `{"version":1,"sections":[{"title":"T","fields":[{"key":"a","type":"enum","label":"A"}]}]}`,
		"default wrong type": `{"version":1,"sections":[{"title":"T","fields":[{"key":"a","type":"number","label":"A","default":"x"}]}]}`,
		"default below min":  `{"version":1,"sections":[{"title":"T","fields":[{"key":"a","type":"number","label":"A","min":5,"default":1}]}]}`,
		"bad pattern":        `{"version":1,"sections":[{"title":"T","fields":[{"key":"a","type":"string","label":"A","pattern":"["}]}]}`,
		"min greater max":    `{"version":1,"sections":[{"title":"T","fields":[{"key":"a","type":"number","label":"A","min":10,"max":1}]}]}`,
		"no sections":        `{"version":1,"sections":[]}`,
		"empty section":      `{"version":1,"sections":[{"title":"T","fields":[]}]}`,
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := loadSchemaFromString(t, content); err == nil {
				t.Fatalf("expected error for %q, got nil", name)
			}
		})
	}
}

func TestLoadConfigSchemaRejectsOversized(t *testing.T) {
	big := validSchemaJSON + strings.Repeat(" ", MaxConfigSchemaBytes)
	if _, err := loadSchemaFromString(t, big); err == nil {
		t.Fatal("expected oversized schema to be rejected")
	}
}

func TestMetadataValidateConfigSchemaPath(t *testing.T) {
	base := PluginMetadata{
		PackageName: "nagare.plugin.test",
		Name:        "Test",
		Version:     "1.0.0",
		ApiVersion:  "1",
		Author:      "tester",
	}
	for _, bad := range []string{"../secret.json", "/etc/passwd", `a\plugin.json`, "a/../../b.json"} {
		invalid := base
		invalid.ConfigSchema = bad
		if err := invalid.Validate(); err == nil {
			t.Fatalf("expected error for config_schema %q, got nil", bad)
		}
	}
	valid := base
	valid.ConfigSchema = "config.schema.json"
	if err := valid.Validate(); err != nil {
		t.Fatalf("unexpected error for valid config_schema: %v", err)
	}
}
