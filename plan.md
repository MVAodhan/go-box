# Go Box — Upstash Box Orchestrator Plan

A desktop app (Wails v3 + React/TS) for orchestrating **cloud sandboxes on Upstash Box**,
with **SQLite** (`mattn/go-sqlite3`) for app-side metadata, settings, and an operation
history. There are **no local sandboxes** — every sandbox is an isolated cloud container
managed via the Upstash Box API.

References:
- Upstash Box Quickstart: https://upstash.com/docs/box/overall/quickstart
- Upstash Box Basics: https://upstash.com/docs/box/overall/how-it-works
- Wails v3 first app: https://wails.io/quick-start/first-app/

---

## 1. Scope

**In scope (this project):**
- Orchestration GUI for **cloud Upstash Boxes**: list, inspect, create, pause, resume,
  and delete boxes (plus snapshots in a later milestone).
- Persist app-side metadata in SQLite: display name, notes, tags, pins, settings,
  operation history, and a last-known runtime state cache.
- Keep the UI in sync with Upstash Box via polling + Wails events.
- Interactive shell handoff: open SSH in the user's terminal
  (`ssh -i ~/.ssh/upstash_box <box-id>@us-east-1.box.upstash.com`) or copy the SSH command.

**Out of scope (explicitly deferred):**
- Local sandboxes or local host directory bind-mounts (Upstash Box is cloud-only;
  local workspace pickers do not apply).
- In-app interactive agent chat or embedded terminal panes.
- Automated test code — verification is manual and user-driven (see section 7).

**Source-of-truth split (core design rule):**
- **Upstash Box** owns **runtime truth** (box ID, name, status, runtime, size, agent,
  keep-alive, timestamps, runs/logs).
- **SQLite** owns **app truth** (display name, notes, tags, pins, settings, operation
  history) and a *cache* of runtime state. Never treat SQLite as authoritative for
  whether a box exists.
- Reconcile on every poll: boxes returned by Upstash are upserted (keyed by box `id`);
  DB rows no longer returned are marked `deleted`/`missing` (kept for history/notes,
  flagged in UI), not silently purged.
- **No secrets in SQLite.** `UPSTASH_BOX_API_KEY` (and any model provider keys) stay in
  environment variables or OS-level secret storage, never in the SQLite database.

---

## 2. Prerequisites

### Required to use the app
1. **Upstash account & Box API key:** create a key (`box_…`) in the Upstash Console
   per https://upstash.com/docs/box/overall/quickstart.
2. **Environment variable:** export `UPSTASH_BOX_API_KEY=box_…` before launching the app
   (never persisted in SQLite). Packaged macOS apps do not inherit shell exports: run the
   `.app`'s inner executable from an exporting terminal, or use
   `launchctl setenv UPSTASH_BOX_API_KEY 'box_…'` for session-wide visibility.
   Alternatively save the key once via Settings → Box API key (macOS keychain,
   `internal/keychain`); env vars take precedence over the stored value.
3. **SSH key for interactive terminals:** set up an SSH key pair and register the public
   key in the Upstash Console, saving the private key at **`~/.ssh/upstash_box`**.
   The app connects with:
   ```sh
   ssh -i ~/.ssh/upstash_box <box-id>@us-east-1.box.upstash.com
   ```

When `UPSTASH_BOX_API_KEY` is missing or invalid, the app surfaces a clear
"Environment not ready" banner with remediation instructions instead of failing silently.

### Required for working on the code

| Requirement | Notes |
| --- | --- |
| Go 1.26+ | Developed against Go 1.27 (darwin/arm64) |
| Wails v3 CLI (`wails3`) | Developed against v3.1.0; note bare `wails` may be v2 |
| `mattn/go-sqlite3` | Direct dependency in `go.mod` (already retained) |
| Node / npm | Frontend toolchain (Vite, React 18, TypeScript 5) |
| C compiler (clang) | `go-sqlite3` requires CGO |
| `sqlite3` CLI | Optional, for inspecting the app DB |

---

## 3. Upstash Box domain mapping

