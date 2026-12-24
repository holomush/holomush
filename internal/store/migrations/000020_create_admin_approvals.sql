-- SPDX-License-Identifier: Apache-2.0
-- Copyright 2026 HoloMUSH Contributors

-- +goose Up

-- Phase 5 sub-epic D: admin_approvals table for dual-control approval rows.
-- Idempotent (project rule, .claude/rules/database-migrations.md): IF NOT EXISTS guards.

CREATE TABLE IF NOT EXISTS admin_approvals (
    request_id              BYTEA PRIMARY KEY,         -- 16-byte ULID
    primary_player_id       TEXT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    op_kind                 TEXT NOT NULL,             -- "rekey" | "admin_read_stream"
    op_args_hash            BYTEA NOT NULL,            -- 32-byte SHA-256
    expires_at              TIMESTAMPTZ NOT NULL,
    approved_at             TIMESTAMPTZ NULL,
    approved_by_player_id   TEXT NULL REFERENCES players(id) ON DELETE CASCADE,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_admin_approvals_pending
    ON admin_approvals (expires_at)
    WHERE approved_at IS NULL;

-- +goose Down

DROP INDEX IF EXISTS idx_admin_approvals_pending;
DROP TABLE IF EXISTS admin_approvals;
