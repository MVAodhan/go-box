# Go Box

A desktop app for orchestrating **cloud sandboxes on [Upstash Box](https://upstash.com/docs/box/overall/quickstart)**
— built with [Wails v3](https://wails.io/) (Go backend + React/TypeScript frontend) and
SQLite (`mattn/go-sqlite3`) for app-side metadata, settings, and operation history.

There are **no local sandboxes**: every sandbox runs as an isolated cloud container on
Upstash Box.

> **Status:** Docker Sandboxes (`sbx`) and the old local SQLite database have been
> removed. The React UI and `mattn/go-sqlite3` driver are preserved, and backend
> operations are currently stubbed while the Upstash Box engine and new SQLite store
> are built incrementally. See [plan.md](plan.md) for the milestone roadmap and
> code-review guidelines.

## Planned features (Upstash Box)

- **Dashboard:** live list of cloud boxes (status badges: `creating`, `idle`, `running`,
  `paused`, `error`, plus runtime, size, and last seen), free-text search, filters, and
  a removed-boxes toggle.
- **Lifecycle:** create cloud boxes (runtime, size, optional agent harness, keep-alive),
  pause, resume, and delete behind typed-name confirmation.
- **SSH handoff:** open a Terminal window connected via
  `ssh -i ~/.ssh/upstash_box <box-id>@us-east-1.box.upstash.com` or copy the SSH command.
- **Metadata & activity:** per-box display name, notes, tags, pin, and operation history
  persisted in SQLite (`~/.gobox.db`, overridable via `GO_BOX_DB`).
- **Environment health:** startup probe reports a missing or invalid
  `UPSTASH_BOX_API_KEY` with remediation hints instead of failing silently.

## Prerequisites

### Using the app (once M1 is wired)
1. Create an **Upstash Box API key** (`box_…`) in the Upstash Console following the
   [Upstash Box Quickstart](https://upstash.com/docs/box/overall/quickstart).
2. Export `UPSTASH_BOX_API_KEY=box_…` in your environment. API keys are never stored in
   SQLite. **Packaged macOS apps do not inherit shell exports** — GUI launches receive
   their environment from launchd, so a Finder/Dock launch sees no key and shows the
   "Environment not ready" banner. Either run the executable inside the `.app` bundle
   from a terminal that has the variable exported, or make it session-wide with
   `launchctl setenv UPSTASH_BOX_API_KEY 'box_…'` (clear later with `launchctl unsetenv`).
   Alternatively, **store the key once via Settings → Box API key** (saved in the macOS
   keychain; packaged apps read it at startup however they are launched). The environment
   variable still takes precedence when set.
3. **Set up an SSH key** for interactive terminal access: register your public key in the
   Upstash Console and save the private key at `~/.ssh/upstash_box`. The app connects with:
   ```sh
   ssh -i ~/.ssh/upstash_box <box-id>@us-east-1.box.upstash.com
   ```
4. *(Optional)* Set `GO_BOX_DB` to override the default SQLite database location
   (`~/.gobox.db`). App-specific environment variables use the `GO_BOX_*` prefix.

### Development prerequisites

| Requirement | Notes |
| --- | --- |
| Go 1.26+ | Developed against Go 1.27 (darwin/arm64) |
| Wails v3 CLI (`wails3`) | Developed against v3.1.0; note the bare `wails` command may be v2 |
| Node + npm | Frontend toolchain (Vite, TypeScript, React) |
| C compiler (clang) | `mattn/go-sqlite3` requires CGO |

## Getting started

```sh
# Development (hot reload)
wails3 dev

# Production build → bin/
wails3 build
```

## Project layout

Current baseline (M0 complete; `internal/upstash` and `internal/store` land in M1a/M1b):

```
main.go                  # app wiring, sqlite3 driver, service registration
sandboxservice.go        # Wails-bound service (stubbed; splits into service_*.go in M1c)
frontend/                # React 18 + TypeScript UI (preserved)
build/, Taskfile.yml     # wails3 build machinery
plan.md                  # Upstash Box roadmap, target layout, and reviewer guidelines
```

## Verification & code review

This project uses **manual, user-driven verification — no automated tests**. Code is
intentionally decomposed into small, single-responsibility files and incremental
milestones so a human reviewer can easily read and verify each change before accepting
it. See `plan.md` sections 4 and 7.
