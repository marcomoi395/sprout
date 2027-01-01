ALTER TABLE review_logs DROP CONSTRAINT review_logs_progress_fkey;
DELETE FROM review_logs WHERE card_type <> 'recognition';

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
ALTER TABLE words ADD COLUMN entry_id TEXT;

INSERT INTO words (entry_id, user_id, term, meaning, example, created_at, due, stability, difficulty,
                   scheduled_days, reps, lapses, state, remaining_steps, last_review)
SELECT e.id, e.owner_id, e.term, e.translation, COALESCE(e.examples->0->>'text', ''), e.created_at,
       COALESCE(p.due, now()), COALESCE(p.stability, 0), COALESCE(p.difficulty, 0),
       COALESCE(p.scheduled_days, 0), COALESCE(p.reps, 0), COALESCE(p.lapses, 0),
       COALESCE(p.state, 0), COALESCE(p.remaining_steps, 0), p.last_review
FROM entries e
LEFT JOIN progress p ON p.entry_id = e.id AND p.user_id = e.owner_id AND p.card_type = 'recognition'
WHERE e.owner_id IS NOT NULL
ORDER BY e.position;

ALTER TABLE review_logs ADD COLUMN word_id BIGINT;
UPDATE review_logs l SET word_id = w.id FROM words w WHERE w.entry_id = l.entry_id;
DELETE FROM review_logs WHERE word_id IS NULL;
ALTER TABLE review_logs DROP COLUMN user_id;
ALTER TABLE review_logs DROP COLUMN entry_id;
ALTER TABLE review_logs DROP COLUMN card_type;
ALTER TABLE review_logs ALTER COLUMN word_id SET NOT NULL;
ALTER TABLE review_logs ADD CONSTRAINT review_logs_word_id_fkey
    FOREIGN KEY (word_id) REFERENCES words ON DELETE CASCADE;
CREATE INDEX review_logs_word_idx ON review_logs (word_id, reviewed_at);

ALTER TABLE words DROP COLUMN entry_id;
DROP TABLE progress;
DROP TABLE entries;
CREATE INDEX words_queue_idx ON words (user_id, state, due);
