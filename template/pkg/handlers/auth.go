package handlers

import (
	"errors"
	"fmt"
	"net/http"

	"echo.go.dev/pkg/actions"
	"echo.go.dev/pkg/auth"
	"echo.go.dev/pkg/core"
	"echo.go.dev/pkg/middleware"
	"echo.go.dev/pkg/ui/forms"
	"echo.go.dev/pkg/ui/pages"
	"echo.go.dev/pkg/utils"
	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v5"
)

type AuthHandler struct {
	app *core.Application
}

func NewAuthHandler(app *core.Application) *AuthHandler {
	return &AuthHandler{app: app}
}

func (h *AuthHandler) GettingStarted(c *echo.Context) error {
	cc := c.Get("custom_context").(*middleware.CustomContext)
	var params struct {
		Next string `query:"next"`
	}
	_ = utils.Bind(c, &params)
	next, _ := utils.SafeNextPath(params.Next)
	return cc.RenderComponent(c.Request().Context(), http.StatusOK, pages.GettingStarted(forms.SignIn{Next: next}))
}

// SignIn signs in with an email and password, and returns to next (if it's
// a safe path) or home. A wrong email or password re-shows the page with one
// message for both, in the same time, so it doesn't say who has an account.
func (h *AuthHandler) SignIn(c *echo.Context) error {
	cc := c.Get("custom_context").(*middleware.CustomContext)
	ctx := c.Request().Context()

	var form forms.SignIn
	if err := utils.Bind(c, &form); err != nil && errors.Is(err, utils.ErrDecode) {
		return echo.ErrBadRequest.Wrap(err)
	}
	form.Next, _ = utils.SafeNextPath(form.Next)

	user, err := cc.Queries.GetSignInUser(ctx, form.Email)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("get sign-in user: %w", err)
	}
	if !auth.CheckPassword(user.PasswordHash, form.Password) {
		form.Password = ""
		form.AddError("Password", "Email or password is wrong")
		return cc.RenderComponent(ctx, http.StatusOK, pages.GettingStarted(form))
	}

	if err := cc.Queries.UpdateLastLogin(ctx, user.ID); err != nil {
		return fmt.Errorf("update last login: %w", err)
	}
	// A password changed since it was checked has a later stamp, so this
	// session ends on its first request.
	if err := middleware.SaveSessionUser(c, cc, user); err != nil {
		return fmt.Errorf("save session: %w", err)
	}

	redirectTo := actions.Home.Reverse()
	if form.Next != "" {
		redirectTo = form.Next
	}
	return c.Redirect(http.StatusFound, redirectTo)
}

func (h *AuthHandler) Logout(c *echo.Context) error {
	cc := c.Get("custom_context").(*middleware.CustomContext)

	cc.Session.Options.MaxAge = -1
	if err := cc.Session.Save(c.Request(), c.Response()); err != nil {
		return fmt.Errorf("clear session: %w", err)
	}

	// Redirect to the login page. A boosted click gets a full page load, so
	// the signed-in body (its Alpine state) goes with it.
	url := actions.AuthGettingStarted.Reverse()
	if cc.IsHTMXRequest() {
		cc.HTMXRedirect(url)
		return c.NoContent(http.StatusNoContent)
	}
	return c.Redirect(http.StatusFound, url)
}
