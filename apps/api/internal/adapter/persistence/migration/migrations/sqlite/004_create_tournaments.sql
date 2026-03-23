-- +migrate Up
PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS tournaments (
    id           TEXT PRIMARY KEY,
    tenant_id    TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    game_id      TEXT NOT NULL REFERENCES games(id) ON DELETE CASCADE,
    name         TEXT NOT NULL,
    description  TEXT,
    status       TEXT NOT NULL DEFAULT 'draft',
    bracket_type TEXT NOT NULL DEFAULT 'single_elimination',
    max_players  INTEGER NOT NULL DEFAULT 0,
    entry_fee    INTEGER NOT NULL DEFAULT 0,
    prize_pool   INTEGER NOT NULL DEFAULT 0,
    start_at     DATETIME NOT NULL,
    end_at       DATETIME,
    created_at   DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    updated_at   DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);

CREATE INDEX IF NOT EXISTS idx_tournaments_tenant_id ON tournaments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_tournaments_status    ON tournaments (tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_tournaments_game_id   ON tournaments (tenant_id, game_id);

-- +migrate Down
DROP TABLE IF EXISTS tournaments;
