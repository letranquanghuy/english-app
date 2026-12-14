-- +goose Up
-- Grammar content, loaded by cmd/seed from content/grammar/ (one file per topic).
CREATE TABLE grammar_topics (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    slug       text    NOT NULL UNIQUE, -- seed upserts on this key; also the URL
    title      text    NOT NULL,
    lesson_md  text    NOT NULL,
    sort_order integer NOT NULL, -- lesson order
    status     text    NOT NULL DEFAULT 'published' CHECK (status IN ('published', 'hidden'))
);

CREATE TABLE questions (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    -- Stable ID from the content file (e.g. "present-simple-03"); seed upserts
    -- on it, so editing or reordering questions keeps their attempts.
    key          text    NOT NULL UNIQUE,
    topic_id     bigint  NOT NULL REFERENCES grammar_topics (id) ON DELETE CASCADE,
    sort_order   integer NOT NULL, -- position within the topic
    kind         text    NOT NULL CHECK (kind IN ('mcq', 'fill')),
    prompt       text    NOT NULL,
    -- The choices of an mcq question, a JSON array of strings ([] for fill).
    options      jsonb   NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(options) = 'array'),
    answer       text    NOT NULL, -- mcq: one of options; fill: the canonical answer
    alternatives text[]  NOT NULL DEFAULT '{}', -- fill: other accepted answers
    explanation  text    NOT NULL, -- in Vietnamese
    status       text    NOT NULL DEFAULT 'published' CHECK (status IN ('published', 'hidden'))
);
CREATE INDEX questions_topic_id_idx ON questions (topic_id, sort_order);

-- Every answer a user submits. item_id points at the row named by item_type
-- (no foreign key: one table serves several kinds of items).
CREATE TABLE attempts (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id     bigint      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    item_type   text        NOT NULL CHECK (item_type IN ('grammar_question')),
    item_id     bigint      NOT NULL,
    user_answer text        NOT NULL,
    is_correct  boolean     NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX attempts_user_item_idx ON attempts (user_id, item_type, item_id);

-- +goose Down
DROP TABLE attempts;
DROP TABLE questions;
DROP TABLE grammar_topics;
