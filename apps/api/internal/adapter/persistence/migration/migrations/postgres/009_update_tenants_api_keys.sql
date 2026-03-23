-- +migrate Up
ALTER TABLE tenants ADD COLUMN IF NOT EXISTS domain VARCHAR(255) UNIQUE;
ALTER TABLE tenants ADD COLUMN IF NOT EXISTS plan_tier VARCHAR(20) NOT NULL DEFAULT 'free';
ALTER TABLE tenants ADD COLUMN IF NOT EXISTS branding JSONB NOT NULL DEFAULT '{}';
ALTER TABLE tenants ADD COLUMN IF NOT EXISTS settings JSONB NOT NULL DEFAULT '{}';
ALTER TABLE tenants ADD COLUMN IF NOT EXISTS is_active BOOLEAN NOT NULL DEFAULT true;

CREATE TABLE IF NOT EXISTS tenant_api_keys (
    id          UUID PRIMARY KEY,
    tenant_id   UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name        VARCHAR(255) NOT NULL,
    key_prefix  VARCHAR(16) NOT NULL,       -- first 8 chars of the raw key (for display)
    key_hash    TEXT NOT NULL,              -- bcrypt hash of the full key
    created_at  TIMESTAMPTZ NOT NULL,
    revoked_at  TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_tenant_api_keys_tenant ON tenant_api_keys(tenant_id);

-- +migrate Down
ALTER TABLE tenants DROP COLUMN IF EXISTS domain;
ALTER TABLE tenants DROP COLUMN IF EXISTS plan_tier;
ALTER TABLE tenants DROP COLUMN IF EXISTS branding;
ALTER TABLE tenants DROP COLUMN IF EXISTS settings;
ALTER TABLE tenants DROP COLUMN IF EXISTS is_active;
DROP TABLE IF EXISTS tenant_api_keys;