CREATE TABLE question_sets (
    id             TEXT PRIMARY KEY,
    exam           TEXT NOT NULL,
    part           SMALLINT NOT NULL CHECK (part BETWEEN 1 AND 7),
    collection     TEXT NOT NULL,
    test           INTEGER CHECK (test > 0),
    test_key       INTEGER GENERATED ALWAYS AS (COALESCE(test, 0)) STORED,
    license        TEXT,
    options_hidden BOOLEAN,
    stimuli        JSONB,
    tags           TEXT[],
    CHECK (part NOT IN (1, 2) OR options_hidden IS TRUE),
    UNIQUE (id, collection, test_key)
);

CREATE TABLE questions (
    set_id      TEXT NOT NULL,
    collection  TEXT NOT NULL,
    test_key    INTEGER NOT NULL CHECK (test_key >= 0),
    position    INTEGER NOT NULL CHECK (position >= 0),
    number      INTEGER NOT NULL CHECK (number BETWEEN 1 AND 200),
    type        TEXT NOT NULL CHECK (type = 'single-choice'),
    prompt      JSONB,
    options     JSONB NOT NULL,
    answer      TEXT NOT NULL,
    explanation TEXT,
    PRIMARY KEY (set_id, number),
    UNIQUE (set_id, position),
    UNIQUE (collection, test_key, number),
    FOREIGN KEY (set_id, collection, test_key)
        REFERENCES question_sets (id, collection, test_key) ON DELETE CASCADE,
    CHECK (options @> jsonb_build_array(jsonb_build_object('id', answer)))
);
