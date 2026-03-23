-- +migrate Up
CREATE TABLE IF NOT EXISTS jams (
    id          UUID PRIMARY KEY,
    tenant_id   UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name        VARCHAR(255) NOT NULL,
    description TEXT,
    theme       VARCHAR(255),
    status      VARCHAR(50) NOT NULL DEFAULT 'open',
    start_at    TIMESTAMPTZ NOT NULL,
    end_at      TIMESTAMPTZ NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_jams_tenant_id ON jams (tenant_id);

-- +migrate Down
DROP TABLE IF EXISTS jams;
