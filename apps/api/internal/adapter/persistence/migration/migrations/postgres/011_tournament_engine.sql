-- +migrate Up
CREATE TABLE IF NOT EXISTS tournament_registrations (
    id              UUID PRIMARY KEY,
    tournament_id   UUID NOT NULL REFERENCES tournaments(id) ON DELETE CASCADE,
    player_id       UUID NOT NULL REFERENCES players(id),
    status          VARCHAR(50) NOT NULL DEFAULT 'registered',
    seed            INT,
    registered_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(tournament_id, player_id)
);
CREATE INDEX IF NOT EXISTS idx_reg_tournament ON tournament_registrations(tournament_id);

ALTER TABLE tournaments ADD COLUMN IF NOT EXISTS slug VARCHAR(255);
ALTER TABLE tournaments ADD COLUMN IF NOT EXISTS seeding VARCHAR(50) NOT NULL DEFAULT 'random';
ALTER TABLE tournaments ADD COLUMN IF NOT EXISTS rules TEXT;
ALTER TABLE tournaments ADD COLUMN IF NOT EXISTS prize_config JSONB NOT NULL DEFAULT '{}';
ALTER TABLE tournaments ADD COLUMN IF NOT EXISTS scoring_config JSONB NOT NULL DEFAULT '{}';
ALTER TABLE tournaments ADD COLUMN IF NOT EXISTS created_by UUID;

ALTER TABLE matches ADD COLUMN IF NOT EXISTS position INT NOT NULL DEFAULT 0;
ALTER TABLE matches ADD COLUMN IF NOT EXISTS bracket_side VARCHAR(50) NOT NULL DEFAULT 'winners';
ALTER TABLE matches ADD COLUMN IF NOT EXISTS next_match_id UUID;
ALTER TABLE matches ADD COLUMN IF NOT EXISTS scheduled_at TIMESTAMPTZ;
ALTER TABLE matches ADD COLUMN IF NOT EXISTS started_at TIMESTAMPTZ;
ALTER TABLE matches ADD COLUMN IF NOT EXISTS completed_at TIMESTAMPTZ;
ALTER TABLE matches ADD COLUMN IF NOT EXISTS metadata JSONB NOT NULL DEFAULT '{}';

-- +migrate Down
DROP TABLE IF EXISTS tournament_registrations;
