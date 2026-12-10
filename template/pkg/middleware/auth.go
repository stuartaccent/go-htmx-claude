package middleware

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"echo.go.dev/pkg/actions"
	"echo.go.dev/pkg/storage/db"
	"echo.go.dev/pkg/storage/db/dbx"
	"echo.go.dev/pkg/utils"
	"github.com/labstack/echo/v5"
)

// The session values for the signed-in user. The session cookie is signed
// and encrypted, so a client can't set them.
const (
	sessionUserKey     = "user_id"
	sessionPasswordKey = "password_changed_at"
)

// SaveSessionUser signs user in on this session, or keeps them signed in
// after changing their own password: the session holds their id and when
// their password last changed, so a later change ends it (setCurrentUser).
func SaveSessionUser(c *echo.Context, cc *CustomContext, user dbx.AuthUser) error {
	cc.Session.Values[sessionUserKey] = user.ID
	cc.Session.Values[sessionPasswordKey] = user.PasswordChangedAt.Time.UnixMicro()
	return cc.Session.Save(c.Request(), c.Response())
}

// Authenticated middleware function to ensure the user is logged in; redirects to login if not.
func Authenticated() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			cc := c.Get("custom_context").(*CustomContext)
			url := loginURL(c.Request())

			if err := setCurrentUser(c, cc); err != nil {
				c.Echo().Logger.Info("REQUEST", "error", err.Error(), "user", "anonymous")
				if cc.IsHTMXRequest() {
					cc.HTMXRedirect(url)
					return c.NoContent(http.StatusNoContent)
				} else {
					return c.Redirect(http.StatusFound, url)
				}
			}

			return next(c)
		}
	}
}

// loginURL builds the getting-started redirect, preserving the page the user
// was on as a "next" query param so login can return them there.
func loginURL(req *http.Request) string {
	base := actions.AuthGettingStarted.Reverse()

	next, ok := nextPath(req)
	if !ok {
		return base
	}

	return base + "?next=" + url.QueryEscape(next)
}

// nextPath picks the page to return to after login. An htmx request's own
// URI is a fragment or status-badge endpoint, not a page, so for those it's
// the page the request came from (HX-Current-URL). Only its path and query
// are kept -- the header is client-supplied, and SafeNextPath then rejects
// anything that isn't a same-origin relative path. Any other non-GET request
// has no page to go back to.
func nextPath(req *http.Request) (string, bool) {
	if req.Header.Get("HX-Request") == "true" {
		raw := req.Header.Get("HX-Current-URL")
		if raw == "" {
			return "", false
		}
		current, err := url.Parse(raw)
		if err != nil {
			return "", false
		}
		return utils.SafeNextPath(current.RequestURI())
	}
	if req.Method != http.MethodGet {
		return "", false
	}
	return utils.SafeNextPath(req.URL.RequestURI())
}

// setCurrentUser sets the current active user in the context.
func setCurrentUser(c *echo.Context, cc *CustomContext) error {
	id, ok := cc.Session.Values[sessionUserKey].(int64)
	changed, ok2 := cc.Session.Values[sessionPasswordKey].(int64)
	if !ok || !ok2 {
		return errors.New("no user in session")
	}

	user, err := cc.Queries.GetSessionUser(c.Request().Context(), id)
	if err != nil {
		return fmt.Errorf("get session user: %w", err)
	}
	// The password has changed since this session began: it has ended.
	if user.PasswordChangedAt.Time.UnixMicro() != changed {
		return errors.New("password changed since sign-in")
	}

	c.Set("user", user)
	// Every query from here on records the user in the audit log.
	c.SetRequest(c.Request().WithContext(db.WithAuditUser(c.Request().Context(), user.ID)))

	return nil
}
