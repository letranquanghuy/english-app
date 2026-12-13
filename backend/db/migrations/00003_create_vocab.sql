-- +goose Up
-- Vocabulary content (NGSL words), loaded by cmd/seed from content/vocab/.
CREATE TABLE words (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    lemma      text    NOT NULL UNIQUE, -- seed upserts on this key
    pos        text    NOT NULL,
    ipa        text    NOT NULL,
    meaning_vi text    NOT NULL,
    example_en text    NOT NULL,
    example_vi text    NOT NULL,
    ngsl_rank  integer NOT NULL, -- new words are introduced in this order
    -- Only published words are shown to learners.
    status     text    NOT NULL DEFAULT 'published' CHECK (status IN ('published', 'hidden')),
    -- Deferred, so one seed run can swap the ranks of two words.
    CONSTRAINT words_ngsl_rank_key UNIQUE (ngsl_rank) DEFERRABLE INITIALLY DEFERRED
);

-- One card per (user, word): the FSRS scheduling state of that word for that
-- user. Columns mirror go-fsrs v4's Card. A card is created when the word is
-- first shown to the user (state 0 = New, due immediately).
CREATE TABLE cards (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id         bigint           NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    word_id         bigint           NOT NULL REFERENCES words (id) ON DELETE CASCADE,
    due             timestamptz      NOT NULL,
    stability       double precision NOT NULL DEFAULT 0,
    difficulty      double precision NOT NULL DEFAULT 0,
    scheduled_days  bigint           NOT NULL DEFAULT 0,
    reps            bigint           NOT NULL DEFAULT 0,
    lapses          bigint           NOT NULL DEFAULT 0,
    -- 0 New, 1 Learning, 2 Review, 3 Relearning (fsrs.State).
    state           smallint         NOT NULL DEFAULT 0 CHECK (state BETWEEN 0 AND 3),
    remaining_steps integer          NOT NULL DEFAULT 0,
    last_review     timestamptz,
    created_at      timestamptz      NOT NULL DEFAULT now(),
    UNIQUE (user_id, word_id)
);
CREATE INDEX cards_user_id_due_idx ON cards (user_id, due);
CREATE INDEX cards_user_id_created_at_idx ON cards (user_id, created_at);

-- Every review, kept for stats and for optimizing FSRS parameters later.
CREATE TABLE review_logs (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    card_id     bigint      NOT NULL REFERENCES cards (id) ON DELETE CASCADE,
    rating      smallint    NOT NULL CHECK (rating BETWEEN 1 AND 4), -- 1 Again .. 4 Easy
    state       smallint    NOT NULL CHECK (state BETWEEN 0 AND 3),  -- card state before the review
    reviewed_at timestamptz NOT NULL
);
CREATE INDEX review_logs_card_id_idx ON review_logs (card_id);

-- +goose Down
DROP TABLE review_logs;
DROP TABLE cards;
DROP TABLE words;
