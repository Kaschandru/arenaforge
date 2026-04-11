-- +migrate Up
ALTER TABLE jams ADD COLUMN slug TEXT;
ALTER TABLE jams ADD COLUMN rules TEXT;
ALTER TABLE jams ADD COLUMN submission_start DATETIME;
ALTER TABLE jams ADD COLUMN submission_end DATETIME;
ALTER TABLE jams ADD COLUMN voting_start DATETIME;
ALTER TABLE jams ADD COLUMN voting_end DATETIME;
ALTER TABLE jams ADD COLUMN max_submissions INTEGER;
ALTER TABLE jams ADD COLUMN created_by TEXT;

CREATE TABLE IF NOT EXISTS jam_submissions (
    id            TEXT PRIMARY KEY,
    jam_id        TEXT NOT NULL REFERENCES jams(id) ON DELETE CASCADE,
    game_id       TEXT NOT NULL REFERENCES games(id),
    developer_id  TEXT NOT NULL REFERENCES players(id),
    title         TEXT NOT NULL,
    description   TEXT,
    submitted_at  DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);
CREATE INDEX IF NOT EXISTS idx_jam_sub_jam ON jam_submissions(jam_id);

CREATE TABLE IF NOT EXISTS jam_votes (
    id            TEXT PRIMARY KEY,
    submission_id TEXT NOT NULL REFERENCES jam_submissions(id) ON DELETE CASCADE,
    voter_id      TEXT NOT NULL REFERENCES players(id),
    overall       INTEGER NOT NULL CHECK(overall BETWEEN 1 AND 5),
    fun           INTEGER CHECK(fun BETWEEN 1 AND 5),
    creativity    INTEGER CHECK(creativity BETWEEN 1 AND 5),
    technical     INTEGER CHECK(technical BETWEEN 1 AND 5),
    theme_fit     INTEGER CHECK(theme_fit BETWEEN 1 AND 5),
    comment       TEXT,
    voted_at      DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    UNIQUE(submission_id, voter_id)
);
CREATE INDEX IF NOT EXISTS idx_jam_votes_sub ON jam_votes(submission_id);

CREATE TABLE IF NOT EXISTS jam_results (
    submission_id  TEXT PRIMARY KEY REFERENCES jam_submissions(id),
    rank           INTEGER NOT NULL,
    bayesian_score REAL,
    vote_count     INTEGER,
    avg_overall    REAL,
    avg_fun        REAL,
    avg_creativity REAL,
    avg_technical  REAL,
    avg_theme_fit  REAL
);

-- +migrate Down
DROP TABLE IF EXISTS jam_results;
DROP TABLE IF EXISTS jam_votes;
DROP TABLE IF EXISTS jam_submissions;
