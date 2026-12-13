-- Local registry of Upstash Box snapshots.
--
-- Snapshots are decoupled from live boxes: rows persist after their source
-- box is deleted, so the Snapshots tab can render instantly from SQLite and
-- stay complete even when the API refuses to list snapshots of dead boxes.
-- synced_at records when the row last matched a successful API refresh.

CREATE TABLE IF NOT EXISTS snapshots (
    id         TEXT PRIMARY KEY,
    box_id     TEXT NOT NULL DEFAULT '',
    name       TEXT NOT NULL DEFAULT '',
    size_bytes INTEGER NOT NULL DEFAULT 0,
    status     TEXT NOT NULL DEFAULT '',
    created_at INTEGER NOT NULL DEFAULT 0,
    synced_at  TEXT NOT NULL DEFAULT ''
);
