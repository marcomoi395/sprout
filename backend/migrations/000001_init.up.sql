CREATE TABLE users (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email         TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Schema required by scs/pgxstore.
CREATE TABLE sessions (
    token  TEXT PRIMARY KEY,
    data   BYTEA NOT NULL,
    expiry TIMESTAMPTZ NOT NULL
);
CREATE INDEX sessions_expiry_idx ON sessions (expiry);

-- Columns from due to last_review mirror fsrs.Card.
-- state: 0 new, 1 learning, 2 review, 3 relearning
CREATE TABLE words (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id         BIGINT NOT NULL REFERENCES users ON DELETE CASCADE,
    term            TEXT NOT NULL,
    meaning         TEXT NOT NULL,
    example         TEXT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    due             TIMESTAMPTZ NOT NULL DEFAULT now(),
    stability       DOUBLE PRECISION NOT NULL DEFAULT 0,
    difficulty      DOUBLE PRECISION NOT NULL DEFAULT 0,
    scheduled_days  BIGINT NOT NULL DEFAULT 0,
    reps            BIGINT NOT NULL DEFAULT 0,
    lapses          BIGINT NOT NULL DEFAULT 0,
    state           SMALLINT NOT NULL DEFAULT 0,
    remaining_steps INTEGER NOT NULL DEFAULT 0,
    last_review     TIMESTAMPTZ
);
CREATE INDEX words_queue_idx ON words (user_id, state, due);

-- Mirrors fsrs.ReviewLog: the card as it was before each answer.
CREATE TABLE review_logs (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    word_id         BIGINT NOT NULL REFERENCES words ON DELETE CASCADE,
    rating          SMALLINT NOT NULL,
    state           SMALLINT NOT NULL,
    due             TIMESTAMPTZ NOT NULL,
    stability       DOUBLE PRECISION NOT NULL,
    difficulty      DOUBLE PRECISION NOT NULL,
    scheduled_days  BIGINT NOT NULL,
    remaining_steps INTEGER NOT NULL,
    reviewed_at     TIMESTAMPTZ NOT NULL
);
CREATE INDEX review_logs_word_idx ON review_logs (word_id, reviewed_at);
