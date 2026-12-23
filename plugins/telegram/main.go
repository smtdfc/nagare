package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"

	"github.com/mymmrac/telego"
	sdk "github.com/smtdfc/nagare/pkgs/plugin/sdk"
)

//go:embed metadata.json
var metadata string

type telegramConfig struct {
	BotToken       string  `json:"bot_token"`
	Token          string  `json:"token"`
	AllowedUserIDs []int64 `json:"allowed_user_ids"`
	Enabled        *bool   `json:"enabled"`
}

func (c telegramConfig) pollingEnabled() bool {
	return c.Enabled == nil || *c.Enabled
}

// loadTelegramConfig reads the merged config (config.json overlaid with
// secrets.json) through the SDK helper.
func loadTelegramConfig(pluginClient *sdk.PluginClient) (telegramConfig, error) {
	values, err := pluginClient.LoadConfig()
	if err != nil {
		return telegramConfig{}, err
	}
	encoded, err := json.Marshal(values)
	if err != nil {
		return telegramConfig{}, err
	}
	var cfg telegramConfig
	if err := json.Unmarshal(encoded, &cfg); err != nil {
		return telegramConfig{}, err
	}
	return cfg, nil
}

// resolveToken picks the bot token in order: the bot_token secret
// written by the settings UI, the NAGARE_TELEGRAM_TOKEN env fallback,
// then the legacy "token" key in config.json.
func resolveToken(pluginClient *sdk.PluginClient, cfg telegramConfig) string {
	if token, ok := pluginClient.GetSecret("bot_token"); ok && token != "" {
		return token
	}
	if token := os.Getenv("NAGARE_TELEGRAM_TOKEN"); token != "" {
		return token
	}
	return cfg.Token
}

func main() {
	ctx := context.Background()
	pluginClient := sdk.NewPlugin()

	cfg, err := loadTelegramConfig(pluginClient)
	if err != nil {
		fmt.Println("failed to load telegram config:", err)
		os.Exit(1)
	}

	token := resolveToken(pluginClient, cfg)
	if token == "" {
		fmt.Println("telegram token is not configured: set the Bot Token in plugin settings, NAGARE_TELEGRAM_TOKEN, or the legacy \"token\" in config.json")
		os.Exit(1)
	}

	bot, err := telego.NewBot(token)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	telegramPlugin := NewTelegramPlugin(bot, pluginClient)
	telegramPlugin.applyConfig(cfg)

	err = telegramPlugin.Start(ctx)
	if err != nil {
		fmt.Println("Plugin start error :", err)
	}
}
