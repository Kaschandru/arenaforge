-- +migrate Up
ALTER TABLE players ADD COLUMN display_name TEXT;
ALTER TABLE players ADD COLUMN bio TEXT;
ALTER TABLE players ADD COLUMN stats TEXT NOT NULL DEFAULT '{}';
ALTER TABLE players ADD COLUMN elo_ratings TEXT NOT NULL DEFAULT '{}';

ALTER TABLE teams ADD COLUMN slug TEXT;
ALTER TABLE teams ADD COLUMN logo_url TEXT;
ALTER TABLE teams ADD COLUMN game_id TEXT;
ALTER TABLE teams ADD COLUMN max_members INTEGER NOT NULL DEFAULT 5;

CREATE TABLE IF NOT EXISTS team_members (
    team_id   TEXT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    player_id TEXT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    role      TEXT NOT NULL DEFAULT 'player',
    joined_at DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    PRIMARY KEY(team_id, player_id)
);
CREATE INDEX IF NOT EXISTS idx_team_members_player ON team_members(player_id);

-- +migrate Down
DROP TABLE IF EXISTS team_members;