Key concepts from Upstash Box docs. Wire JSON was verified during M1a recon
against the `@upstash/box` SDK source; sanitized samples live in `docs/samples/`.
Notable corrections found during recon: auth uses the **`X-Box-Api-Key` header**
(not Bearer), and all timestamps are Unix seconds.

- **Box statuses:** `creating`, `idle`, `running`, `paused`, `error`, `deleted`.
  - Note: boxes auto-pause when idle (1h free / 6h paid) unless `keepAlive: true`.
  - `keepAlive` boxes do not support pause/resume.
- **Runtimes:** `node`, `python`, `golang`, `ruby`, `rust` (plus `-alpine` variants).
- **Sizes:** `small` (2 vCPU / 4 GB / 10 GB), `medium` (4 vCPU / 8 GB / 20 GB),
  `large` (8 vCPU / 16 GB / 30 GB).
- **Built-in agent harnesses:** `claude-code`, `codex`, `opencode`, `cursor`,
  `antigravity` (plus custom agents).
- **Core lifecycle verbs:**
  - `List` / `Get` / `GetByName` / `GetStatus`
  - `Create` (runtime, size, optional name, optional agent, optional `keepAlive`, optional `initCommand`)
  - `Pause` (maps to UI **Stop** / **Pause** action; disabled when `keepAlive` is true)
  - `Resume` (maps to UI **Start** / **Resume** action)
  - `Delete` (destructive; always behind typed-name confirmation in UI)
  - `Logs` / `ListRuns` (for detail inspection)
  - `Snapshot` / `FromSnapshot` (M4)
- **Terminal attach:** `ssh -i ~/.ssh/upstash_box <box-id>@us-east-1.box.upstash.com`
  (requires the user's SSH key at `~/.ssh/upstash_box`; copy command or open in
  macOS Terminal.app).

---

## 4. Code structure & human-reviewability guidelines

**Core goal:** every file and milestone must be small, modular, and easy for a human
reviewer to read top-to-bottom in a few minutes before accepting.

### Rules for any agent working in this repo
1. **Small, single-responsibility files (~80–200 lines target).** Never grow a
   monolithic `sandboxservice.go` or `App.tsx`. Split by domain concern as shown in the
   target layout below.
2. **One cohesive slice per milestone.** Finish and hand off one small milestone at a
   time — do not bundle unrelated refactors or future milestones together.
3. **Clear boundaries and explicit data flow.**
   - HTTP/API logic lives *only* in `internal/upstash/` (never in Wails service handlers).
   - SQL lives *only* in `internal/store/` (never in service handlers).
   - Wails service files (`service_*.go`) stay thin coordinators: validate input →
     call engine/store → emit event.
4. **Shallow, linear functions.** Validate early with guard clauses, avoid deeply nested
   closures, and give helper functions self-explanatory names.
5. **Concise boundary comments.** Document package purpose, exported types, and
   non-obvious constraints (like `keepAlive` disabling pause/resume); skip comments that
   restate the code.
6. **End every milestone with a Reviewer's Guide:**
   - **Files changed** (1-line purpose per file).
   - **How it flows** (3–5 bullet walkthrough of the runtime path).
   - **Manual verification checklist** (numbered steps to run and click).

### Architecture

```mermaid
graph TD
    UI[React UI frontend/src] -->|Wails bindings| SVC[SandboxService service_*.go]
    SVC --> STORE[internal/store SQLite WAL]
    SVC --> CLIENT[internal/upstash HTTP Client]
    CLIENT -->|HTTPS + X-Box-Api-Key header| API[Upstash Box API]
    SVC -->|poll + after mutations| CLIENT
    SVC -->|Events: sandboxes:changed / operation:updated| UI
    STORE --> DB[(~/.gobox.db)]
```

### Target repo layout

