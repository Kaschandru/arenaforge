-- +migrate Up
ALTER TABLE players ADD COLUMN IF NOT EXISTS password_hash TEXT NOT NULL DEFAULT '';
ALTER TABLE players ADD COLUMN IF NOT EXISTS roles TEXT[] NOT NULL DEFAULT '{"player"}';

-- +migrate Down
ALTER TABLE players DROP COLUMN IF EXISTS password_hash;
ALTER TABLE players DROP COLUMN IF EXISTS roles;
