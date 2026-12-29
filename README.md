<p align="center">
  <h1 align="center">🌊 Nagare</h1>
  <p align="center">
    <strong>A lightweight, local AI desktop assistant that lives on your machine.</strong>
  </p>
  <p align="center">
    <a href="https://github.com/nagare-agent/nagare/releases"><img src="https://img.shields.io/github/v/release/nagare-agent/nagare?color=blue&style=flat-square" alt="Release" /></a>
    <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.27+-00ADD8?style=flat-square&logo=go" alt="Go" /></a>
    <a href="https://www.rust-lang.org/"><img src="https://img.shields.io/badge/Rust-dea584?style=flat-square&logo=rust" alt="Rust" /></a>
    <a href="https://react.dev/"><img src="https://img.shields.io/badge/React-19-61DAFB?style=flat-square&logo=react" alt="React 19" /></a>
    <a href="./LICENSE"><img src="https://img.shields.io/badge/License-MIT-green?style=flat-square" alt="License" /></a>
  </p>
</p>

---

## What is Nagare?

**Nagare** (流れ - _flow_) is a personal AI assistant built directly for your desktop.

It runs quietly in the background on your computer (Linux, macOS, Windows), helping you automate daily workflows, control system tasks, schedule reminders and cron jobs, connect external MCP servers, and interact via a React 19 / Tauri desktop app, browser UI, or chat channels like Telegram—all while keeping your conversations, memories, and secrets local on your machine.

---

## Why Nagare?

- 🖐️ **Hands on Your OS:** Out of the box, Nagare can manage files, run shell commands, control display brightness, audio volume, processes, and power states, and execute scheduled cron jobs—with Human-in-the-Loop (HIL) approval prompts for sensitive actions.
- 🔌 **MCP & Lightweight Plugin System:** Connect **MCP** servers (`stdio`/HTTP) or write out-of-process plugins in **Go** (`pkgs/plugin/sdk`) or **Rust** (`crates/plugin-sdk`) communicating over local IPC (Unix Domain Sockets & Windows Named Pipes) with `config.schema.json` UI support. A plugin crash never takes down the core.
- 🖥️ **Desktop & Web Interface:** Built-in React 19 dashboard packaged with Tauri v2 (`nagare-desktop`), plus a bundled Telegram plugin (`plugins/telegram`).

---

## Quick Start

### 1. Install from GitHub Releases

#### Linux (`x86_64`)

Run the install script directly—it downloads the latest `nagare-linux-amd64.tar.gz` release and installs `nagare-core`, `nagare`, and `nagare-desktop` into `~/.local/bin`:

```bash
curl -fsSL https://raw.githubusercontent.com/nagare-agent/nagare/main/scripts/install/linux.sh | bash
```

To install a specific release tag:

```bash
NAGARE_VERSION=v1.0.0 curl -fsSL https://raw.githubusercontent.com/nagare-agent/nagare/main/scripts/install/linux.sh | bash
```

#### macOS

```bash
curl -fsSL https://raw.githubusercontent.com/nagare-agent/nagare/main/scripts/install/macos.sh | bash
```

To install a specific release tag:

```bash
NAGARE_VERSION=v1.0.0 curl -fsSL https://raw.githubusercontent.com/nagare-agent/nagare/main/scripts/install/macos.sh | bash
```

#### Windows (`x86_64`)

Run in PowerShell:

```powershell
irm https://raw.githubusercontent.com/nagare-agent/nagare/main/scripts/install/windows.ps1 | iex
```

To install a specific release tag:

```powershell
$env:NAGARE_VERSION="v1.0.0"; irm https://raw.githubusercontent.com/nagare-agent/nagare/main/scripts/install/windows.ps1 | iex
```

<details>
<summary>Build from source (optional)</summary>

Building from source requires **Go 1.27+**, **Rust**, **Node.js / pnpm**, and the codegen tools `dix` and `go2ts` (`github.com/smtdfc/dix`, `github.com/smtdfc/go2ts`).

