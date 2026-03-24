-- +migrate Up
ALTER TABLE games RENAME COLUMN name TO title;
ALTER TABLE games ADD COLUMN IF NOT EXISTS slug         VARCHAR(255) NOT NULL DEFAULT '';
ALTER TABLE games ADD COLUMN IF NOT EXISTS status       VARCHAR(20)  NOT NULL DEFAULT 'draft';
ALTER TABLE games ADD COLUMN IF NOT EXISTS screenshots  JSONB        NOT NULL DEFAULT '[]';
ALTER TABLE games ADD COLUMN IF NOT EXISTS active_build_id UUID;
ALTER TABLE games ADD COLUMN IF NOT EXISTS settings     JSONB        NOT NULL DEFAULT '{}';
ALTER TABLE games ADD COLUMN IF NOT EXISTS created_by   UUID REFERENCES players(id);

-- Back-fill slug from title for existing rows
UPDATE games SET slug = lower(regexp_replace(title, '[^a-z0-9]+', '-', 'gi')) WHERE slug = '';

ALTER TABLE games ADD CONSTRAINT games_tenant_slug_unique UNIQUE (tenant_id, slug);

CREATE INDEX IF NOT EXISTS idx_games_tenant_slug ON games(tenant_id, slug);

CREATE TABLE IF NOT EXISTS game_builds (
    id          UUID         PRIMARY KEY,
    game_id     UUID         NOT NULL REFERENCES games(id) ON DELETE CASCADE,
    version     VARCHAR(50)  NOT NULL,
    build_url   VARCHAR(512) NOT NULL,
    size_bytes  BIGINT       NOT NULL DEFAULT 0,
    checksum    VARCHAR(64)  NOT NULL DEFAULT '',
    entry_point VARCHAR(255) NOT NULL DEFAULT 'index.html',
    status      VARCHAR(20)  NOT NULL DEFAULT 'uploading',
    uploaded_at TIMESTAMPTZ  NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_game_builds_game_id ON game_builds(game_id);

-- +migrate Down
DROP TABLE IF EXISTS game_builds;
ALTER TABLE games DROP COLUMN IF EXISTS created_by;
ALTER TABLE games DROP COLUMN IF EXISTS settings;
ALTER TABLE games DROP COLUMN IF EXISTS active_build_id;
ALTER TABLE games DROP COLUMN IF EXISTS screenshots;
ALTER TABLE games DROP COLUMN IF EXISTS status;
ALTER TABLE games DROP COLUMN IF EXISTS slug;
ALTER TABLE games RENAME COLUMN title TO name;