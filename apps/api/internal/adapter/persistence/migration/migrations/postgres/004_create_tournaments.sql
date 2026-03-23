-- +migrate Up
CREATE TABLE IF NOT EXISTS tournaments (
    id           UUID PRIMARY KEY,
    tenant_id    UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    game_id      UUID NOT NULL REFERENCES games(id) ON DELETE CASCADE,
    name         VARCHAR(255) NOT NULL,
    description  TEXT,
    status       VARCHAR(50) NOT NULL DEFAULT 'draft',
    bracket_type VARCHAR(50) NOT NULL DEFAULT 'single_elimination',
    max_players  INTEGER NOT NULL DEFAULT 0,
    entry_fee    BIGINT NOT NULL DEFAULT 0,
    prize_pool   BIGINT NOT NULL DEFAULT 0,
    start_at     TIMESTAMPTZ NOT NULL,
    end_at       TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_tournaments_tenant_id ON tournaments (tenant_id);
CREATE INDEX idx_tournaments_status ON tournaments (tenant_id, status);
CREATE INDEX idx_tournaments_game_id ON tournaments (tenant_id, game_id);

-- +migrate Down
DROP TABLE IF EXISTS tournaments;
