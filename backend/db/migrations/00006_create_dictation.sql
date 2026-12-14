-- +goose Up
-- Dictation sentences, loaded by cmd/seed from content/dictation/.
CREATE TABLE dictation_items (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    -- Stable ID from the content file (e.g. "dictation-1-03"); seed upserts
    -- on it, so editing or reordering sentences keeps their attempts.
    key        text     NOT NULL UNIQUE,
    text       text     NOT NULL,
    level      smallint NOT NULL CHECK (level BETWEEN 1 AND 3), -- 1 short and easy … 3 longer
    sort_order integer  NOT NULL, -- order within the level
    status     text     NOT NULL DEFAULT 'published' CHECK (status IN ('published', 'hidden'))
);
CREATE INDEX dictation_items_level_idx ON dictation_items (level, sort_order);

ALTER TABLE attempts DROP CONSTRAINT attempts_item_type_check;
ALTER TABLE attempts ADD CONSTRAINT attempts_item_type_check
    CHECK (item_type IN ('grammar_question', 'dictation_item'));

-- +goose Down
DELETE FROM attempts WHERE item_type = 'dictation_item';
ALTER TABLE attempts DROP CONSTRAINT attempts_item_type_check;
ALTER TABLE attempts ADD CONSTRAINT attempts_item_type_check
    CHECK (item_type IN ('grammar_question'));
DROP TABLE dictation_items;