```
go-box/
├── main.go                      # app wiring, sqlite3 driver, service registration
├── service_types.go             # DTOs shared with frontend (DashboardState, SandboxView, …)
├── service_dashboard.go         # Dashboard, GetSandbox, polling reconcile loop, publish()
├── service_lifecycle.go         # Create, Pause, Resume, Delete, PrunePaused + async op helpers
├── service_meta.go              # UpdateSandboxMetadata, RecentOperations, Settings, SSH handoff
├── internal/
│   ├── upstash/                 # thin, isolated Upstash Box HTTP client
│   │   ├── client.go            # base URL, Bearer auth, timeouts, classified errors, Health()
│   │   ├── types.go             # wire structs matching Upstash Box API JSON
│   │   ├── list.go              # List, Get, GetStatus, Logs
│   │   └── lifecycle.go         # Create, Pause, Resume, Delete
│   ├── store/                   # SQLite persistence (mattn/go-sqlite3, WAL mode)
│   │   ├── db.go                # new DB path resolution, Open(), forward migration runner
│   │   ├── boxes.go             # Reconcile(), Records(), Record(), SetMetadata()
│   │   ├── operations.go        # StartOperation(), FinishOperation(), RecentOperations()
│   │   ├── settings.go          # Setting(), SetSetting()
│   │   └── migrations/
│   │       └── 0001_init.sql    # boxes, operations, settings tables
│   └── terminal/                # macOS Terminal.app SSH launcher (added in M2)
│       └── terminal.go
├── frontend/
│   ├── src/
│   │   ├── App.tsx              # top-level state, event subscriptions, layout shell
│   │   ├── styles.css           # app styles (imported from main.tsx)
│   │   └── components/          # extracted incrementally as UI is adapted to Upstash Box
│   │       ├── SandboxTable.tsx
│   │       ├── DetailPanel.tsx
│   │       ├── CreateModal.tsx
│   │       ├── ActivityTab.tsx
│   │       └── ConfirmModals.tsx
│   └── bindings/                # generated by wails3 — never hand-edit
├── docs/samples/                # captured Upstash Box API JSON samples (reference only)
├── plan.md                      # this file
└── README.md
```

### New SQLite database location & env vars
- The previous DB (`~/Library/Application Support/go-sbx/go-sbx.db`) has been deleted.
- The new DB lives in the user's home directory at **`~/.gobox.db`**
  (`filepath.Join(home, ".gobox.db")` via `os.UserHomeDir()`).
- App-specific environment variables use the **`GO_BOX_`** prefix (renamed from
  `GO_SBX_`): override the DB path with **`GO_BOX_DB`** for development/testing.
- Schema uses `id TEXT PRIMARY KEY` (Upstash Box ID) alongside `name TEXT` so renamed or
  unnamed boxes reconcile cleanly.

---

## 5. Milestones

Each milestone is intentionally small so a human reviewer can inspect the diff comfortably.

### M0 — Strip Docker SBX & reset baseline ✅
- [x] Delete `internal/sbx/`, `internal/store/`, `internal/terminal/`, `docs/samples/`.
- [x] Delete old SQLite DB (`~/Library/Application Support/go-sbx/go-sbx.db`).
- [x] Retain React UI (`frontend/`) and `github.com/mattn/go-sqlite3` driver in `go.mod`.
- [x] Stub `SandboxService` so the Go backend compiles cleanly.
- [x] Update `plan.md` and `README.md` for Upstash Box + modular reviewable architecture.

