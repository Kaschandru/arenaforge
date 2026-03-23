-- +migrate Up
PRAGMA foreign_keys = ON;

ALTER TABLE tenants ADD COLUMN domain TEXT;
ALTER TABLE tenants ADD COLUMN plan_tier TEXT NOT NULL DEFAULT 'free';
ALTER TABLE tenants ADD COLUMN branding TEXT NOT NULL DEFAULT '{}';
ALTER TABLE tenants ADD COLUMN settings TEXT NOT NULL DEFAULT '{}';
ALTER TABLE tenants ADD COLUMN is_active INTEGER NOT NULL DEFAULT 1;

CREATE TABLE IF NOT EXISTS tenant_api_keys (
    id          TEXT PRIMARY KEY,
    tenant_id   TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name        TEXT NOT NULL,
    key_prefix  TEXT NOT NULL,          -- first 8 chars of the raw key (for display)
    key_hash    TEXT NOT NULL,          -- bcrypt hash of the full key
    created_at  DATETIME NOT NULL,
    revoked_at  DATETIME
);

CREATE INDEX IF NOT EXISTS idx_tenant_api_keys_tenant ON tenant_api_keys(tenant_id);

-- +migrate Down
DROP TABLE IF EXISTS tenant_api_keys;