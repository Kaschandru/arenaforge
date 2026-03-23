-- +migrate Up
PRAGMA foreign_keys = ON;

ALTER TABLE players ADD COLUMN password_hash TEXT NOT NULL DEFAULT '';
ALTER TABLE players ADD COLUMN roles TEXT NOT NULL DEFAULT '["player"]';

-- +migrate Down
-- SQLite does not support DROP COLUMN before 3.35 — leave columns in place.
