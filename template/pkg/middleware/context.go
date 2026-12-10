package middleware

import (
	"context"
	"encoding/json"

	"fmt"

	"echo.go.dev/pkg/actions"
	"echo.go.dev/pkg/auth"
	"echo.go.dev/pkg/storage/db/dbx"
	"github.com/a-h/templ"
	"github.com/gorilla/sessions"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo-contrib/v5/session"
	"github.com/labstack/echo/v5"
)

type CustomContext struct {
	*echo.Context
	Postgres *pgxpool.Pool
	Queries  *dbx.Queries
	Session  *sessions.Session
}

func (c *CustomContext) RenderComponent(ctx context.Context, statusCode int, t templ.Component) error {
	buf := templ.GetBuffer()
	defer templ.ReleaseBuffer(buf)

	tCtx := actions.WithPath(ctx, c.Request().URL.Path)
	tCtx = auth.WithHasPerm(tCtx, c.HasPerm)
	if ok, set := c.Get(editableKey).(bool); set {
		tCtx = auth.WithEditable(tCtx, ok)
	}

	if err := t.Render(tCtx, buf); err != nil {
		return fmt.Errorf("render component: %w", err)
	}

	return c.HTMLBlob(statusCode, buf.Bytes())
}

const editableKey = "editable"

// SetEditable records, for a page about one record, whether the user may
// edit that record: its buttons that open edit dialogs render only if so
// (fragment.CanOpen). The page's loader sets it, having the record.
func (c *CustomContext) SetEditable(ok bool) {
	c.Set(editableKey, ok)
}

func (c *CustomContext) HasPerm(ctx context.Context, p auth.Permission) bool {
	user, ok := c.Get("user").(dbx.AuthUser)
	if !ok {
		return false
	}
	return auth.Allows(auth.Permission(user.Permissions), p)
}

func (c *CustomContext) IsHTMXRequest() bool {
	return c.Request().Header.Get("HX-Request") == "true"
}

type HTMXLocation struct {
	Path   string `json:"path"`
	Push   string `json:"push,omitempty"`
	Target string `json:"target,omitempty"`
	Select string `json:"select,omitempty"`
	Swap   string `json:"swap,omitempty"`
}

func (c *CustomContext) HTMXLocation(loc HTMXLocation) {
	b, err := json.Marshal(loc)
	if err != nil {
		return
	}
	c.Response().Header().Set("HX-Location", string(b))
}

func (c *CustomContext) HTMXRedirect(url string) {
	c.Response().Header().Set("HX-Redirect", url)
}

func (c *CustomContext) HTMXRefresh() {
	c.Response().Header().Set("HX-Refresh", "true")
}

func (c *CustomContext) HTMXTrigger(content string) {
	c.Response().Header().Set("HX-Trigger", content)
}

// Context middleware func to define a custom context.
func Context(postgres *pgxpool.Pool) echo.MiddlewareFunc {
	queries := dbx.New(postgres)

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			sess, err := session.Get("session", c)
			if err != nil {
				sess.Options.MaxAge = -1
				if err := sess.Save(c.Request(), c.Response()); err != nil {
					return fmt.Errorf("save session after get failure: %w", err)
				}
			}

			cc := &CustomContext{
				Context:  c,
				Postgres: postgres,
				Queries:  queries,
				Session:  sess,
			}
			c.Set("custom_context", cc)
			return next(c)
		}
	}
}
