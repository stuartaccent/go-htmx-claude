package router

import (
	"time"

	"echo.go.dev/pkg/actions"
	"echo.go.dev/pkg/core"
	"echo.go.dev/pkg/handlers"
	"echo.go.dev/pkg/middleware"
	"echo.go.dev/pkg/ui/fragments"
	echomw "github.com/labstack/echo/v5/middleware"
)

func Router(app *core.Application) {
	router := app.Echo.Group("")

	fragments.Register()

	var (
		root     = handlers.NewRootHandler(app)
		auth     = handlers.NewAuthHandler(app)
		fragment = handlers.NewFragmentHandler(app)
		rule     = handlers.NewRuleHandler(app)
		settings = handlers.NewSettingsHandler(app)
		user     = handlers.NewUserHandler(app)
	)

	var openRoutes = []actions.SiteRoute{
		actions.Health.Bind(root.Health),
		// Auth
		actions.AuthGettingStarted.Bind(auth.GettingStarted),
		limited(actions.AuthSignIn.Bind(auth.SignIn)),
	}

	for _, sr := range openRoutes {
		if _, err := router.AddRoute(sr.Route); err != nil {
			panic(err)
		}
	}

	var protectedRoutes = []actions.SiteRoute{
		// Home
		actions.Home.Bind(root.Home),
		// Fragments
		actions.FragmentLoad.Bind(fragment.Load),
		actions.FragmentSubmit.Bind(fragment.Submit),
		// Auth
		actions.AuthLogout.Bind(auth.Logout),
		// Business rules
		actions.RuleList.Bind(rule.List),
		actions.RuleDetail.Bind(rule.Detail),
		// Settings
		actions.Settings.Bind(settings.Show),
		// Users
		actions.UsersList.Bind(user.List),
		actions.UserDetail.Bind(user.Detail),
		actions.UserPermissions.Bind(user.Permissions),
		actions.Profile.Bind(user.Profile),
		actions.ProfilePassword.Bind(user.ProfilePassword),
	}

	for _, sr := range protectedRoutes {
		sr.Route.Middlewares = append(sr.Route.Middlewares, middleware.Authenticated())
		if sr.Permission != 0 {
			sr.Route.Middlewares = append(sr.Route.Middlewares, middleware.HasPermission(sr.Permission))
		}
		if _, err := router.AddRoute(sr.Route); err != nil {
			panic(err)
		}
	}
}

// limited limits a signed-out form's route per client IP, to slow down
// password guessing: 10 tries, then one every 6 seconds.
// shortcut: the count is per app process, so N instances allow N times as
// many; move it to a shared store (Postgres) if the app runs on several.
func limited(sr actions.SiteRoute) actions.SiteRoute {
	store := echomw.NewRateLimiterMemoryStoreWithConfig(echomw.RateLimiterMemoryStoreConfig{
		Rate: 1.0 / 6, Burst: 10, ExpiresIn: 10 * time.Minute,
	})
	sr.Route.Middlewares = append(sr.Route.Middlewares, echomw.RateLimiter(store))
	return sr
}