### M1a — API recon + `internal/upstash` read-only client ✅
- [x] **Recon first:** verify the Upstash Box REST API base URL, auth header format,
      exact JSON response shapes (via Upstash Box docs / `@upstash/box` or a real API
      call with the user's `UPSTASH_BOX_API_KEY`); save sanitized sample JSON to
      `docs/samples/`.
      - Done via SDK source inspection (base `https://us-east-1.box.upstash.com`,
        `X-Box-Api-Key` header, `GET /v2/box[?label=]`, `GET /v2/box/{id}`,
        `GET /v2/box/{id}/status`, `GET /v2/box/{id}/logs`, `{"error": …}` bodies).
        Samples are shape-accurate but synthetic; capture live JSON per
        `docs/samples/README.md` when convenient.
- [x] Implement `internal/upstash/client.go`, `types.go`, and `list.go` (`Health`,
      `List`, `Get`, `GetStatus`). (+ `Logs`; errors split into `errors.go` to keep
      files single-responsibility.)
- [x] Classified error types (`missing-api-key`, `unauthorized`, `not-found`,
      `rate-limited`, `timeout`, `api-error`) so the UI shows actionable messages.
- **Exit:** small, self-contained package with zero UI or DB changes yet; reviewer can
  read all of `internal/upstash/` in one sitting.

### M1b — New SQLite store (`internal/store`) ✅
- [x] Implement `internal/store/db.go` (defaulting to `~/.gobox.db`, overridable via
      `GO_BOX_DB`), `boxes.go`, `operations.go`, `settings.go`, and
      `migrations/0001_init.sql`.
- [x] WAL mode, single writer, forward-only migrations, `Reconcile` marking absent boxes
      as `missing`/`deleted`.
      - Design notes: rows carry **both** `missing` (absent from latest poll) and
        `deleted` (removed through the app) flags; reconcile never touches `deleted`
        rows. `Reconcile` takes `[]upstash.Box` directly (store→upstash dependency)
        to avoid a duplicate struct + mapper. Package came in at ~420 Go lines
        (vs the ~250 estimate); every file stays within the 80–200 line guideline.
- **Exit:** clean, self-contained persistence package (~250 lines total across 4 small
  files) ready to be wired into the service.

### M1c — Wire read-only dashboard & split `SandboxService`
- [x] Split `sandboxservice.go` into `service_types.go`, `service_dashboard.go`,
      `service_lifecycle.go` (stubs), and `service_meta.go`.
- [x] Wire `main.go` → `store.New(dbPath)` + `upstash.NewClient(...)` + reconcile loop.
      - Design notes: health is derived from the poll's own `List` result (one
        request instead of a separate `Health()` probe); on API failure the cached
        rows stay visible and the classified error drives the banner; rows are keyed
        by box ID (names may be empty); lifecycle/terminal/prune UI removed until M2;
        `RecentOperations` reads the store (empty until M2 records ops).
- [x] Regenerate bindings (`wails3 dev`/`build`) and verify the UI displays real cloud
      boxes, statuses (`creating`/`idle`/`running`/`paused`/`error`), and the health
      banner when `UPSTASH_BOX_API_KEY` is missing/invalid. ✅ verified by user 2026-12-14.
- **Exit:** read-only cloud dashboard works end-to-end against real Upstash Boxes.

### M2 — Lifecycle operations & SSH terminal handoff ✅
- [x] Add `internal/upstash/lifecycle.go` (`Create`, `Pause`, `Resume`, `Delete`).
      - Wire format verified against the SDK: create body flattens agent config
        into `agent` (harness) + `model`; `keep_alive` sent only when true; pause/
        resume/delete take no body. `do()` gained an optional JSON-body parameter.
- [x] Implement `service_lifecycle.go` with async goroutines, `operations` logging, and
      `operation:updated` events.
      - Each op: `StartOperation` → event → goroutine calls API → `FinishOperation`
        → event + immediate reconcile/publish. Delete also calls the new
        `store.MarkDeleted` so app-deleted rows stay flagged `deleted` (kept for
        history) instead of being marked `missing`. Pause guards keep-alive boxes.
- [x] Adapt the UI's Create modal for Upstash Box (name, runtime, size, optional agent
      harness, `keepAlive` toggle — removing local workspace mount controls) and split
      `frontend/src/App.tsx` into focused components under `frontend/src/components/`.
      - Components: `ui.ts`, `CreateModal.tsx`, `SandboxTable.tsx`, `DetailPanel.tsx`,
        `ActivityTab.tsx`, `ConfirmModals.tsx`; App.tsx is now a thin coordinator.
        Detail panel restores Pause/Resume/Delete/Open terminal/Copy SSH actions;
        delete requires typing the box label exactly.
- [x] Add `internal/terminal/terminal.go` to open
      `ssh -i ~/.ssh/upstash_box <box-id>@us-east-1.box.upstash.com` in Terminal.app and
      wire "Copy SSH command"; surface a remediation hint when `~/.ssh/upstash_box` is
      missing.
      - Host derived from the configured API endpoint; `SSHInfo(id)` returns the
        command + key-missing hint; `OpenTerminal(id)` shells out via osascript.
