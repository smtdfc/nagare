package sdk

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// LoadConfig reads the plugin's config.json and overlays secrets.json on
// top of it. Missing files count as empty; malformed JSON is an error.
// Values are never logged.
func (p *PluginClient) LoadConfig() (map[string]any, error) {
	config, err := p.readConfigFile("config.json")
	if err != nil {
		return nil, err
	}
	secrets, err := p.readConfigFile("secrets.json")
	if err != nil {
		return nil, err
	}
	for key, value := range secrets {
		config[key] = value
	}
	return config, nil
}

// GetSecret returns a secret value from secrets.json only. It reports
// false when the key is missing or its value is not a string.
func (p *PluginClient) GetSecret(key string) (string, bool) {
	secrets, err := p.readConfigFile("secrets.json")
	if err != nil {
		return "", false
	}
	value, ok := secrets[key].(string)
	if !ok {
		return "", false
	}
	return value, true
}

func (p *PluginClient) readConfigFile(name string) (map[string]any, error) {
	values := map[string]any{}
	if p.ConfigDir == "" {
		return values, nil
	}
	data, err := os.ReadFile(filepath.Join(p.ConfigDir, name))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return values, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return values, nil
	}
	if err := json.Unmarshal(data, &values); err != nil {
		return nil, err
	}
	if values == nil {
		values = map[string]any{}
	}
	return values, nil
}
