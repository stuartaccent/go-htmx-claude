package db

import (
	"errors"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
)

// Violates reports whether err is the database refusing a write on the
// named constraint or unique index, or a trigger refusal raised with that
// name (constraint = '...'), so a fragment can say why instead of
// "Couldn't save".
func Violates(err error, constraint string) bool {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	return ok && pgErr.ConstraintName == constraint
}

// ForeignKeyFrom reports whether err is a delete or key change refused
// because rows in table still reference the row. Matched by table, since a
// key's generated name is long and can be cut short.
func ForeignKeyFrom(err error, table string) bool {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	return ok && IsForeignKeyCode(pgErr.Code) && pgErr.TableName == table
}

// IsForeignKeyCode reports whether code is a foreign key refusal: Postgres
// 18 raises restrict_violation (23001) for an ON DELETE/UPDATE RESTRICT key,
// older versions foreign_key_violation (23503).
func IsForeignKeyCode(code string) bool {
	return code == pgerrcode.ForeignKeyViolation || code == pgerrcode.RestrictViolation
}