- **Exit:** full create → pause → resume → delete loop works from the GUI against live
  Upstash Boxes, with typed-name confirmation on delete. ✅ verified by user 2026-12-14;
  confirmation later refined to require entering the box ID (see standing conventions).

### M3 — Metadata, filtering & settings
- [x] Wire `UpdateSandboxMetadata` (display name, notes, tags, pin) and `RecentOperations`.
      - `RecentOperations` was already store-backed since M2; `UpdateSandboxMetadata`
        now calls `store.SetMetadata` and republishes the dashboard so pins/names
        surface immediately.
- [x] Wire Settings modal (poll interval, default runtime/size — no local workspace dir,
      and never storing API keys in SQLite).
      - New `AppSettings` DTO + `Settings()`/`SaveSettings()` backed by the settings
        table; poll interval applied live via an atomic field read by the poll loop
        (bounds 2–300s); defaults pre-fill the create dialog; local workspace stubs
        (`StartDirInfo`/`SetStartDir`/`PickDirectory`/`CreateWorkspaceDir`/`Agents`)
        removed from the service surface.
- [ ] Verify search, status/agent/runtime filters, removed-box toggle, and per-box
      activity filtering. **(user action — pending; runtime filter dropdown added)**
- **Exit:** metadata and settings persist across restarts in the new SQLite DB.

### M4 — Upstash-native power tools & polish
- [x] Snapshots: take snapshot of a box, list snapshots, create box from snapshot.
      - `internal/upstash/snapshots.go` (create/list/delete + bounded readiness
        polls mirroring the SDK); service ops log to the operations table;
        create dialog gains a "From snapshot" source mode (golden-image flow).
- [x] Box logs & run history viewer in the detail panel.
      - `service_observability.go` + `ObservabilitySection.tsx` collapsible panels,
        refreshed on operation events via a tick counter.
- [ ] Packaging (`wails3 build`, macOS `.app` polish) and edge-case walkthrough.
      **(user action)** — `build/config.yml` metadata refreshed (Upstash wording,
      version 0.1.0); run `wails3 task package` and walk the M4 checklist.

### M5 — Migrate the engine from Upstash Box to Fly Sprites ✅ (2026-12-21)
- [x] Replace `internal/upstash/` with `internal/sprites/`, a thin adapter over the
      official Go SDK `github.com/superfly/sprites-go/v2` (Sprites 2). The SDK's wire
      types stay inside the package; the service layer sees app-facing
      `Sprite`/`Checkpoint`/`LogEntry` types and classified errors.
      - Domain mapping: box ID → sprite **name** (the API identity, and the store key);
        `creating/idle/running/paused/error/deleted` → `running/warm/suspended/cold/
        error/deleting`; Pause/Resume → Stop/Start (NDJSON streams, drained to
        completion); keepAlive → `auto_idle: false` ("keep awake"); Snapshots →
        **checkpoints**; create-from-snapshot → **fork**; logs → bounded non-following
        log stream.
      - Dropped (no Sprites equivalent): agent harnesses/models, the runs viewer, and
        the keep-alive pause guard. Sprites use connectors/exec for agent work instead.
- [x] Store migration `0003_sprites.sql`: drop `runtime/size/agent/keep_alive`, add
      `image/cpus/ram_gb/disk_gb/url`. Old Upstash rows keep their metadata and are
      marked `missing` by the first reconcile against the Sprites API.
- [x] Rewire the service layer (`service_*.go`), `main.go`, `internal/keychain`
      (account `sprites_token`), and `internal/terminal` (SSH via
      `<name>--default--<org>@sprites.dev` using the user's own key; org slug cached
      from the API).
- [x] Adapt the frontend: sprite status badges, create modal (name/image/vCPU/RAM/disk/
      keep-awake, fork-from-checkpoint mode), settings (default vCPU/RAM/disk + token
      keychain), delete confirmation types the sprite **name**, logs-only observability.
