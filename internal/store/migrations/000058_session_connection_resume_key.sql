-- SPDX-License-Identifier: Apache-2.0
-- Copyright 2026 HoloMUSH Contributors

-- +goose Up

-- resume_key names the durable event consumer of a connection. A client
-- presents the key again after a reconnect, and core then reopens the
-- consumer at its position. A row from before this migration holds NULL.
ALTER TABLE session_connections
  ADD COLUMN IF NOT EXISTS resume_key TEXT;

-- Two registered connections of one session never hold the same key, so two
-- streams never read one consumer.
CREATE UNIQUE INDEX IF NOT EXISTS session_connections_resume_key_uq
  ON session_connections (session_id, resume_key)
  WHERE resume_key IS NOT NULL;

-- +goose Down

DROP INDEX IF EXISTS session_connections_resume_key_uq;
ALTER TABLE session_connections DROP COLUMN IF EXISTS resume_key;
