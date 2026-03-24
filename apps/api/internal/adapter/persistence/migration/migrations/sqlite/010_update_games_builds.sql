-- +migrate Up
PRAGMA foreign_keys = OFF;

-- Recreate games table with the full FR-03 schema.
CREATE TABLE games_v2 (
    id              TEXT PRIMARY KEY,
    tenant_id       TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    title           TEXT NOT NULL,
    slug            TEXT NOT NULL,
    description     TEXT,
    genre           TEXT NOT NULL DEFAULT '[]',
    platform_tags   TEXT NOT NULL DEFAULT '[]',
    status          TEXT NOT NULL DEFAULT 'draft',
    thumbnail_url   TEXT,
    screenshots     TEXT NOT NULL DEFAULT '[]',
    active_build_id TEXT,
    settings        TEXT NOT NULL DEFAULT '{}',
    created_by      TEXT REFERENCES players(id),
    created_at      DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    updated_at      DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    UNIQUE(tenant_id, slug)
);

INSERT INTO games_v2 (id, tenant_id, title, slug, description, genre, platform_tags, created_at, updated_at)
SELECT
    id,
    tenant_id,
    name,
    lower(replace(replace(name, ' ', '-'), '.', '-')),
    description,
    COALESCE(platform_tags, '[]'),
    COALESCE(platform_tags, '[]'),
    created_at,
    updated_at
FROM games;

DROP TABLE games;
ALTER TABLE games_v2 RENAME TO games;

CREATE INDEX IF NOT EXISTS idx_games_tenant_id ON games(tenant_id);
CREATE INDEX IF NOT EXISTS idx_games_tenant_slug ON games(tenant_id, slug);

CREATE TABLE IF NOT EXISTS game_builds (
    id          TEXT PRIMARY KEY,
    game_id     TEXT NOT NULL REFERENCES games(id) ON DELETE CASCADE,
    version     TEXT NOT NULL,
    build_url   TEXT NOT NULL,
    size_bytes  INTEGER NOT NULL DEFAULT 0,
    checksum    TEXT NOT NULL DEFAULT '',
    entry_point TEXT NOT NULL DEFAULT 'index.html',
    status      TEXT NOT NULL DEFAULT 'uploading',
    uploaded_at DATETIME NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_game_builds_game_id ON game_builds(game_id);

PRAGMA foreign_keys = ON;

-- +migrate Down
DROP TABLE IF EXISTS game_builds;
DROP TABLE IF EXISTS games;