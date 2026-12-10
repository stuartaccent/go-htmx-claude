package user

import (
	"context"
	"errors"
	"fmt"
	"io"

	"echo.go.dev/pkg/auth"
	"echo.go.dev/pkg/middleware"
	"echo.go.dev/pkg/storage/db"
	"echo.go.dev/pkg/storage/db/dbx"
	"echo.go.dev/pkg/ui/forms"
	"echo.go.dev/pkg/ui/fragment"
	"echo.go.dev/pkg/ui/messages"
	"echo.go.dev/pkg/utils"
	"github.com/a-h/templ"
	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v5"
)

// EditFragmentName is the name this fragment is registered under (see
// Register in pkg/ui/fragments/user/register.go).
const EditFragmentName = "UserEdit"

// EditFragment is the pencil-edit card for a user's access: Active, and a
// new password (which signs them out everywhere). Name and email are set
// when the user is added. ID is populated from the hx-vals data by
// FragmentHandler.Load.
type EditFragment struct {
	ID int64 `json:"id" validate:"required"`

	form  forms.UserEdit
	dbErr string
}

func (f *EditFragment) Load(ctx context.Context, cc *middleware.CustomContext) error {
	user, err := utils.Found(cc.Queries.GetUser(ctx, f.ID))
	if err != nil {
		return err
	}
	f.form.IsActive = user.IsActive
	return nil
}

func (f *EditFragment) Render(ctx context.Context, w io.Writer) error {
	return fragment.WithError(f.view(), f.dbErr).Render(ctx, w)
}

// LoadAttrs returns the hx-post/hx-vals attributes to load this fragment's
// edit form via actions.FragmentLoad, spread onto the pencil button:
// { someFragment.LoadAttrs(ctx)... }. Opened by a click, not eagerly on render.
func (f EditFragment) LoadAttrs(ctx context.Context) templ.Attributes {
	return fragment.LoadAttrs(ctx, EditFragmentName, f, fragment.OnClick)
}

func (f *EditFragment) Submit(c *echo.Context, cc *middleware.CustomContext) (fragment.SubmitResult, error) {
	ctx := c.Request().Context()

	var p struct {
		forms.UserEdit
		ID int64 `form:"id" validate:"required"`
	}
	if err := utils.Bind(c, &p); err != nil && errors.Is(err, utils.ErrDecode) {
		return fragment.SubmitInvalid, err
	}

	f.ID = p.ID
	f.form = p.UserEdit
	user, err := utils.Found(cc.Queries.GetUser(ctx, f.ID))
	if err != nil {
		return fragment.SubmitInvalid, err
	}
	if f.form.NewPassword != "" {
		forms.CheckPassword(&f.form.Base, "NewPassword", f.form.NewPassword)
	}
	if f.form.HasErrors() {
		return fragment.SubmitInvalid, nil
	}
	var hash string
	if f.form.NewPassword != "" {
		if hash, err = auth.HashPassword(f.form.NewPassword); err != nil {
			return fragment.SubmitInvalid, fmt.Errorf("hash password: %w", err)
		}
	}

	err = db.WithTx(ctx, cc.Postgres, func(_ pgx.Tx, q *dbx.Queries) error {
		if err := q.UpdateUser(ctx, dbx.UpdateUserParams{ID: f.ID, IsActive: f.form.IsActive}); err != nil {
			return err
		}
		if hash == "" {
			return nil
		}
		changed, err := q.SetUserPassword(ctx, dbx.SetUserPasswordParams{ID: f.ID, PasswordHash: hash})
		if err != nil {
			return err
		}
		// An admin setting their own: keep this session, end the others.
		if me := c.Get("user").(dbx.AuthUser); me.ID == f.ID {
			user.PasswordChangedAt = changed
			return middleware.SaveSessionUser(c, cc, *user)
		}
		return nil
	})
	if err != nil {
		f.dbErr = fragment.LogError(ctx, messages.Failed("save the user"), err)
		return fragment.SubmitInvalid, nil
	}

	cc.HTMXRefresh()
	return fragment.SubmitOK, nil
}

var (
	_ fragment.Component        = (*EditFragment)(nil)
	_ fragment.MutableComponent = (*EditFragment)(nil)
)
