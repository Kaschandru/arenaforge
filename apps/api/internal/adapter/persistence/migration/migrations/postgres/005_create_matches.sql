-- +migrate Up
CREATE TABLE IF NOT EXISTS matches (
    id            UUID PRIMARY KEY,
    tenant_id     UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    tournament_id UUID NOT NULL REFERENCES tournaments(id) ON DELETE CASCADE,
    round         INTEGER NOT NULL DEFAULT 1,
    player1_id    UUID NOT NULL REFERENCES players(id),
    player2_id    UUID NOT NULL REFERENCES players(id),
    winner_id     UUID REFERENCES players(id),
    score1        INTEGER NOT NULL DEFAULT 0,
    score2        INTEGER NOT NULL DEFAULT 0,
    status        VARCHAR(50) NOT NULL DEFAULT 'pending',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_matches_tournament_id ON matches (tenant_id, tournament_id);

-- +migrate Down
DROP TABLE IF EXISTS matches;
