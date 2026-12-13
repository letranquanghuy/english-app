-- +goose Up
CREATE TABLE users (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    google_sub text        NOT NULL UNIQUE,
    email      text        NOT NULL,
    name       text        NOT NULL DEFAULT '',
    avatar_url text        NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE users;
