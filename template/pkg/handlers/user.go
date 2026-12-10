package handlers

import (
	"errors"
	"fmt"
	"net/http"

	"echo.go.dev/pkg/actions"
	"echo.go.dev/pkg/auth"
	"echo.go.dev/pkg/core"
	"echo.go.dev/pkg/middleware"
	"echo.go.dev/pkg/storage/db/dbx"
	"echo.go.dev/pkg/ui/components"
	"echo.go.dev/pkg/ui/forms"
	"echo.go.dev/pkg/ui/messages"
	"echo.go.dev/pkg/ui/pages"
	"echo.go.dev/pkg/ui/partials"
	"echo.go.dev/pkg/utils"
	"github.com/a-h/templ"
	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v5"
)

type UserHandler struct {
	app *core.Application
}

func NewUserHandler(app *core.Application) *UserHandler {
	return &UserHandler{app: app}
}

func (h *UserHandler) List(c *echo.Context) error {
	cc := c.Get("custom_context").(*middleware.CustomContext)
	ctx := c.Request().Context()
	var p struct {
		Search string `query:"search"`
	}
	if err := utils.Bind(c, &p); err != nil {
		return echo.ErrBadRequest.Wrap(fmt.Errorf("invalid parameters: %w", err))
	}
	users, err := cc.Queries.GetUsers(ctx, dbx.GetUsersParams{
		Terms:   utils.SearchTerms(p.Search),
		MaxRows: utils.ListLimit(),
	})
	if err != nil {
		return fmt.Errorf("get users: %w", err)
	}
	users, more := utils.Capped(users)
	page := h.getListPage(c)
	return cc.RenderComponent(
		ctx,
		http.StatusOK,
		pages.UserList(page, users, more, p.Search),
	)
}

func (h *UserHandler) Detail(c *echo.Context) error {
	cc := c.Get("custom_context").(*middleware.CustomContext)
	ctx := c.Request().Context()
	user, err := h.getUser(c)
	if err != nil {
		return err
	}
	page := h.getPage(c, user)
	return cc.RenderComponent(
		ctx,
		http.StatusOK,
		pages.UserDetails(page, *user),
	)
}

func (h *UserHandler) Permissions(c *echo.Context) error {
	cc := c.Get("custom_context").(*middleware.CustomContext)
	ctx := c.Request().Context()
	user, err := h.getUser(c)
	if err != nil {
		return err
	}
	page := h.getPage(c, user)
	return cc.RenderComponent(
		ctx,
		http.StatusOK,
		pages.UserPermissions(page, *user),
	)
}

// Profile is the signed-in user's own page.
func (h *UserHandler) Profile(c *echo.Context) error {
	cc := c.Get("custom_context").(*middleware.CustomContext)
	ctx := c.Request().Context()
	loggedIn := c.Get("user").(dbx.AuthUser)
	crumb := []pages.PageUrl{
		{Title: "Home", Action: actions.Home},
		{Title: "Profile", Action: actions.Profile},
	}
	page := *pages.NewPage(loggedIn.Name).
		WithUser(&loggedIn).
		WithBreadcrumb(crumb...)
	return cc.RenderComponent(
		ctx,
		http.StatusOK,
		pages.Profile(page, loggedIn),
	)
}

// ProfilePassword changes the signed-in user's password once the current
// one checks out. Their other sessions end; this one carries on.
func (h *UserHandler) ProfilePassword(c *echo.Context) error {
	cc := c.Get("custom_context").(*middleware.CustomContext)
	ctx := c.Request().Context()
	user := c.Get("user").(dbx.AuthUser)

	var form forms.PasswordChange
	if err := utils.Bind(c, &form); err != nil && errors.Is(err, utils.ErrDecode) {
		return echo.ErrBadRequest.Wrap(err)
	}
	if !auth.CheckPassword(user.PasswordHash, form.Current) {
		form.AddError("Current", "Wrong password")
	}
	forms.CheckPassword(&form.Base, "New", form.New)
	if form.Confirm != form.New {
		form.AddError("Confirm", "Doesn't match the new password")
	}
	if form.HasErrors() {
		return cc.RenderComponent(ctx, http.StatusOK, pages.ProfilePasswordForm(form))
	}

	hash, err := auth.HashPassword(form.New)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	changed, err := cc.Queries.ChangeUserPassword(ctx, dbx.ChangeUserPasswordParams{ID: user.ID, PasswordHash: hash, CheckedHash: user.PasswordHash})
	if errors.Is(err, pgx.ErrNoRows) { // an admin set a new one meanwhile
		form.AddError("Current", "Wrong password")
		return cc.RenderComponent(ctx, http.StatusOK, pages.ProfilePasswordForm(form))
	}
	toast := components.AlertSuccess("Password changed.")
	if err == nil {
		user.PasswordChangedAt = changed
		err = middleware.SaveSessionUser(c, cc, user)
	}
	if err != nil {
		h.app.Logger.Error("change password", "err", err)
		toast = components.AlertError(messages.Failed("change your password"))
	}
	return cc.RenderComponent(ctx, http.StatusOK, templ.Join(pages.ProfilePasswordForm(forms.PasswordChange{}), toast))
}

func (h *UserHandler) getUser(c *echo.Context) (*dbx.AuthUser, error) {
	cc := c.Get("custom_context").(*middleware.CustomContext)
	ctx := c.Request().Context()
	var p struct {
		ID int64 `param:"id" validate:"required"`
	}
	if err := utils.Bind(c, &p); err != nil {
		return nil, echo.ErrBadRequest.Wrap(fmt.Errorf("invalid parameters: %w", err))
	}
	return utils.Found(cc.Queries.GetUser(ctx, p.ID))
}

func (h *UserHandler) getPage(c *echo.Context, user *dbx.AuthUser) pages.Page {
	loggedIn := c.Get("user").(dbx.AuthUser)
	crumb := []pages.PageUrl{
		{Title: "Home", Action: actions.Home},
		{Title: "Users", Action: actions.UsersList},
		{Title: user.Name, Action: actions.UserDetail, Args: []any{user.ID}},
	}
	nav := pages.PageNav{
		Sections: []pages.PageNavSection{
			{
				Title: "User",
				Items: []pages.PageUrl{
					{Title: "Details", Action: actions.UserDetail, Args: []any{user.ID}},
					{Title: "Permissions", Action: actions.UserPermissions, Args: []any{user.ID}},
				},
			},
		},
	}
	return *pages.NewPage(user.Name).
		WithUser(&loggedIn).
		WithHeaderIntro(partials.UserHeader(*user)).
		WithBreadcrumb(crumb...).
		WithNavigation(nav)
}

func (h *UserHandler) getListPage(c *echo.Context) pages.Page {
	loggedIn := c.Get("user").(dbx.AuthUser)
	crumb := []pages.PageUrl{
		{Title: "Home", Action: actions.Home},
		{Title: "Users", Action: actions.UsersList},
	}
	nav := pages.PageNav{
		Sections: []pages.PageNavSection{
			{
				Title: "Users",
				Items: []pages.PageUrl{
					{Title: "Search", Action: actions.UsersList},
				},
			},
		},
	}
	return *pages.NewPage("Users").
		WithUser(&loggedIn).
		WithBreadcrumb(crumb...).
		WithNavigation(nav)
}
