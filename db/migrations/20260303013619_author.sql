-- +goose Up
CREATE TABLE IF NOT EXISTS authors (
  id   BIGSERIAL PRIMARY KEY,
  name text      NOT NULL,
  bio  text
);

-- +goose Down
DROP TABLE IF EXISTS authors;
