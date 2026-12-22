-- +goose Up
-- Migrations only go forward: nothing runs a Down section. To change a table, add a new migration
-- that the previous release can still run against.
-- No index on messages: the inbox takes at most 10 a month, so its counts scan a few hundred rows
-- a year.
CREATE TABLE portfolio.messages
(
  id UUID PRIMARY KEY,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  name TEXT NOT NULL,
  email TEXT NOT NULL,
  text TEXT NOT NULL,
  network_address TEXT NOT NULL
);

CREATE TABLE portfolio.photos
(
  bytes BYTEA NOT NULL,
  content_type TEXT NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- The page shows one photo, so an upload replaces the row this index allows.
CREATE UNIQUE INDEX photos_one_row ON portfolio.photos ((true));
