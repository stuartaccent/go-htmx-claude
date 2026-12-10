package middleware

import (
	"echo.go.dev/pkg/auth"

	"github.com/labstack/echo/v5"
)

// HasPermission middleware function to ensure the user has the required
// permission. It is CustomContext.HasPerm, the same check fragments and
// templates (auth.CtxHasPerm, SiteAction.Allowed) use, so a route never
// refuses what its page shows as allowed: System Admin always passes, and a
// combined mask means any one of its permissions.
// A refusal is echo.ErrForbidden, so the error handler shows the app's
// error page rather than an empty 403.
// Ensure the user is Authenticated before using this middleware.
func HasPermission(permission auth.Permission) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			cc := c.Get("custom_context").(*CustomContext)
			if !cc.HasPerm(c.Request().Context(), permission) {
				return echo.ErrForbidden
			}

			return next(c)
		}
	}
}
