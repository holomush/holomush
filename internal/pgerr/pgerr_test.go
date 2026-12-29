// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 HoloMUSH Contributors

package pgerr_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"

	"github.com/holomush/holomush/internal/pgerr"
)

func TestIsUniqueViolationIsTrueOnlyForCode23505(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"a unique violation", &pgconn.PgError{Code: "23505"}, true},
		{"a wrapped unique violation", fmt.Errorf("insert: %w", &pgconn.PgError{Code: "23505"}), true},
		{"a foreign key violation", &pgconn.PgError{Code: "23503"}, false},
		{"an error that is not from PostgreSQL", errors.New("23505"), false},
		{"no error", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, pgerr.IsUniqueViolation(tt.err))
		})
	}
}

func TestConstraintNameReturnsTheNameOfAPgError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"a PostgreSQL error", &pgconn.PgError{Code: "23505", ConstraintName: "things_uq"}, "things_uq"},
		{"a wrapped PostgreSQL error", fmt.Errorf("insert: %w", &pgconn.PgError{ConstraintName: "things_uq"}), "things_uq"},
		{"an error that is not from PostgreSQL", errors.New("things_uq"), ""},
		{"no error", nil, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, pgerr.ConstraintName(tt.err))
		})
	}
}