```bash
./scripts/build.sh
./scripts/install/linux.sh   # detects local ./dist and installs to ~/.local/bin
```

</details>

### 2. Start the core

```bash
nagare start    # starts nagare-core in the background (use `nagare stop` to stop)
# or run in foreground: nagare-core
```

By default, `nagare-core` listens on `127.0.0.1:9832` and stores state in `~/.nagare` (`0700`). Key environment variables:

| Variable | Default | Purpose |
| --- | --- | --- |
| `NAGARE_HOST` | `127.0.0.1` | Bind address |
| `NAGARE_PORT` | `9832` | HTTP listen port |
| `NAGARE_DATA_DIR` | `~/.nagare` | Local data, SQLite DB, and resources directory |
| `NAGARE_ALLOW_ORIGINS` | `*` | Comma-separated CORS allowed origins |
| `NAGARE_AGENT_POOL_SIZE` | `20` | Number of pooled agent workers |
| `NAGARE_ENABLE_TOOL_PROMOTION` | `false` | Set `true` to use legacy dynamic tool promotion instead of fixed tools + `execute_tool` |

### 3. Open the desktop app and sign in

```bash
nagare desktop
nagare auth token   # paste on the sign-in screen; valid 48h by default (--ttl, --user to customize)
```

The desktop app (Tauri-packaged web UI) expects the core at `http://localhost:9832`. To use the API directly, pass the token as a Bearer token.

---

## Creating Custom Tools & Plugins

Nagare is designed to be easily extensible. Plugins run as independent executables (`.nagare_plugin`) and connect to Nagare via local IPC:

```go
package main

import (
	"context"
	"fmt"

	"github.com/nagare-agent/nagare/v2/pkgs/plugin/sdk"
)

type BatteryArgs struct{}

func main() {
	ctx := context.Background()
	plugin := sdk.NewPlugin()

	plugin.Start(ctx, func() {
		tool := sdk.DefineTool[BatteryArgs, string](
			"get_battery_status",
			"Check the current battery level of the laptop",
			func(ctx *context.Context, args *BatteryArgs) (*string, error) {
				// Query OS battery status...
				status := "Battery is at 85%, discharging"
				return &status, nil
			},
			nil,
		)

		if err := plugin.RegisterPluginTool(ctx, tool); err != nil {
			fmt.Println("failed to register tool:", err)
		}
	})
}
```

Build your plugin with the CLI:

```bash
nagare plugin build
```

### Signing plugin archives

Generate an Ed25519 key pair once, then pass the private key to the build command:

```bash
openssl genpkey -algorithm ED25519 -out plugin-signing-key.pem
openssl pkey -in plugin-signing-key.pem -pubout -out plugin-signing-key.pub.pem

nagare plugin build --sign plugin-signing-key.pem
```

The signature is written next to the archive as `<package>.nagare_plugin.sig`. Keep both files together when installing from a local path.

When installing from the web UI or updating an existing plugin, the `.sig` upload field is optional: choose the signature file alongside the package and both are verified together. Without it, Nagare falls back to the `.sig` file next to the package, if any.

Nagare trusts any Ed25519 public key placed in the trusted plugin key folder:

```bash
mkdir -p ~/.nagare/trusted
cp plugin-signing-key.pub.pem ~/.nagare/trusted/publisher.pem
```

Alternatively, copy any number of public key files into that folder. Key files may contain a PKIX PEM public key or a raw base64/hex Ed25519 public key. A signed archive is accepted when it verifies against at least one trusted key. If the trusted folder is empty, the archive installs with an **unverified** warning; an archive without a `.sig` file installs with an **unsigned** warning.

The installed binary checksum is persisted and checked again before every start. A binary modified after installation is refused.

Plugins are started independently. If one plugin fails its checksum check or cannot launch, Nagare logs a warning, records the failure in that plugin's `last_status`, and keeps running the others. The plugin stays active so the next start retries it.

---

## License

Distributed under the **MIT License**. See [`LICENSE`](./LICENSE) for details.
