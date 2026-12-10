package settings

import (
	"context"
	"errors"
	"fmt"
	"io"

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

// GeneralFragmentName is the name this fragment is registered under (see
// Register in pkg/ui/fragments/settings/register.go).
const GeneralFragmentName = "SettingsGeneral"

// GeneralFragment is the edit dialog for the site name and support email. A
// save refreshes the page; other open pages show the new values once
// they're next loaded.
type GeneralFragment struct {
	form  forms.AppSettings
	dbErr string
}

func (f *GeneralFragment) Load(ctx context.Context, cc *middleware.CustomContext) error {
	s, err := cc.Queries.GetAppSettings(ctx)
	if err != nil {
		return fmt.Errorf("get app settings: %w", err)
	}
	f.form.SiteName = s.SiteName
	f.form.SupportEmail = s.SupportEmail.String
	return nil
}

func (f *GeneralFragment) Render(ctx context.Context, w io.Writer) error {
	return fragment.WithError(f.view(), f.dbErr).Render(ctx, w)
}

// LoadAttrs is spread onto the card's pencil alongside hx-target="#dialog".
func (f GeneralFragment) LoadAttrs(ctx context.Context) templ.Attributes {
	return fragment.LoadAttrs(ctx, GeneralFragmentName, f, fragment.OnClick)
}

func (f *GeneralFragment) Submit(c *echo.Context, cc *middleware.CustomContext) (fragment.SubmitResult, error) {
	ctx := c.Request().Context()
	if err := utils.Bind(c, &f.form); err != nil && errors.Is(err, utils.ErrDecode) {
		return fragment.SubmitInvalid, err
	}
	if f.form.HasErrors() {
		return fragment.SubmitInvalid, nil
	}
	err := cc.Queries.UpdateAppSettings(ctx, dbx.UpdateAppSettingsParams{
		SiteName:     f.form.SiteName,
		SupportEmail: forms.OptText(f.form.SupportEmail),
	})
	switch {
	case db.Violates(err, "app_settings_site_name_not_blank"):
		f.form.AddError("SiteName", "Is required")
		return fragment.SubmitInvalid, nil
	case err != nil:
		f.dbErr = fragment.LogError(ctx, messages.Failed("save the settings"), err)
		return fragment.SubmitInvalid, nil
	}
	cc.HTMXRefresh()
	return fragment.SubmitOK, nil
}

var (
	_ fragment.Component        = (*GeneralFragment)(nil)
	_ fragment.MutableComponent = (*GeneralFragment)(nil)
)
