-- +migrate Up
PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS matches (
    id            TEXT PRIMARY KEY,
    tenant_id     TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    tournament_id TEXT NOT NULL REFERENCES tournaments(id) ON DELETE CASCADE,
    round         INTEGER NOT NULL DEFAULT 1,
    player1_id    TEXT NOT NULL REFERENCES players(id),
    player2_id    TEXT NOT NULL REFERENCES players(id),
    winner_id     TEXT REFERENCES players(id),
    score1        INTEGER NOT NULL DEFAULT 0,
    score2        INTEGER NOT NULL DEFAULT 0,
    status        TEXT NOT NULL DEFAULT 'pending',
    created_at    DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    updated_at    DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);

CREATE INDEX IF NOT EXISTS idx_matches_tournament_id ON matches (tenant_id, tournament_id);

-- +migrate Down
DROP TABLE IF EXISTS matches;
