-- +migrate Up
CREATE TABLE IF NOT EXISTS transactions (
    id              TEXT PRIMARY KEY,
    tenant_id       TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    type            TEXT NOT NULL,
    amount          INTEGER NOT NULL,
    currency        TEXT NOT NULL DEFAULT 'INR',
    status          TEXT NOT NULL DEFAULT 'pending',
    gateway         TEXT,
    gateway_ref     TEXT,
    gateway_payload TEXT NOT NULL DEFAULT '{}',
    player_id       TEXT REFERENCES players(id),
    tournament_id   TEXT REFERENCES tournaments(id),
    created_at      DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    updated_at      DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);
CREATE INDEX IF NOT EXISTS idx_txn_tenant ON transactions(tenant_id);
CREATE INDEX IF NOT EXISTS idx_txn_gateway_ref ON transactions(gateway_ref);

-- +migrate Down
DROP TABLE IF EXISTS transactions;
