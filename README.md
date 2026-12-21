# Go Box

A desktop app for orchestrating **cloud sandboxes on [Fly Sprites](https://fly.io/sprites/)**
— built with [Wails v3](https://wails.io/) (Go backend + React/TypeScript frontend) and
SQLite (`mattn/go-sqlite3`) for the app-side cache.

There are **no local sandboxes**: every sandbox runs as a persistent, hardware-isolated
Linux VM (a *Sprite*) on Fly.io, controlled through the official Go SDK
[`github.com/superfly/sprites-go/v2`](https://github.com/superfly/sprites-go).

> **Status:** deliberately minimal — the app currently lets you **create a sandbox**,
> **open it in a terminal over SSH**, **delete a sandbox** (behind a typed-ID
> confirmation), and **expose a port** so the box's URL serves an app running inside
> it. Snapshots/checkpoints, logs, start/stop, metadata, and
> activity history were trimmed back so the core flow stays small and reviewable;
> they can be re-added incrementally. The SQLite schema (migrations 0001–0003) still
> carries tables for those features, so re-wiring them later is mostly service/UI work.
> See [plan.md](plan.md).

## Features

- **Dashboard:** live list of cloud boxes (status badges: `running`, `warm`, `suspended`,
  `cold`, `error`, `deleting`, plus image, size, and last seen), name search, a state
  filter, and a removed-boxes toggle.
- **Create:** provision a box (name, optional OCI image, vCPU/RAM/disk, keep-awake).
  Sprites sleep when idle and wake on the next request; `keep awake` disables idle
  sleeping.
- **Delete:** destroy a box and its filesystem from the detail panel, behind a
  typed-ID confirmation so the irreversible deletion is deliberate.
- **SSH handoff:** open a Terminal window connected via
  `ssh <name>--default--<org>@sprites.dev` (your own SSH key) or copy the SSH command.
- **App URL:** when a box serves an app, its public URL — which Sprites proxies to
  the box's HTTP service — is shown in the detail panel with a copy button, so you
  can open it in your own browser.
- **Expose a port:** point the box's URL at a port inside the box so it serves the app
  running there. Leave the command blank to route to a server that's already running,
  or give one and Sprites runs and supervises it.
- **Environment health:** startup probe reports a missing or invalid `SPRITES_TOKEN`
  with remediation hints instead of failing silently.

## Prerequisites

### Using the app
1. Create a **Sprites organization token** in the Fly.io dashboard at
   `fly.io/dashboard/<org>/sprites/tokens` (your organization must be on Sprites 2).
2. Export `SPRITES_TOKEN=…` in your environment. Tokens are never stored in SQLite.
   **Packaged macOS apps do not inherit shell exports** — GUI launches receive their
   environment from launchd, so a Finder/Dock launch sees no token and shows the
   "Environment not ready" banner. Either run the executable inside the `.app` bundle
   from a terminal that has the variable exported, or make it session-wide with
   `launchctl setenv SPRITES_TOKEN '…'` (clear later with `launchctl unsetenv`).
   Alternatively, **store the token once via Settings → Sprites token** (saved in the
   macOS keychain; packaged apps read it at startup however they are launched). The
   environment variable still takes precedence when set.
3. **Set up an SSH key** for interactive terminal access: Sprites SSH uses your own key
   (`~/.ssh/id_ed25519` etc.). The first connection with a new key prints a code and URL
   to approve it for your organization. The app connects with:
   ```sh
   ssh <name>--default--<org>@sprites.dev
   ```

### Development prerequisites

| Requirement | Notes |
| --- | --- |
| Go 1.26+ | Developed against Go 1.27 (darwin/arm64) |
| Wails v3 CLI (`wails3`) | Developed against v3.1.0; note the bare `wails` command may be v2 |
| Node + npm | Frontend toolchain (Vite, TypeScript, React) |
| C compiler (clang) | `mattn/go-sqlite3` requires CGO |

## Getting started

```sh
# Fetch the Sprites SDK and sync dependencies (first time / after go.mod changes)
go mod tidy

# Development (hot reload)
wails3 dev

# Production build → bin/
wails3 build
```

## Project layout

```
main.go                  # app wiring, sqlite3 driver, service registration
service_types.go         # DTOs shared with frontend (DashboardState, SandboxView, …)
service_dashboard.go     # Dashboard, polling reconcile loop, publish()
service_lifecycle.go     # Create + name/resource validation
service_meta.go          # SSH handoff + Sprites token keychain
internal/
├── sprites/             # thin adapter over the Sprites Go SDK (SDK v2)
│   ├── client.go        # config, token resolution, org-slug cache
│   ├── types.go         # app-facing Sprite type
│   ├── list.go          # List, Get
│   ├── lifecycle.go     # Create
│   └── errors.go        # classified errors (missing-token, unauthorized, …)
├── store/               # SQLite persistence (mattn/go-sqlite3, WAL mode)
│   ├── db.go            # DB path resolution, Open(), forward migration runner
│   ├── boxes.go         # Reconcile(), Records(), Record()
│   └── migrations/      # 0001 init, 0002 snapshots, 0003 sprites
├── keychain/            # macOS keychain for the Sprites token
└── terminal/            # macOS Terminal.app SSH launcher
frontend/                # React 18 + TypeScript UI
docs/samples/            # (stale) captured Upstash Box API JSON samples
plan.md                  # roadmap, target layout, and reviewer guidelines
README.md
```

## Verification & code review

This project uses **manual, user-driven verification — no automated tests**. Code is
intentionally decomposed into small, single-responsibility files so a human reviewer can
easily read and verify each change before accepting it. See `plan.md` sections 4 and 7.
