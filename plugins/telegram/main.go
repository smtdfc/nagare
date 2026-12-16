package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/mymmrac/telego"
	sdk "github.com/smtdfc/nagare/pkgs/plugin/sdk"
)

//go:embed metadata.json
var metadata string

type telegramConfig struct {
	Token string `json:"token"`
}

func resolveToken(pluginClient *sdk.PluginClient) string {
	if token := os.Getenv("NAGARE_TELEGRAM_TOKEN"); token != "" {
		return token
	}
	if pluginClient.ConfigDir == "" {
		return ""
	}

	raw, err := os.ReadFile(filepath.Join(pluginClient.ConfigDir, "config.json"))
	if err != nil {
		return ""
	}

	var cfg telegramConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return ""
	}
	return cfg.Token
}

func main() {
	ctx := context.Background()
	pluginClient := sdk.NewPlugin()

	token := resolveToken(pluginClient)
	if token == "" {
		fmt.Println("telegram token is not configured: set NAGARE_TELEGRAM_TOKEN or \"token\" in config.json in the plugin config dir")
		os.Exit(1)
	}

	bot, err := telego.NewBot(token)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	telegramPlugin := NewTelegramPlugin(bot, pluginClient)

	err = telegramPlugin.Start(ctx)
	if err != nil {
		fmt.Println("Plugin start error :", err)
	}
}
