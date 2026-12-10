package user

import (
	"context"
	"errors"
	"fmt"
	"io"

	"echo.go.dev/pkg/actions"
	"echo.go.dev/pkg/auth"
	"echo.go.dev/pkg/middleware"
	"echo.go.dev/pkg/storage/db"
	"echo.go.dev/pkg/storage/db/dbx"
	"echo.go.dev/pkg/ui/forms"
	"echo.go.dev/pkg/ui/fragment"
	"echo.go.dev/pkg/ui/messages"
	"echo.go.dev/pkg/utils"
	"github.com/a-h/templ"
	"github.com/labstack/echo/v5"
)

// CreateFragmentName is the name this fragment is registered under (see
// Register in pkg/ui/fragments/user/register.go).
const CreateFragmentName = "UserCreate"

// CreateFragment is the dialog adding a user, who signs in with their email
// and the password given here. They start with no permissions. A save opens
// the new user.
type CreateFragment struct {
	form  forms.UserCreate
	dbErr string
}

func (f *CreateFragment) Load(context.Context, *middleware.CustomContext) error {
	return nil
}

func (f *CreateFragment) Render(ctx context.Context, w io.Writer) error {
	return fragment.WithError(f.view(), f.dbErr).Render(ctx, w)
}

// LoadAttrs is spread onto the list's Add button alongside hx-target="#dialog".
func (f CreateFragment) LoadAttrs(ctx context.Context) templ.Attributes {
	return fragment.LoadAttrs(ctx, CreateFragmentName, f, fragment.OnClick)
}

func (f *CreateFragment) Submit(c *echo.Context, cc *middleware.CustomContext) (fragment.SubmitResult, error) {
	ctx := c.Request().Context()
	if err := utils.Bind(c, &f.form); err != nil && errors.Is(err, utils.ErrDecode) {
		return fragment.SubmitInvalid, err
	}
	forms.CheckPassword(&f.form.Base, "Password", f.form.Password)
	if f.form.HasErrors() {
		return fragment.SubmitInvalid, nil
	}
	hash, err := auth.HashPassword(f.form.Password)
	if err != nil {
		return fragment.SubmitInvalid, fmt.Errorf("hash password: %w", err)
	}
	user, err := cc.Queries.CreateUser(ctx, dbx.CreateUserParams{
		Name:         f.form.Name,
		Email:        f.form.Email,
		PasswordHash: hash,
	})
	switch {
	case db.Violates(err, "auth_user_email_key"):
		f.form.AddError("Email", "Another user has this email.")
		return fragment.SubmitInvalid, nil
	case err != nil:
		f.dbErr = fragment.LogError(ctx, messages.Failed("add the user"), err)
		return fragment.SubmitInvalid, nil
	}
	cc.HTMXRedirect(actions.UserDetail.Reverse(user.ID))
	return fragment.SubmitOK, nil
}

var (
	_ fragment.Component        = (*CreateFragment)(nil)
	_ fragment.MutableComponent = (*CreateFragment)(nil)
)
