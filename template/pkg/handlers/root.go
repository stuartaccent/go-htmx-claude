package handlers

import (
	"context"
	"net/http"
	"time"

	"echo.go.dev/pkg/core"
	"echo.go.dev/pkg/middleware"
	"echo.go.dev/pkg/storage/db/dbx"
	"echo.go.dev/pkg/ui/pages"
	"github.com/labstack/echo/v5"
)

type RootHandler struct {
	app *core.Application
}

func NewRootHandler(app *core.Application) *RootHandler {
	return &RootHandler{app: app}
}

func (h *RootHandler) Home(c *echo.Context) error {
	cc := c.Get("custom_context").(*middleware.CustomContext)
	ctx := c.Request().Context()
	page := h.getPage(c)
	return cc.RenderComponent(
		ctx,
		http.StatusOK,
		pages.RootPage(page),
	)
}

// Health answers 200 while the database answers, else 503. The 503 is
// returned, not an error, so an outage doesn't send Sentry an event per probe.
func (h *RootHandler) Health(c *echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 2*time.Second)
	defer cancel()
	if err := h.app.DB.Ping(ctx); err != nil {
		return c.String(http.StatusServiceUnavailable, "database unavailable")
	}
	return c.String(http.StatusOK, "ok")
}

func (h *RootHandler) getPage(c *echo.Context) pages.Page {
	loggedIn := c.Get("user").(dbx.AuthUser)
	return *pages.NewPage("Home").WithUser(&loggedIn)
}
