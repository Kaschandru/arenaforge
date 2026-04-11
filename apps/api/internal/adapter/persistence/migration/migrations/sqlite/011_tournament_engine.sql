-- +migrate Up
CREATE TABLE IF NOT EXISTS tournament_registrations (
    id              TEXT PRIMARY KEY,
    tournament_id   TEXT NOT NULL REFERENCES tournaments(id) ON DELETE CASCADE,
    player_id       TEXT NOT NULL REFERENCES players(id),
    status          TEXT NOT NULL DEFAULT 'registered',
    seed            INTEGER,
    registered_at   DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    UNIQUE(tournament_id, player_id)
);
CREATE INDEX IF NOT EXISTS idx_reg_tournament ON tournament_registrations(tournament_id);

-- Add columns to tournaments
ALTER TABLE tournaments ADD COLUMN slug TEXT;
ALTER TABLE tournaments ADD COLUMN seeding TEXT NOT NULL DEFAULT 'random';
ALTER TABLE tournaments ADD COLUMN rules TEXT;
ALTER TABLE tournaments ADD COLUMN prize_config TEXT NOT NULL DEFAULT '{}';
ALTER TABLE tournaments ADD COLUMN scoring_config TEXT NOT NULL DEFAULT '{}';
ALTER TABLE tournaments ADD COLUMN created_by TEXT;

-- Add columns to matches
ALTER TABLE matches ADD COLUMN position INTEGER NOT NULL DEFAULT 0;
ALTER TABLE matches ADD COLUMN bracket_side TEXT NOT NULL DEFAULT 'winners';
ALTER TABLE matches ADD COLUMN next_match_id TEXT;
ALTER TABLE matches ADD COLUMN scheduled_at DATETIME;
ALTER TABLE matches ADD COLUMN started_at DATETIME;
ALTER TABLE matches ADD COLUMN completed_at DATETIME;
ALTER TABLE matches ADD COLUMN metadata TEXT NOT NULL DEFAULT '{}';

-- +migrate Down
DROP TABLE IF EXISTS tournament_registrations;
