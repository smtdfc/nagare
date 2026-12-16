# Nagare Telegram Plugin

Telegram bot that bridges Telegram chats to Nagare chat sessions. Ported from
the v1 plugin (`smtdfc/nagare` `plugins/telegram`) to the v2 plugin SDK,
contracts and message types.

Each Telegram chat maps to one plugin session through a chat channel: the
plugin prepares the channel on the first message, forwards user text into the
session, then buffers the agent's streamed reply chunks and sends the
completed answer back to Telegram as plain text (split at Telegram's 4096
UTF-16 code-unit limit).

Tool approvals requested by the agent arrive as inline Approve/Reject buttons
attached to a message in the chat; decisions can also be sent as text
commands. Approvals stay pending until you answer them and are scoped to the
chat that received the request.

## Commands

- `/start`, `/help`, `/ping` — greeting and health check
- `/chat_id` — print the numeric Telegram chat id (used as channel id)
- `/reset` — clear the session history for this chat
- `/model_providers` — list configured model providers
- `/approve <request-id>` / `/reject <request-id>` — answer a tool approval

## Configuration

Set the bot token in one of two ways (environment variable wins):

1. `NAGARE_TELEGRAM_TOKEN` in the environment of the gateway process, or
2. `config.json` in the plugin config directory (created by the host per
   plugin) with shape `{"token": "..."}`.

The plugin exits immediately with an explanatory message when no token is
configured.

## Build and package

```sh
cd plugins/telegram
go build -o /tmp/nagare-telegram .
go test ./...
```

Package it with the Nagare CLI from this directory:

```sh
nagare plugin build [--sign <private-key>]
```

It compiles the Go source to the `bin` paths declared in `metadata.json`,
signs the binary, packs the `.nagare_plugin` archive, and signs the archive
when `--sign` is given. Install the result from **Settings → Plugin
settings** (upload, or local path on desktop).
