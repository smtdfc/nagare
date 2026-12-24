package configuration

import (
	"os"
	"strconv"
	"strings"
)

func GetEnvOrDefault(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func GetIntEnvOrDefault(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	v, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}

	return v
}

func GetBoolEnvOrDefault(key string, defaultValue bool) bool {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return defaultValue
	}

	v, err := strconv.ParseBool(value)
	if err != nil {
		return defaultValue
	}

	return v
}

func GetEnvList(key string, def []string) []string {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return def
	}
	var out []string
	for _, s := range strings.Split(raw, ",") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		return def
	}
	return out
}

// @Injectable
func Load() *Configuration {
	config := &Configuration{
		DataDir:       GetEnvOrDefault("NAGARE_DATA_DIR", DefaultConfiguration.DataDir),
		Port:          GetEnvOrDefault("NAGARE_PORT", DefaultConfiguration.Port),
		Host:          GetEnvOrDefault("NAGARE_HOST", DefaultConfiguration.Host),
		AllowOrigins:  GetEnvList("NAGARE_ALLOW_ORIGINS", DefaultConfiguration.AllowOrigins),
		AgentPoolSize:       GetIntEnvOrDefault("NAGARE_AGENT_POOL_SIZE", DefaultConfiguration.AgentPoolSize),
		IPCSocket:           GetEnvOrDefault("NAGARE_IPC_SOCKET", DefaultConfiguration.IPCSocket),
		EnableToolPromotion: GetBoolEnvOrDefault("NAGARE_ENABLE_TOOL_PROMOTION", DefaultConfiguration.EnableToolPromotion),
	}

	return config
}