- [ ] **User verification:** run `go mod tidy` then `wails3 dev`; regenerate bindings and
      confirm the dashboard, create, and SSH handoff against a live Sprites 2 organization.
      (Superseded by the M6 trim below.)

### M6 — Trim to a minimal create + SSH-terminal app ✅ (2026-12-21)
- [x] Reduced the feature set to **create a sandbox** and **open it in a terminal over
      SSH**, per the user's request to keep the core flow small and reviewable.
- [x] Removed: snapshots/checkpoints (service + store + UI), logs/observability,
      start/stop/delete lifecycle, metadata editing, activity/operation history, and the
      settings modal's poll-interval + resource defaults (Settings now manages only the
      Sprites token keychain).
- [x] Trimmed `internal/sprites/` to List/Get/Create; trimmed `internal/store/` to
      `db.go` + `boxes.go` (Reconcile/Records/Record); removed the operations/settings/
      snapshots store files and the observability/snapshots service files.
- [x] The SQLite schema (migrations 0001–0003) is unchanged — the operations/settings/
      snapshots tables and the boxes metadata columns remain, so re-adding features is
      mostly service/UI work.
- [ ] **User verification:** run `go mod tidy` then `wails3 dev`; confirm the dashboard
      lists sprites, create works, and Open terminal / Copy SSH command work against a
      live Sprites 2 organization.

---

## 6. Current state & handoff (updated 2026-12-13)

**Done:** M0 — Docker SBX, old store, terminal launcher, sample JSONs, and old DB
(`~/Library/Application Support/go-sbx/go-sbx.db`) are deleted. `main.go` retains
`_ "github.com/mattn/go-sqlite3"`, `sandboxservice.go` is stubbed, and the React UI in
`frontend/` is intact.

**Done:** M1a — `internal/upstash/` read-only client (`client.go`, `types.go`,
`list.go`, `errors.go`) with classified errors; sanitized wire samples in
`docs/samples/`. Not yet wired into any service or UI (by design).

**Done:** M1b — `internal/store/` SQLite persistence (`db.go`, `boxes.go`,
`operations.go`, `settings.go`, `migrations/0001_init.sql`): WAL + single writer,
embedded forward-only migrations, `Reconcile`/`Records`/`Record`/`SetMetadata`,
operation logging, key-value settings. Not yet wired into any service (by design).

**Done:** M1c + M2 — read-only dashboard wired end-to-end (reconcile loop, health
banner, id-keyed table, detail panel) and lifecycle ops complete (`internal/upstash/
lifecycle.go`, async `service_lifecycle.go` with operation logging, `store.MarkDeleted`,
SSH handoff via `internal/terminal/terminal.go`, Upstash create modal, App.tsx split
into `frontend/src/components/`). Both verified by the user against live boxes.
Delete confirmation refined 2026-12-14: users must enter the box ID (Copy ID button
copies exactly that string).

**Done:** M3 — metadata editing wired to `store.SetMetadata`; real Settings modal
(poll interval 2–300s applied live, default runtime/size pre-filling the create
dialog) persisted in the settings table; runtime filter dropdown added; local
workspace stubs removed. Verified by the user 2026-12-14.

**Code complete, awaiting user verification:** M4 — snapshots (take/list/delete +
create-from-snapshot golden-image flow), logs & runs viewer in the detail panel,
packaging metadata refreshed. In-app agent-run integration deliberately deferred
(orchestrator-first product decision, 2026-12-14).

**API recon findings (verified against `@upstash/box` SDK source, 2026-12-13):**
- Base URL `https://us-east-1.box.upstash.com`; auth header `X-Box-Api-Key`
  (**not** Bearer); overrides via `UPSTASH_BOX_BASE_URL` / `UPSTASH_BOX_API_KEY`.
- `GET /v2/box` → bare `BoxData[]` (optional `?label=`); `GET /v2/box/{id}` →
  `BoxData`; `GET /v2/box/{id}/status` → `{"status": …}`;
  `GET /v2/box/{id}/logs?offset=&limit=` → `{"logs": […]}`.
