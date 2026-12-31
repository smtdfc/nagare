package metadata

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
)

// MaxConfigSchemaBytes caps the size of a config.schema.json document.
const MaxConfigSchemaBytes = 256 * 1024

const (
	maxConfigSections         = 1000
	maxConfigFields           = 200
	maxConfigFieldsPerSection = 50
)

var configFieldKeyRegex = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

var supportedConfigFieldTypes = map[string]bool{
	FieldTypeString:      true,
	FieldTypeNumber:      true,
	FieldTypeBoolean:     true,
	FieldTypeEnum:        true,
	FieldTypeNumberArray: true,
	FieldTypeStringArray: true,
}

// Cell field type names used in ConfigField.Type.
const (
	FieldTypeString      = "string"
	FieldTypeNumber      = "number"
	FieldTypeBoolean     = "boolean"
	FieldTypeEnum        = "enum"
	FieldTypeNumberArray = "number_array"
	FieldTypeStringArray = "string_array"
)

// ConfigSchema is the declarative settings form a plugin ships in
// config.schema.json. The host validates it, renders a form from it and
// splits stored values into config.json (plain) and secrets.json (secret).
type ConfigSchema struct {
	Version  int             `json:"version"`
	Sections []ConfigSection `json:"sections"`
}

type ConfigSection struct {
	ID          string        `json:"id,omitempty"`
	Title       string        `json:"title"`
	Description string        `json:"description,omitempty"`
	Fields      []ConfigField `json:"fields"`
}

type ConfigField struct {
	Key         string              `json:"key"`
	Type        string              `json:"type"`
	Label       string              `json:"label"`
	Description string              `json:"description,omitempty"`
	Placeholder string              `json:"placeholder,omitempty"`
	Secret      bool                `json:"secret,omitempty"`
	Required    bool                `json:"required,omitempty"`
	Default     json.RawMessage     `json:"default,omitempty"`
	Options     []ConfigFieldOption `json:"options,omitempty"`
	Min         *float64            `json:"min,omitempty"`
	Max         *float64            `json:"max,omitempty"`
	MinLength   *int                `json:"min_length,omitempty"`
	MaxLength   *int                `json:"max_length,omitempty"`
	Pattern     string              `json:"pattern,omitempty"`
}

type ConfigFieldOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// LoadConfigSchema reads, size-caps and validates a config.schema.json
// file. Unknown JSON fields are rejected.
func LoadConfigSchema(path string) (*ConfigSchema, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("config schema: %w", err)
	}
	defer func() { _ = file.Close() }()

	data, err := io.ReadAll(io.LimitReader(file, MaxConfigSchemaBytes+1))
	if err != nil {
		return nil, fmt.Errorf("config schema: %w", err)
	}
	if len(data) > MaxConfigSchemaBytes {
		return nil, errors.New("config schema: file exceeds 256 KiB")
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var schema ConfigSchema
	if err := decoder.Decode(&schema); err != nil {
		return nil, fmt.Errorf("config schema: %w", err)
	}
	// Reject trailing content after the JSON document.
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return nil, errors.New("config schema: unexpected trailing data")
		}
		return nil, fmt.Errorf("config schema: %w", err)
	}

	if err := schema.Validate(); err != nil {
		return nil, err
	}
	return &schema, nil
}

// FieldByKey returns the field declared for key, or nil.
func (s *ConfigSchema) FieldByKey(key string) *ConfigField {
	for i := range s.Sections {
		for j := range s.Sections[i].Fields {
			if s.Sections[i].Fields[j].Key == key {
				return &s.Sections[i].Fields[j]
			}
		}
	}
	return nil
}
