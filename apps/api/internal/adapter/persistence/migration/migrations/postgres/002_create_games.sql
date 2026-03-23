-- +migrate Up
CREATE TABLE IF NOT EXISTS games (
    id            UUID PRIMARY KEY,
    tenant_id     UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name          VARCHAR(255) NOT NULL,
    description   TEXT,
    genre         VARCHAR(100),
    platform_tags JSONB DEFAULT '[]',
    build_url     TEXT,
    thumbnail_url TEXT,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_games_tenant_id ON games (tenant_id);

-- +migrate Down
DROP TABLE IF EXISTS games;
