# Go Box

A lightweight macOS desktop app for spinning up and working in **cloud sandboxes on [Fly Sprites](https://fly.io/sprites/)** — with a built-in live terminal, one-shot command console, instant port previews, and zero-key OpenRouter setup for [Pi](https://github.com/badlogic/pi-mono).

![Go Box — live terminal and sandbox sidebar](./docs/terminal.png)

Every sandbox runs as a persistent, hardware-isolated Linux VM (*Sprite*) on Fly.io via the official Go SDK ([`sprites-go/v2`](https://github.com/superfly/sprites-go)). Built with [Wails v3](https://wails.io/), Go, React 19, Tailwind CSS v4, xterm.js, and SQLite.

## What it does

- **Built-in Terminal & Console:** switch between a full interactive **Terminal** (xterm.js over Sprites TTY WebSocket exec sessions with auto-fit resize) and a chat-style **Console** for quick one-shot commands — no external terminal required.
- **Create & manage cloud sandboxes:** provision Sprites with custom OCI images, vCPU / RAM / disk sizing, and optional keep-awake; search and filter by name or state (`running`, `warm`, `suspended`, `cold`, `error`, `deleting`), or delete behind a typed-ID confirmation.
- **Expose a port & preview:** point a sandbox's HTTP service at any internal port (optionally launching a command), make it public by default, and automatically open the live app in a resizable preview window.
- **Pi agent model management:** automatically configures `/home/sprite/.pi/agent/{models,settings}.json` through your organization's Fly Sprites **OpenRouter connector** (the sandbox never holds an API key — just enable the OpenRouter connection once in the Fly Sprites dashboard). Customize the models list and default model in Configuration, or inject updates into existing sandboxes on demand.
- **SSH handoff:** still want your native terminal? Open `Terminal.app` directly or copy the `ssh <name>--default--<org>@sprites.dev` command from the right-hand details drawer.
- **macOS Keychain token storage:** store your Sprites organization token in the macOS Keychain from the in-app Configuration view (or export `SPRITES_TOKEN` in your environment). Tokens are never written to SQLite.

## Quick start

### 1. Prerequisites

- **[Fly Sprites](https://docs.fly.io/sprites/) installed and logged in** via the official docs, with a Fly.io organization on **Sprites 2** and an organization token from `fly.io/dashboard/<org>/sprites/tokens`
- **Go 1.26+** and a C compiler (`clang`, required by `mattn/go-sqlite3`)
- **Wails v3 CLI** (`wails3` v3.1+)
- **Node.js** + `npm` / `pnpm`

### 2. Run in development

```sh
# Install Go dependencies
go mod tidy

# Install frontend dependencies
cd frontend && npm install && cd ..

# Launch with hot reload
wails3 dev
```

### 3. Build a production binary

```sh
wails3 build
```

Output is written to `bin/`.

### 4. Configure your token & OpenRouter connector

- **Sprites token:** Open the **Configuration** panel (gear icon in the top-right of the sidebar) and save your Sprites organization token to the macOS Keychain — or export `SPRITES_TOKEN` before launching from a terminal. (Packaged macOS `.app` launches don't inherit shell exports, so Keychain storage is recommended.)
- **Zero-config AI models in Pi:** To use AI models through Pi with zero API keys inside your sandboxes, enable the **OpenRouter** connection in your Fly Sprites dashboard (`Connectors`). Go Box automatically resolves your organization's OpenRouter connector gateway when provisioning or updating sandboxes.
- *(Optional)* **Native SSH handoff:** For `Open terminal`, ensure you have an SSH key (`~/.ssh/id_ed25519`, etc.) approved for your Fly organization.

## Architecture

```
main.go                     # Wails v3 app wiring, SQLite store, window setup
service_dashboard.go        # Background polling reconcile loop & Wails events
service_lifecycle.go        # Sandbox creation & deletion
service_exec.go             # One-shot exec & interactive TTY WebSocket proxy
service_port.go             # Port exposure & resizable preview window launcher
service_meta.go             # Keychain token & SSH handoff
pi_config.go                # Pi models.json / settings.json overrides & injection
service_types.go            # Shared frontend DTOs & event payloads
internal/
├── sprites/                # Adapter over github.com/superfly/sprites-go/v2
├── store/                  # SQLite cache & settings (WAL mode + embedded migrations)
├── keychain/               # macOS Keychain integration
└── terminal/               # macOS Terminal.app SSH launcher
frontend/                   # React 19, TypeScript, Tailwind CSS v4, shadcn/ui, xterm.js
```

## Status

Early initial release (`v0.1`) — focused on the core loop of creating Sprites, working inside them via the built-in terminal/console, previewing exposed ports, and configuring Pi models. Feedback and PRs welcome.
