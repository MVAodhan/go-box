-- Initial schema for go-box persistence.
--
-- Source-of-truth split: Upstash Box owns runtime truth; this database caches
-- the last-known runtime state and owns app-side metadata only. No secrets
-- (API keys) are ever stored here.
--
-- Timestamp conventions:
--   api_created_at / api_updated_at / last_activity_at — Unix seconds, as
--     reported by the Upstash Box API.
--   first_seen_at / last_seen_at / started_at / finished_at / applied_at —
--     RFC3339 strings written by the app.

CREATE TABLE IF NOT EXISTS boxes (
    id               TEXT PRIMARY KEY, -- Upstash Box ID
    name             TEXT NOT NULL DEFAULT '',
    -- cached runtime state (refreshed on every reconcile)
    status           TEXT NOT NULL DEFAULT '',
    runtime          TEXT NOT NULL DEFAULT '',
    size             TEXT NOT NULL DEFAULT '',
    agent            TEXT NOT NULL DEFAULT '',
    keep_alive       INTEGER NOT NULL DEFAULT 0,
    api_created_at   INTEGER NOT NULL DEFAULT 0,
    api_updated_at   INTEGER NOT NULL DEFAULT 0,
    last_activity_at INTEGER NOT NULL DEFAULT 0,
    -- app-owned metadata (never overwritten by reconcile)
    display_name     TEXT NOT NULL DEFAULT '',
    notes            TEXT NOT NULL DEFAULT '',
    tags             TEXT NOT NULL DEFAULT '',
    pinned           INTEGER NOT NULL DEFAULT 0,
    -- lifecycle flags: missing = absent from latest poll; deleted = removed
    -- through the app. Both rows are kept for history/notes, never purged.
    missing          INTEGER NOT NULL DEFAULT 0,
    deleted          INTEGER NOT NULL DEFAULT 0,
    first_seen_at    TEXT NOT NULL DEFAULT '',
    last_seen_at     TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_boxes_missing ON boxes(missing);

CREATE TABLE IF NOT EXISTS operations (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    box_id      TEXT NOT NULL DEFAULT '',
    box_name    TEXT NOT NULL DEFAULT '',
    op          TEXT NOT NULL,
    status      TEXT NOT NULL DEFAULT 'running', -- running | success | error
    detail      TEXT NOT NULL DEFAULT '',
    started_at  TEXT NOT NULL,
    finished_at TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_operations_box ON operations(box_id);

CREATE TABLE IF NOT EXISTS settings (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);
