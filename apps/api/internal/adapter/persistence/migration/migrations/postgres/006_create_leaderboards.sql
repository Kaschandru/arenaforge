-- +migrate Up
CREATE TABLE IF NOT EXISTS leaderboard_entries (
    id         UUID PRIMARY KEY,
    tenant_id  UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    game_id    UUID NOT NULL REFERENCES games(id) ON DELETE CASCADE,
    player_id  UUID NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    score      BIGINT NOT NULL DEFAULT 0,
    rank       INTEGER NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, game_id, player_id)
);

CREATE INDEX idx_leaderboard_game ON leaderboard_entries (tenant_id, game_id, score DESC);

-- +migrate Down
DROP TABLE IF EXISTS leaderboard_entries;
