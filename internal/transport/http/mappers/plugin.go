package mappers

import (
	"github.com/nagare-agent/nagare/v2/internal/domains"
	pluginsettings "github.com/nagare-agent/nagare/v2/internal/plugin/settings"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
	"github.com/nagare-agent/nagare/v2/pkgs/plugin/metadata"
)

type PluginMapper struct{}

func (m *PluginMapper) ToDto(entity *domains.Plugin) *rest.Plugin {
	if entity == nil {
		return nil
	}

	features := make([]string, len(entity.Features))
	for i, feature := range entity.Features {
		features[i] = feature.ToString()
	}

	return &rest.Plugin{
		ID:              entity.ID,
		PackageName:     entity.PackageName,
		Name:            entity.Name,
		Author:          entity.Author,
		Features:        features,
		Version:         entity.Version,
		SignatureStatus: entity.SignatureStatus,
		LastStatus:      entity.LastStatus,
		IsActive:        entity.IsActive,
		HasConfigSchema: entity.ConfigSchema != "",
	}
}

func (m *PluginMapper) ToDtoList(entities []*domains.Plugin) []*rest.Plugin {
	result := make([]*rest.Plugin, len(entities))
	for i, entity := range entities {
		result[i] = m.ToDto(entity)
	}

	return result
}

func (m *PluginMapper) ToSettingsDto(settings *pluginsettings.PluginSettings) *rest.GetPluginSettingsResponse {
	if settings == nil {
		return nil
	}

	secretStatus := make(map[string]rest.PluginSecretStatus, len(settings.SecretStatus))
	for key, isSet := range settings.SecretStatus {
		secretStatus[key] = rest.PluginSecretStatus{IsSet: isSet}
	}

	return &rest.GetPluginSettingsResponse{
		PluginID:     settings.PluginID,
		Schema:       toPluginConfigSchema(settings.Schema),
		Values:       settings.Values,
		SecretStatus: secretStatus,
	}
}

func toPluginConfigSchema(schema *metadata.ConfigSchema) *rest.PluginConfigSchema {
	if schema == nil {
		return nil
	}
	sections := make([]rest.PluginConfigSection, len(schema.Sections))
	for i, section := range schema.Sections {
		fields := make([]rest.PluginConfigField, len(section.Fields))
		for j, field := range section.Fields {
			options := make([]rest.PluginConfigOption, len(field.Options))
			for k, option := range field.Options {
				options[k] = rest.PluginConfigOption{Value: option.Value, Label: option.Label}
			}
			fields[j] = rest.PluginConfigField{
				Key:         field.Key,
				Type:        field.Type,
				Label:       field.Label,
				Description: field.Description,
				Placeholder: field.Placeholder,
				Secret:      field.Secret,
				Required:    field.Required,
				Default:     field.Default,
				Options:     options,
				Min:         field.Min,
				Max:         field.Max,
				MinLength:   field.MinLength,
				MaxLength:   field.MaxLength,
				Pattern:     field.Pattern,
			}
		}
		sections[i] = rest.PluginConfigSection{
			ID:          section.ID,
			Title:       section.Title,
			Description: section.Description,
			Fields:      fields,
		}
	}
	return &rest.PluginConfigSchema{Version: schema.Version, Sections: sections}
}

func (m *PluginMapper) ToSettingsUpdate(req *rest.UpdatePluginSettingsRequest) *pluginsettings.PluginSettingsUpdate {
	if req == nil {
		return &pluginsettings.PluginSettingsUpdate{}
	}
	secrets := make(map[string]pluginsettings.SecretUpdate, len(req.Secrets))
	for key, secret := range req.Secrets {
		secrets[key] = pluginsettings.SecretUpdate{Action: secret.Action, Value: secret.Value}
	}
	return &pluginsettings.PluginSettingsUpdate{Values: req.Values, Secrets: secrets}
}

// @Injectable
func NewPluginMapper() *PluginMapper {
	return &PluginMapper{}
}
