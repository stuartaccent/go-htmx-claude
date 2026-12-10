package actions

import (
	"context"
	"net/http"

	"github.com/labstack/echo/v5"

	"echo.go.dev/pkg/auth"
	"github.com/a-h/templ"
)

var (
	Home = SiteAction{
		Method: http.MethodGet,
		Path:   "/",
	}
	// Health is for load balancers and container checks: open, no page.
	Health = SiteAction{
		Method: http.MethodGet,
		Path:   "/healthz",
	}
	FragmentLoad = SiteAction{
		Method: http.MethodPost,
		Path:   "/fragments/load",
	}
	FragmentSubmit = SiteAction{
		Method: http.MethodPost,
		Path:   "/fragments/submit",
	}
	AuthGettingStarted = SiteAction{
		Method: http.MethodGet,
		Path:   "/auth/getting-started",
	}
	// AuthLogout is a POST, so another site can't sign a user out with a link
	// or an image (a GET would carry the session cookie).
	AuthLogout = SiteAction{
		Method: http.MethodPost,
		Path:   "/auth/logout",
	}
	// AuthSignIn is the sign-in form's post (rate limited, see router.limited).
	AuthSignIn = SiteAction{
		Method: http.MethodPost,
		Path:   "/auth/sign-in",
	}
	// Business rules
	RuleList = SiteAction{
		Method:     http.MethodGet,
		Path:       "/rules",
		Permission: auth.PermSystemAdmin,
	}
	RuleDetail = SiteAction{
		Method:     http.MethodGet,
		Path:       "/rules/:file",
		Permission: auth.PermSystemAdmin,
	}
	// Settings
	Settings = SiteAction{
		Method:     http.MethodGet,
		Path:       "/settings",
		Permission: auth.PermSystemAdmin,
	}
	// Users
	UsersList = SiteAction{
		Method:     http.MethodGet,
		Path:       "/users",
		Permission: auth.PermSystemAdmin,
	}
	UserDetail = SiteAction{
		Method:     http.MethodGet,
		Path:       "/users/:id",
		Permission: auth.PermSystemAdmin,
	}
	UserPermissions = SiteAction{
		Method:     http.MethodGet,
		Path:       "/users/:id/permissions",
		Permission: auth.PermSystemAdmin,
	}
	// The signed-in user's own page: anyone signed in.
	Profile = SiteAction{
		Method: http.MethodGet,
		Path:   "/profile",
	}
	// ProfilePassword changes the signed-in user's own password.
	ProfilePassword = SiteAction{
		Method: http.MethodPost,
		Path:   "/profile/password",
	}
)

type pathKey struct{}

// WithPath stores the current request path read by CtxPath.
func WithPath(ctx context.Context, path string) context.Context {
	return context.WithValue(ctx, pathKey{}, path)
}

// CtxPath returns the request path stored by WithPath.
func CtxPath(ctx context.Context) (string, bool) {
	path, ok := ctx.Value(pathKey{}).(string)
	return path, ok
}

type SiteAction struct {
	echo.Route
	Permission auth.Permission
}

func (a SiteAction) Allowed(ctx context.Context) bool {
	hasPerm, ok := auth.CtxHasPermFunc(ctx)
	if !ok {
		return false
	}
	if a.Permission == 0 {
		return true
	}
	return hasPerm(ctx, a.Permission)
}

func (a SiteAction) SafeURL(ctx context.Context, args ...any) templ.SafeURL {
	return templ.SafeURL(a.ToRouteInfo(nil).Reverse(args...))
}

func (a SiteAction) Reverse(args ...any) string {
	return a.ToRouteInfo(nil).Reverse(args...)
}

type SiteRoute struct {
	echo.Route
	Permission auth.Permission
}

func (a SiteAction) Bind(h echo.HandlerFunc) SiteRoute {
	r := a.Route
	r.Handler = h
	return SiteRoute{Route: r, Permission: a.Permission}
}
