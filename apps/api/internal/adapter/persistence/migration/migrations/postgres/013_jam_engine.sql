-- +migrate Up
ALTER TABLE jams ADD COLUMN IF NOT EXISTS slug VARCHAR(255);
ALTER TABLE jams ADD COLUMN IF NOT EXISTS rules TEXT;
ALTER TABLE jams ADD COLUMN IF NOT EXISTS submission_start TIMESTAMPTZ;
ALTER TABLE jams ADD COLUMN IF NOT EXISTS submission_end TIMESTAMPTZ;
ALTER TABLE jams ADD COLUMN IF NOT EXISTS voting_start TIMESTAMPTZ;
ALTER TABLE jams ADD COLUMN IF NOT EXISTS voting_end TIMESTAMPTZ;
ALTER TABLE jams ADD COLUMN IF NOT EXISTS max_submissions INT;
ALTER TABLE jams ADD COLUMN IF NOT EXISTS created_by UUID;

CREATE TABLE IF NOT EXISTS jam_submissions (
    id            UUID PRIMARY KEY,
    jam_id        UUID NOT NULL REFERENCES jams(id) ON DELETE CASCADE,
    game_id       UUID NOT NULL REFERENCES games(id),
    developer_id  UUID NOT NULL REFERENCES players(id),
    title         VARCHAR(255) NOT NULL,
    description   TEXT,
    submitted_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_jam_sub_jam ON jam_submissions(jam_id);

CREATE TABLE IF NOT EXISTS jam_votes (
    id            UUID PRIMARY KEY,
    submission_id UUID NOT NULL REFERENCES jam_submissions(id) ON DELETE CASCADE,
    voter_id      UUID NOT NULL REFERENCES players(id),
    overall       INT NOT NULL CHECK(overall BETWEEN 1 AND 5),
    fun           INT CHECK(fun BETWEEN 1 AND 5),
    creativity    INT CHECK(creativity BETWEEN 1 AND 5),
    technical     INT CHECK(technical BETWEEN 1 AND 5),
    theme_fit     INT CHECK(theme_fit BETWEEN 1 AND 5),
    comment       TEXT,
    voted_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(submission_id, voter_id)
);
CREATE INDEX IF NOT EXISTS idx_jam_votes_sub ON jam_votes(submission_id);

CREATE TABLE IF NOT EXISTS jam_results (
    submission_id  UUID PRIMARY KEY REFERENCES jam_submissions(id),
    rank           INT NOT NULL,
    bayesian_score DECIMAL(5,3),
    vote_count     INT,
    avg_overall    DECIMAL(3,2),
    avg_fun        DECIMAL(3,2),
    avg_creativity DECIMAL(3,2),
    avg_technical  DECIMAL(3,2),
    avg_theme_fit  DECIMAL(3,2)
);

-- +migrate Down
DROP TABLE IF EXISTS jam_results;
DROP TABLE IF EXISTS jam_votes;
DROP TABLE IF EXISTS jam_submissions;