- Errors: `{"error": "…"}` bodies; timestamps are Unix seconds; no dedicated
  health endpoint (the client probes with an authenticated list call).

**Post-M4 polish (2026-12-14):** Snapshots tab alongside Sandboxes & Activity —
global snapshot table (name/source box/status/size/created) with a source-box
filter dropdown, detail card, "Create box…" (pre-selects the create modal in
snapshot mode), two-click delete, and a live count label like the other tabs.
Backed by a local SQLite snapshot registry (migration 0002): `ListSnapshots`
reads the registry instantly (no API wait), `RefreshSnapshots` merges API
aggregates into it and emits `snapshots:changed`; registry rows survive
source-box deletion, and source names resolve via a LEFT JOIN on the boxes
cache.

### Next agent: pick up here
All planned milestones (M0–M6) are implemented. M5 swapped the engine from Upstash Box
to Fly Sprites; M6 trimmed the app to a minimal **create + SSH-terminal** flow. The user
verifies M6 (run `go mod tidy`, then `wails3 dev`) and runs `wails3 task package` for the
macOS `.app`. Candidate follow-ups if requested (re-add the trimmed features):
1. **Start/stop + delete** lifecycle (the SDK exposes Start/Stop/Suspend/Delete; only
   Create is wired today). Delete should return behind typed-name confirmation.
