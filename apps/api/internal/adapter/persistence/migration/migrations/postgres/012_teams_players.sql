-- +migrate Up
ALTER TABLE players ADD COLUMN IF NOT EXISTS display_name VARCHAR(100);
ALTER TABLE players ADD COLUMN IF NOT EXISTS bio TEXT;
ALTER TABLE players ADD COLUMN IF NOT EXISTS stats JSONB NOT NULL DEFAULT '{}';
ALTER TABLE players ADD COLUMN IF NOT EXISTS elo_ratings JSONB NOT NULL DEFAULT '{}';

CREATE TABLE IF NOT EXISTS teams (
    id          UUID PRIMARY KEY,
    tenant_id   UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name        VARCHAR(100) NOT NULL,
    slug        VARCHAR(100),
    logo_url    VARCHAR(512),
    captain_id  UUID NOT NULL REFERENCES players(id),
    game_id     UUID,
    max_members INT NOT NULL DEFAULT 5,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_teams_tenant_id ON teams(tenant_id);

CREATE TABLE IF NOT EXISTS team_members (
    team_id   UUID NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    player_id UUID NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    role      VARCHAR(50) NOT NULL DEFAULT 'player',
    joined_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY(team_id, player_id)
);
CREATE INDEX IF NOT EXISTS idx_team_members_player ON team_members(player_id);

-- +migrate Down
DROP TABLE IF EXISTS team_members;
DROP TABLE IF EXISTS teams;
