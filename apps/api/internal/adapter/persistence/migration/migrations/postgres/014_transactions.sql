-- +migrate Up
CREATE TABLE IF NOT EXISTS transactions (
    id              UUID PRIMARY KEY,
    tenant_id       UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    type            VARCHAR(50) NOT NULL,
    amount          BIGINT NOT NULL,
    currency        VARCHAR(3) NOT NULL DEFAULT 'INR',
    status          VARCHAR(20) NOT NULL DEFAULT 'pending',
    gateway         VARCHAR(50),
    gateway_ref     VARCHAR(255),
    gateway_payload JSONB NOT NULL DEFAULT '{}',
    player_id       UUID REFERENCES players(id),
    tournament_id   UUID REFERENCES tournaments(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_txn_tenant ON transactions(tenant_id);
CREATE INDEX IF NOT EXISTS idx_txn_gateway_ref ON transactions(gateway_ref);

-- +migrate Down
DROP TABLE IF EXISTS transactions;
