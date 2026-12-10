package user

import (
	"context"
	"errors"
	"io"

	"echo.go.dev/pkg/auth"
	"echo.go.dev/pkg/middleware"
	"echo.go.dev/pkg/storage/db/dbx"
	"echo.go.dev/pkg/ui/forms"
	"echo.go.dev/pkg/ui/fragment"
	"echo.go.dev/pkg/ui/messages"
	"echo.go.dev/pkg/utils"
	"github.com/a-h/templ"
	"github.com/labstack/echo/v5"
)

// PermissionsEditFragmentName is the name this fragment is registered under
// (see Register in pkg/ui/fragments/user/register.go).
const PermissionsEditFragmentName = "UserPermissionsEdit"

// PermissionsEditFragment is the pencil-edit card for a user's permissions.
// ID is populated from the hx-vals data by FragmentHandler.Load.
type PermissionsEditFragment struct {
	ID int64 `json:"id" validate:"required"`

	perms auth.Permission
	dbErr string
}

func (f *PermissionsEditFragment) Load(ctx context.Context, cc *middleware.CustomContext) error {
	user, err := utils.Found(cc.Queries.GetUser(ctx, f.ID))
	if err != nil {
		return err
	}
	f.perms = auth.Permission(user.Permissions)
	return nil
}

func (f *PermissionsEditFragment) Render(ctx context.Context, w io.Writer) error {
	return fragment.WithError(f.view(), f.dbErr).Render(ctx, w)
}

// LoadAttrs returns the hx-post/hx-vals attributes to load this fragment's
// edit form via actions.FragmentLoad, spread onto the pencil button:
// { someFragment.LoadAttrs(ctx)... }. Opened by a click, not eagerly on render.
func (f PermissionsEditFragment) LoadAttrs(ctx context.Context) templ.Attributes {
	return fragment.LoadAttrs(ctx, PermissionsEditFragmentName, f, fragment.OnClick)
}

func (f *PermissionsEditFragment) Submit(c *echo.Context, cc *middleware.CustomContext) (fragment.SubmitResult, error) {
	ctx := c.Request().Context()

	var p struct {
		forms.UserPermissions
		ID int64 `form:"id" validate:"required"`
	}
	if err := utils.Bind(c, &p); err != nil && errors.Is(err, utils.ErrDecode) {
		return fragment.SubmitInvalid, err
	}

	perms, err := auth.Mask(p.Permissions)
	if err != nil {
		return fragment.SubmitInvalid, echo.ErrBadRequest.Wrap(err)
	}
	f.ID = p.ID
	f.perms = perms
	if p.HasErrors() {
		return fragment.SubmitInvalid, nil
	}

	if err := cc.Queries.UpdateUserPermissions(ctx, dbx.UpdateUserPermissionsParams{
		ID:          p.ID,
		Permissions: int64(perms),
	}); err != nil {
		f.dbErr = fragment.LogError(ctx, messages.Failed("save the permissions"), err)
		return fragment.SubmitInvalid, nil
	}

	cc.HTMXRefresh()
	return fragment.SubmitOK, nil
}

var (
	_ fragment.Component        = (*PermissionsEditFragment)(nil)
	_ fragment.MutableComponent = (*PermissionsEditFragment)(nil)
)
