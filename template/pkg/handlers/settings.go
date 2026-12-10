package handlers

import (
	"fmt"
	"net/http"

	"echo.go.dev/pkg/actions"
	"echo.go.dev/pkg/core"
	"echo.go.dev/pkg/middleware"
	"echo.go.dev/pkg/storage/db/dbx"
	"echo.go.dev/pkg/ui/pages"
	"github.com/labstack/echo/v5"
)

// SettingsHandler serves the Settings page, from the one seeded settings
// row. System Admins only (see the action).
type SettingsHandler struct {
	app *core.Application
}

func NewSettingsHandler(app *core.Application) *SettingsHandler {
	return &SettingsHandler{app: app}
}

func (h *SettingsHandler) Show(c *echo.Context) error {
	cc := c.Get("custom_context").(*middleware.CustomContext)
	ctx := c.Request().Context()
	s, err := cc.Queries.GetAppSettings(ctx)
	if err != nil {
		return fmt.Errorf("get app settings: %w", err)
	}
	return cc.RenderComponent(
		ctx,
		http.StatusOK,
		pages.Settings(h.getPage(c), s),
	)
}

func (h *SettingsHandler) getPage(c *echo.Context) pages.Page {
	loggedIn := c.Get("user").(dbx.AuthUser)
	crumb := []pages.PageUrl{
		{Title: "Home", Action: actions.Home},
		{Title: "Settings", Action: actions.Settings},
	}
	return *pages.NewPage("Settings").
		WithUser(&loggedIn).
		WithBreadcrumb(crumb...)
}
