-- Generic key/value store for non-secret user preferences (such as Pi model
-- and provider overrides). Secrets still belong in the OS keychain.
CREATE TABLE IF NOT EXISTS app_settings (
    key        TEXT PRIMARY KEY,
    value      TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
