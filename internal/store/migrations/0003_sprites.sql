-- Migrate the boxes cache from Upstash Box to Fly Sprites.
--
-- The Upstash runtime columns (runtime/size/agent/keep_alive) are replaced by
-- sprite config columns (image/cpus/ram_gb/disk_gb) plus the sprite's public
-- URL. Old Upstash rows keep their app-owned metadata; the first reconcile
-- against the Sprites API marks them missing because they are absent from
-- the sprite list.
--
-- The snapshots table is intentionally untouched: Sprites checkpoints carry
-- no size or build status, so those columns simply stay at their defaults.

ALTER TABLE boxes ADD COLUMN image TEXT NOT NULL DEFAULT '';
ALTER TABLE boxes ADD COLUMN cpus INTEGER NOT NULL DEFAULT 0;
ALTER TABLE boxes ADD COLUMN ram_gb REAL NOT NULL DEFAULT 0;
ALTER TABLE boxes ADD COLUMN disk_gb REAL NOT NULL DEFAULT 0;
ALTER TABLE boxes ADD COLUMN url TEXT NOT NULL DEFAULT '';

ALTER TABLE boxes DROP COLUMN runtime;
ALTER TABLE boxes DROP COLUMN size;
ALTER TABLE boxes DROP COLUMN agent;
ALTER TABLE boxes DROP COLUMN keep_alive;
