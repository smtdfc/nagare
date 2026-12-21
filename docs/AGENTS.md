# Documentation project instructions

## About this project

- This is the Nagare documentation site (Mintlify), in `docs/`.
- Pages are MDX files with YAML frontmatter. Configuration and navigation live in `docs.json`.
- English pages live in `docs/en/**`; Vietnamese pages in `docs/vi/**`. Both languages must be kept in sync: when you change an English page, make the matching Vietnamese change (or flag it), and update the navigation for both languages in `docs.json`.

## Verified facts — do not contradict the code

Always check the code before writing a claim. As of the current tree:

- The `nagare` CLI has only `nagare auth token` (`--user`/`-u`, `--ttl`, default 48h) and `nagare plugin build` (`--sign`/`-s`). No other subcommands, no `--version`.
- The background core is a separate binary, `nagare-core` (from `internal/main.go`), run directly. Default port 9832 (`NAGARE_PORT`).
- The UI is the Tauri desktop app (`client/desktop`, UI in `client/ui`); there is no standalone web-server command.
- Keys are plain files under `~/.nagare/keys/` (0600). Never claim an OS credential store.
- Env vars: see `internal/configuration/env.go` (core), plugin vars (`NAGARE_PLUGIN_*`), `NAGARE_TELEGRAM_TOKEN`. Data layout: `pkgs/paths/paths.go`.
- Only installer: `scripts/install/linux.sh`, installs from local `./dist`. Build: `scripts/build.sh`. No download installers.
- Model providers: only the OpenAI adapter (`internal/modelprovider/adapters/openai.go`, Responses API). API keys are fields on the provider; default/summary model live in Settings -> Conversation.
- Tool names: grep `DefineTool` names in `internal/tool/builtins/` before listing any tool. Approval is per-action inside a tool; HIL timeout 5 minutes.
- Settings pages: channels, conversation, logs, mcp, plugins, providers, usage, status; top-level notifications and cronjobs pages.
- Session actions: create/list/get/update/delete/history/snapshot/send/cancel/rename/switch-model/compact/approve.
- Known breakage (mention, don't fix in docs): Cargo workspace references missing `crates/computer-use`; release workflow references missing `scripts/prepare.sh`.

## Style preferences

- Use active voice and second person ("you")
- Keep sentences concise — one idea per sentence
- Use sentence case for headings
- Bold for UI elements: Click **Settings**
- Code formatting for file names, commands, paths, and code references
- No emojis in docs or code
- Write code/docs identifiers in English; Vietnamese only in the `vi` tree

## Content boundaries

- Document only behavior that exists in the code. If a feature isn't in the tree, don't document it.
- Mirror English changes into Vietnamese.