2. **Snapshots/checkpoints** (the SDK's Checkpoints service + Fork) and the local
   registry — the `snapshots` table and migration 0002 are still in place.
3. **Logs** viewer (the SDK's `Sprites.Logs` stream).
4. **Metadata + activity** (the `boxes` metadata columns and `operations` table remain).
5. **In-app agent runs (stretch goal):** see section 9. Sprites have no built-in
   agent-run API like Upstash did; an equivalent would drive `Sprites.Exec` or
   connectors instead. Deliberately deferred.
6. Delete the stale `docs/samples/` Upstash JSON samples and `notes.md` (Upstash
   agent-env research) once the user confirms they are no longer wanted.

### Standing conventions (follow these)
- **Never run `go build` or `wails3 build` as the agent:** always ask the user to run
  the dev server (`wails3 dev`) to compile, regenerate bindings, and verify changes.
- **No automated tests;** every milestone ends with a Reviewer's Guide and a numbered
  manual verification checklist (section 7).
- **Cloud-only:** no local sandboxes, no local workspace bind-mounts.
- **Fly Sprites owns runtime truth;** SQLite (`~/.gobox.db`, override `GO_BOX_DB`) owns
  app metadata + cache; **no secrets in SQLite**.
- **Environment variables:** app-specific env vars use the `GO_BOX_` prefix (not
  `GO_SBX_*`). The Sprites token uses `SPRITES_TOKEN` (SDK convention).
- **Wails slice bindings:** Go slices bind as `T[] | null` in TypeScript — always
  coalesce (`list ?? []`) before passing into state setters.
- **Sprites identity:** a sprite's **name** is its identity, hostname, and the store key;
  every API endpoint takes the name, not the UUID. Names start with a letter or digit,
  allow letters/digits/`_`/`.`/`-`, max 64 bytes, no `--`.
- **Human-reviewable code:** small files (~80–200 lines), shallow functions, single
  responsibility per file (section 4).
- **Destructive actions** (`Delete`) require explicit confirmation in a modal:
  the user must enter the box's **ID** (a Copy ID button copies exactly that
  string), so they consciously acknowledge which sandbox will be deleted.
  (Refined 2026-12-14: typed confirmation kept, target changed from display
  name to box ID + copy affordance.)
- **Frontend styles** live in `frontend/src/styles.css`, imported from `main.tsx`.
- **Bindings** regenerate when the user runs `wails3 dev`; never hand-edit
  `frontend/bindings/`.

---

## 7. Verification — manual, user-driven (no automated tests)

**No test code is written in this project, and agents must never run `go build` or
`wails3 build` themselves.** Instead, always ask the user to run the dev server
(`wails3 dev`) to compile, regenerate bindings, and verify behavior. At the end of each
milestone, the agent hands the user:
1. A brief **Reviewer's Guide** (files changed + high-level flow).
2. A short **numbered manual checklist** starting with running `wails3 dev` (what to
   click, what to expect, and why).

---

## 8. Risks & mitigations

| Risk | Mitigation |
| --- | --- |
| Upstash Box HTTP API wire shapes undocumented or evolving | Recon first in M1a; capture real JSON samples to `docs/samples/`; tolerate unknown fields |
| Missing/invalid `UPSTASH_BOX_API_KEY` or network offline | `Health()` probe + persistent UI banner with remediation hints; per-request context timeouts |
| Accidental active compute / storage charges | Show box status (`running`/`idle`/`paused`) and `keepAlive` clearly; make Pause prominent; never auto-create boxes |
| `Delete` is irreversible | Typed-name confirmation dialog; remind user to snapshot first once M4 lands |
| Secrets leaking into SQLite or logs | Never write `UPSTASH_BOX_API_KEY` or model API keys to SQLite; redact auth headers in error messages |
| Large unreadable diffs | Enforce small milestones (M1a/M1b/M1c) and small single-purpose files (section 4) |
| CGO (`go-sqlite3`) cross-compilation | macOS-first; single writer through one store instance with WAL mode |

---

## 9. Stretch goal — in-app agent runs (deferred; optional)

**Status:** deliberately deferred (product decision 2026-12-14). go-sbx is an
orchestrator first, and the Upstash Console already ships a polished agent UI.
Build this only if real usage shows demand for agent output inside the app.
It may never be done — that is an acceptable outcome.

**Goal:** a thin "agent runs" panel per box that drives the Box API's run
endpoints directly and streams results into the UI, reusing the existing
operations logging + Wails event plumbing. Not a terminal replica, not a full
console clone.

**Verified wire facts** (from `@upstash/box` SDK source recon, 2026-12-13/14 —
do not re-recon unless the SDK changelog says otherwise):
- `POST /v2/box/{id}/run` — non-streaming; body `{prompt, folder?, json_schema?,
  agent_options?, webhook?}`; webhook mode returns `{status, run_id}` immediately.
- `POST /v2/box/{id}/run/stream` — SSE (`text/event-stream`); same request shape
  minus webhook. Event types seen in the SDK parser: `run_start` (`run_id`),
  `text` (`text`), `tool` (`toolCallId`, `name`, `input`), `tool_result`,
  `done` (`input_tokens`, `output_tokens`, `cached_input_tokens`,
  `total_cost_usd`, optional `output`), `stats` (`cpu_ns`, `memory_peak_bytes`),
  `error` (`error`), plus unknown-event passthrough.
- `POST /v2/box/{id}/runs/{runId}/cancel` — cancel a running run.
- `GET /v2/box/{id}/runs` — run history; already surfaced read-only in the
  detail panel via `GetBoxRuns`.
- Auth identical to everything else (`X-Box-Api-Key`); errors use `{"error": …}`.

**Implementation sketch for a future agent:**
1. `internal/upstash/runs.go`: SSE reader over `resp.Body` (bufio.Scanner parsing
   `event:`/`data:` lines like the SDK does); expose
   `RunStream(ctx, id, prompt, onEvent func(RunEvent)) error` and
   `CancelRun(ctx, id, runID)`. Keep HTTP confined to this package.
2. Service: start a run as an async operation (existing begin/finishOperation
   pattern); forward chunks over a new registered event (e.g.
   `application.RegisterEvent[RunChunk]("run:chunk")`) keyed by run/box id;
   persist final status/cost into the operations row.
3. UI: small `AgentRunPanel.tsx` under the detail panel — prompt box, live chunk
   log, cancel button, cost summary on `done`. Reuse badge/feed styles.
4. Guardrails: never store provider keys in SQLite or logs; show cost clearly
   (runs bill against the saved provider key); cancellation must abort the HTTP
   stream, not just the UI.

**Triggers to start:** users repeatedly asking for agent output inside go-sbx,
or the console Agent tab proving insufficient for their workflow.
