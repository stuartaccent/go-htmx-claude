package utils

import (
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v5"
)

// Found takes a get-one query's result straight from the call, e.g.
// Found(cc.Queries.GetTool(ctx, id)). No row is a 404; any other database
// error is a 500, so a failing database is reported rather than shown to the
// user as a missing page.
func Found[T any](row T, err error) (*T, error) {
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return nil, echo.ErrNotFound.Wrap(fmt.Errorf("get %T: %w", row, err))
	case err != nil:
		return nil, echo.ErrInternalServerError.Wrap(fmt.Errorf("get %T: %w", row, err))
	}
	return &row, nil
}
