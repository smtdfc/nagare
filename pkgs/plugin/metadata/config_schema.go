package metadata

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"regexp"
	"strings"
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

func (s *ConfigSchema) Validate() error {
	if s.Version != 1 {
		return fmt.Errorf("config schema: version must be 1, got %d", s.Version)
	}
	if len(s.Sections) == 0 {
		return errors.New("config schema: at least one section is required")
	}
	if len(s.Sections) > maxConfigSections {
		return fmt.Errorf("config schema: too many sections (max %d)", maxConfigSections)
	}

	sectionIDs := make(map[string]struct{}, len(s.Sections))
	fieldKeys := make(map[string]struct{})
	totalFields := 0
	for _, section := range s.Sections {
		if section.ID != "" {
			if _, dup := sectionIDs[section.ID]; dup {
				return fmt.Errorf("config schema: duplicate section id %q", section.ID)
			}
			sectionIDs[section.ID] = struct{}{}
		}
		if len(section.Fields) == 0 {
			return errors.New("config schema: every section must declare at least one field")
		}
		if len(section.Fields) > maxConfigFieldsPerSection {
			return fmt.Errorf("config schema: section %q has too many fields (max %d)", section.Title, maxConfigFieldsPerSection)
		}
		totalFields += len(section.Fields)
		if totalFields > maxConfigFields {
			return fmt.Errorf("config schema: too many fields (max %d)", maxConfigFields)
		}
		for i := range section.Fields {
			field := &section.Fields[i]
			if err := field.validateShape(); err != nil {
				return err
			}
			if _, dup := fieldKeys[field.Key]; dup {
				return fmt.Errorf("config schema: duplicate field key %q", field.Key)
			}
			fieldKeys[field.Key] = struct{}{}
		}
	}
	return nil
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

func (f *ConfigField) validateShape() error {
	if !configFieldKeyRegex.MatchString(f.Key) {
		return fmt.Errorf("config schema: field key %q must match %s", f.Key, configFieldKeyRegex)
	}
	if !supportedConfigFieldTypes[f.Type] {
		return fmt.Errorf("config schema: field %q has unsupported type %q", f.Key, f.Type)
	}
	if f.Secret && f.Type != FieldTypeString {
		return fmt.Errorf("config schema: field %q is secret but secret fields must be string type", f.Key)
	}
	if f.Secret && len(f.Default) > 0 {
		return fmt.Errorf("config schema: field %q is secret and must not declare a default", f.Key)
	}
	if f.Min != nil && f.Max != nil && *f.Min > *f.Max {
		return fmt.Errorf("config schema: field %q has min greater than max", f.Key)
	}
	if f.MinLength != nil && *f.MinLength < 0 {
		return fmt.Errorf("config schema: field %q has negative min_length", f.Key)
	}
	if f.MaxLength != nil && *f.MaxLength < 0 {
		return fmt.Errorf("config schema: field %q has negative max_length", f.Key)
	}
	if f.MinLength != nil && f.MaxLength != nil && *f.MinLength > *f.MaxLength {
		return fmt.Errorf("config schema: field %q has min_length greater than max_length", f.Key)
	}
	if f.Pattern != "" {
		if _, err := regexp.Compile(f.Pattern); err != nil {
			return fmt.Errorf("config schema: field %q pattern does not compile: %w", f.Key, err)
		}
	}
	if f.Type == FieldTypeEnum {
		if len(f.Options) == 0 {
			return fmt.Errorf("config schema: enum field %q must declare at least one option", f.Key)
		}
		seen := make(map[string]struct{}, len(f.Options))
		for _, option := range f.Options {
			if strings.TrimSpace(option.Value) == "" {
				return fmt.Errorf("config schema: enum field %q has an option with an empty value", f.Key)
			}
			if _, dup := seen[option.Value]; dup {
				return fmt.Errorf("config schema: enum field %q has duplicate option %q", f.Key, option.Value)
			}
			seen[option.Value] = struct{}{}
		}
	}
	if len(f.Default) > 0 {
		if err := f.ValidateValue(f.Default); err != nil {
			return fmt.Errorf("config schema: field %q default: %w", f.Key, err)
		}
	}
	return nil
}

// ValidateValue checks a raw JSON value against the field's type and
// constraints. It is used for schema defaults and for user-submitted
// settings alike.
func (f *ConfigField) ValidateValue(raw json.RawMessage) error {
	switch f.Type {
	case FieldTypeString:
		var value string
		if err := json.Unmarshal(raw, &value); err != nil {
			return fmt.Errorf("field %q must be a string", f.Key)
		}
		return f.validateStringConstraints(value)
	case FieldTypeNumber:
		var value float64
		if err := json.Unmarshal(raw, &value); err != nil {
			return fmt.Errorf("field %q must be a number", f.Key)
		}
		return f.validateNumberConstraints(value)
	case FieldTypeBoolean:
		var value bool
		if err := json.Unmarshal(raw, &value); err != nil {
			return fmt.Errorf("field %q must be a boolean", f.Key)
		}
		return nil
	case FieldTypeEnum:
		var value string
		if err := json.Unmarshal(raw, &value); err != nil {
			return fmt.Errorf("field %q must be a string", f.Key)
		}
		for _, option := range f.Options {
			if option.Value == value {
				return f.validateStringConstraints(value)
			}
		}
		return fmt.Errorf("field %q must be one of the declared options", f.Key)
	case FieldTypeNumberArray:
		var rawItems []json.RawMessage
		if err := json.Unmarshal(raw, &rawItems); err != nil {
			return fmt.Errorf("field %q must be an array of numbers", f.Key)
		}
		for _, item := range rawItems {
			var value float64
			if err := json.Unmarshal(item, &value); err != nil {
				return fmt.Errorf("field %q must be an array of numbers", f.Key)
			}
			if value != math.Trunc(value) {
				return fmt.Errorf("field %q must contain only whole numbers", f.Key)
			}
			if err := f.validateNumberConstraints(value); err != nil {
				return err
			}
		}
		return nil
	case FieldTypeStringArray:
		var values []string
		if err := json.Unmarshal(raw, &values); err != nil {
			return fmt.Errorf("field %q must be an array of strings", f.Key)
		}
		for _, value := range values {
			if err := f.validateStringConstraints(value); err != nil {
				return err
			}
		}
		return nil
	default:
		return fmt.Errorf("field %q has unsupported type %q", f.Key, f.Type)
	}
}

func (f *ConfigField) validateStringConstraints(value string) error {
	length := len([]rune(value))
	if f.MinLength != nil && length < *f.MinLength {
		return fmt.Errorf("field %q is shorter than min_length %d", f.Key, *f.MinLength)
	}
	if f.MaxLength != nil && length > *f.MaxLength {
		return fmt.Errorf("field %q is longer than max_length %d", f.Key, *f.MaxLength)
	}
	if f.Pattern != "" {
		pattern, err := regexp.Compile(f.Pattern)
		if err != nil {
			return fmt.Errorf("field %q pattern does not compile: %w", f.Key, err)
		}
		if !pattern.MatchString(value) {
			return fmt.Errorf("field %q does not match the required pattern", f.Key)
		}
	}
	return nil
}

func (f *ConfigField) validateNumberConstraints(value float64) error {
	if f.Min != nil && value < *f.Min {
		return fmt.Errorf("field %q is below min %v", f.Key, *f.Min)
	}
	if f.Max != nil && value > *f.Max {
		return fmt.Errorf("field %q is above max %v", f.Key, *f.Max)
	}
	return nil
}
