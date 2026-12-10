package forms

import (
	"errors"
	"strings"

	"echo.go.dev/pkg/ui/messages"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
)

// NameTaken reports whether err is a save refused because the name is
// already used (a unique name constraint or index, `*_name_key` or
// `*_name_lower_key`), and if so records it as an error on the Name field,
// so the dialog says why rather than showing a generic toast.
func NameTaken(err error, form *Base) bool {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	if !ok || pgErr.Code != pgerrcode.UniqueViolation {
		return false
	}
	if !strings.HasSuffix(pgErr.ConstraintName, "_name_key") && !strings.HasSuffix(pgErr.ConstraintName, "_name_lower_key") {
		return false
	}
	form.AddError("Name", messages.NameTaken)
	return true
}
