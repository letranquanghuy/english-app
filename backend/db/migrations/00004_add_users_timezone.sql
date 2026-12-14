-- +goose Up
-- IANA zone the user lives in; "today" (e.g. the daily new-word limit) is
-- counted in this zone. No API sets it yet, so everyone gets the default.
ALTER TABLE users ADD COLUMN timezone text NOT NULL DEFAULT 'Asia/Ho_Chi_Minh';

-- +goose Down
ALTER TABLE users DROP COLUMN timezone;
