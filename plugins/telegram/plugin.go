package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
	contracts "github.com/smtdfc/nagare/pkgs/plugin/contracts"
	sdk "github.com/smtdfc/nagare/pkgs/plugin/sdk"
)

// discardLogger is used when the plugin client is not wired up, so unit tests
// can construct a TelegramPlugin without a logger.
var discardLogger = slog.New(slog.NewTextHandler(io.Discard, nil))

// logger returns the plugin logger, falling back to a no-op logger when the
// plugin client is missing.
func (tp *TelegramPlugin) logger() *slog.Logger {
	if tp.pluginClient != nil && tp.pluginClient.Logger != nil {
		return tp.pluginClient.Logger
	}
	return discardLogger
}

type TelegramPlugin struct {
	mu           sync.Mutex
	bot          *telego.Bot
	pluginClient *sdk.PluginClient
	channels     map[string]struct{}
	idleTimers   map[string]*time.Timer

	queues         map[string][]telego.Update
	isProcessing   map[string]bool
	messageBuffers sync.Map
	approvals      map[string]pendingToolApproval

	cfgMu          sync.RWMutex
	allowedUserIDs map[int64]struct{}
	enabled        bool
	polling        bool
	pollCancel     context.CancelFunc
}

type pendingToolApproval struct {
	channelID string
	messageID int
}

func NewTelegramPlugin(bot *telego.Bot, pluginClient *sdk.PluginClient) *TelegramPlugin {
	return &TelegramPlugin{
		bot:          bot,
		pluginClient: pluginClient,
		channels:     make(map[string]struct{}),
		idleTimers:   make(map[string]*time.Timer),
		queues:       make(map[string][]telego.Update),
		isProcessing: make(map[string]bool),
		approvals:    make(map[string]pendingToolApproval),
		enabled:      true,
	}
}

func (tp *TelegramPlugin) Start(ctx context.Context) error {
	_, err := tp.pluginClient.LoadMetadata(metadata)
	if err != nil {
		return err
	}

	tp.pluginClient.OnReceivedChatMessage = tp.OnReceivedChatMessage
	tp.pluginClient.OnConfigUpdated = tp.handleConfigUpdated
	return tp.pluginClient.Start(
		ctx,
		func() {
			err := tp.pluginClient.Handshake(ctx)
			if err != nil {
				return
			}

			tp.startPolling(ctx)
		},
	)
}

func (tp *TelegramPlugin) applyConfig(cfg telegramConfig) {
	tp.cfgMu.Lock()
	defer tp.cfgMu.Unlock()

	tp.enabled = cfg.pollingEnabled()
	if len(cfg.AllowedUserIDs) == 0 {
		tp.allowedUserIDs = nil
		return
	}
	tp.allowedUserIDs = make(map[int64]struct{}, len(cfg.AllowedUserIDs))
	for _, id := range cfg.AllowedUserIDs {
		tp.allowedUserIDs[id] = struct{}{}
	}
}

func (tp *TelegramPlugin) isEnabled() bool {
	tp.cfgMu.RLock()
	defer tp.cfgMu.RUnlock()
	return tp.enabled
}

func (tp *TelegramPlugin) isAllowedUser(userID int64, hasSender bool) bool {
	tp.cfgMu.RLock()
	defer tp.cfgMu.RUnlock()

	if len(tp.allowedUserIDs) == 0 {
		return true
	}
	if !hasSender {
		return false
	}
	_, ok := tp.allowedUserIDs[userID]
	return ok
}

func (tp *TelegramPlugin) startPolling(ctx context.Context) {
	tp.cfgMu.Lock()
	if tp.polling {
		tp.cfgMu.Unlock()
		return
	}
	if !tp.enabled {
		tp.cfgMu.Unlock()
		return
	}
	pollCtx, cancel := context.WithCancel(ctx)
	tp.pollCancel = cancel
	tp.polling = true
	tp.cfgMu.Unlock()

	go func() {
		updates, _ := tp.bot.UpdatesViaLongPolling(pollCtx, nil)
		for update := range updates {
			if update.CallbackQuery != nil {
				tp.handleCallbackQuery(update)
				continue
			}
			if update.Message != nil {
				tp.enqueueMessage(update)
			}
		}
		tp.cfgMu.Lock()
		tp.polling = false
		tp.cfgMu.Unlock()
	}()
}

func (tp *TelegramPlugin) stopPolling() {
	tp.cfgMu.Lock()
	defer tp.cfgMu.Unlock()

	if tp.pollCancel != nil {
		tp.pollCancel()
		tp.pollCancel = nil
	}
}

func (tp *TelegramPlugin) handleConfigUpdated(payload contracts.ConfigUpdatedEventPayload) {
	cfg, err := loadTelegramConfig(tp.pluginClient)
	if err != nil {
		tp.logger().Error("reload telegram config failed", "error", err)
		return
	}
	tp.applyConfig(cfg)

	if slices.Contains(payload.ChangedKeys, "bot_token") || payload.RestartRequired {
		tp.logger().Warn("telegram token changed; restart the plugin to apply it")
	}

	if tp.isEnabled() {
		tp.startPolling(context.Background())
	} else {
		tp.stopPolling()
	}
}

// approvalKeyboard builds the inline keyboard with Approve / Reject buttons
// for a pending tool approval request.
func (tp *TelegramPlugin) approvalKeyboard(requestID string) *telego.InlineKeyboardMarkup {
	return &telego.InlineKeyboardMarkup{
		InlineKeyboard: [][]telego.InlineKeyboardButton{
			{
				{Text: "✅ Approve", CallbackData: fmt.Sprintf("approve:%s", requestID)},
				{Text: "❌ Reject", CallbackData: fmt.Sprintf("reject:%s", requestID)},
			},
		},
	}
}

func escapeMarkdownV2(text string) string {
	replacer := strings.NewReplacer(
		"_", "\\_",
		"*", "\\*",
		"[", "\\[",
		"]", "\\]",
		"(", "\\(",
		")", "\\)",
		"~", "\\~",
		"`", "\\`",
		">", "\\>",
		"#", "\\#",
		"+", "\\+",
		"-", "\\-",
		"=", "\\=",
		"|", "\\|",
		"{", "\\{",
		"}", "\\}",
		".", "\\.",
		"!", "\\!",
	)
	return replacer.Replace(text)
}

// sendTextMessage sends a text message to a Telegram chat, splitting it into
// multiple messages when it exceeds Telegram's message length limit.
func (tp *TelegramPlugin) sendTextMessage(ctx context.Context, chatID int64, text string) error {
	if strings.TrimSpace(text) == "" {
		return nil
	}

	for _, chunk := range splitMessage(text, telegramMaxMessageLength) {
		params := tu.Message(tu.ID(chatID), chunk)
		if _, err := tp.bot.SendMessage(ctx, params); err != nil {
			tp.logger().Error("Error sending messages to telegram", "chatID", chatID, "error", err)
			return err
		}
	}

	return nil
}
