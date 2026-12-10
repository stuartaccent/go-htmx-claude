package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"

	"echo.go.dev/pkg/core"
	"echo.go.dev/pkg/middleware"
	"echo.go.dev/pkg/ui/fragment"
	"echo.go.dev/pkg/utils"
	"github.com/a-h/templ"
	"github.com/labstack/echo/v5"
)

type FragmentHandler struct {
	app *core.Application
}

func NewFragmentHandler(app *core.Application) *FragmentHandler {
	return &FragmentHandler{app: app}
}

type fragmentEnvelope struct {
	Component string `form:"component" validate:"required"`
	Data      string `form:"data"`
}

// Load is the single dispatch handler behind actions.FragmentLoad. It looks
// up a fragment.Component by name, populates it from the request's "data"
// field, and renders it through the same cc.RenderComponent path every
// other handler uses, so auth.CtxHasPerm / current-path context logic in
// templates keeps working unchanged.
//
// After the JSON "data" decode, it also runs an ordinary utils.Bind pass
// over comp so any form:"..."-tagged fields are picked up straight from the
// request -- values that can't ride the one-time "data" blob the way a
// fragment's fixed identity fields do: a live search box that reposts on
// every keystroke, or the form-only Reload flag a dialog's inner list posts
// to reload itself bare. Op fragments' identity fields carry both tags, so
// the bind reads back the same values the data blob set.
func (h *FragmentHandler) Load(c *echo.Context) error {
	cc := c.Get("custom_context").(*middleware.CustomContext)
	ctx := c.Request().Context()

	var envelope fragmentEnvelope
	if err := utils.Bind(c, &envelope); err != nil {
		return echo.ErrBadRequest.Wrap(fmt.Errorf("bind fragment envelope: %w", err))
	}
	c.Set("fragment", envelope.Component)

	reg, ok := fragment.Lookup(envelope.Component)
	if !ok {
		return echo.ErrNotFound.Wrap(fmt.Errorf("fragment component %q not registered", envelope.Component))
	}
	if reg.LoadPermission != 0 && !cc.HasPerm(ctx, reg.LoadPermission) {
		return echo.ErrForbidden
	}

	comp := reg.Factory()
	if envelope.Data != "" {
		if err := json.Unmarshal([]byte(envelope.Data), comp); err != nil {
			return echo.ErrBadRequest.Wrap(fmt.Errorf("decode fragment %q data: %w", envelope.Component, err))
		}
	}
	if err := utils.Bind(c, comp); err != nil {
		return echo.ErrBadRequest.Wrap(fmt.Errorf("bind fragment %q form fields: %w", envelope.Component, err))
	}

	if err := comp.Load(ctx, cc); err != nil {
		return err
	}
	editable, err := canEdit(ctx, cc, reg, comp)
	if err != nil {
		return err
	}
	if h.app.Config.Server.Debug && !editable {
		// For the smoke test, which fails a read-only fragment that still
		// renders a save.
		cc.Response().Header().Set("X-Fragment-Read-Only", "true")
	}
	return cc.RenderComponent(
		fragment.WithEditable(ctx, editable),
		http.StatusOK,
		h.marked(cc, envelope.Component, comp),
	)
}

// canEdit reports whether the user may submit the loaded fragment, for
// fragment.Editable: always for one that takes no submits (its openers of
// dialogs check fragment.CanOpen), else its submit permission and, for a
// fragment.Guarded, its own check on the record it loaded.
func canEdit(ctx context.Context, cc *middleware.CustomContext, reg fragment.Registration, comp fragment.Component) (bool, error) {
	if !reg.Mutable() {
		return true, nil
	}
	if !cc.HasPerm(ctx, reg.SubmitPerm()) {
		return false, nil
	}
	if g, ok := comp.(fragment.Guarded); ok {
		return g.CanEdit(ctx, cc)
	}
	return true, nil
}

// Submit is the dispatch handler behind actions.FragmentSubmit. It looks up
// a fragment.Component by name (the request's only generic field --
// everything else is bound by the component's own Submit, since the
// submitted fields are ordinary form fields the browser already sends),
// requires it to implement fragment.MutableComponent, and either responds
// with no body (success -- Submit already fired any trigger) or re-renders
// the component (validation/business failure).
func (h *FragmentHandler) Submit(c *echo.Context) error {
	cc := c.Get("custom_context").(*middleware.CustomContext)
	ctx := c.Request().Context()

	var envelope struct {
		Component string `form:"component" validate:"required"`
	}
	if err := utils.Bind(c, &envelope); err != nil {
		return echo.ErrBadRequest.Wrap(fmt.Errorf("bind fragment submit envelope: %w", err))
	}
	c.Set("fragment", envelope.Component)

	reg, ok := fragment.Lookup(envelope.Component)
	if !ok {
		return echo.ErrNotFound.Wrap(fmt.Errorf("fragment component %q not registered", envelope.Component))
	}

	comp := reg.Factory()
	mutable, ok := comp.(fragment.MutableComponent)
	if !ok {
		return echo.ErrNotFound.Wrap(fmt.Errorf("fragment component %q does not support submission", envelope.Component))
	}

	if perm := reg.SubmitPerm(); perm != 0 && !cc.HasPerm(ctx, perm) {
		return echo.ErrForbidden
	}

	result, err := mutable.Submit(c, cc)
	if err != nil {
		return err
	}
	if result == fragment.SubmitOK {
		return cc.NoContent(http.StatusOK)
	}
	// Re-rendered after a submit the user was allowed to make.
	return cc.RenderComponent(
		fragment.WithEditable(ctx, true),
		http.StatusOK,
		h.marked(cc, envelope.Component, mutable),
	)
}

// marked labels a fragment response in debug mode so whoever is styling the
// page can find the code behind any piece of it: an X-Fragment response
// header (visible in the browser's Network tab) and an HTML comment (visible
// in the Elements panel). Outside debug it adds nothing, so Go type names
// stay out of production responses --
// <!-- fragment: AttributeAssignGlobal (pkg/ui/fragments/attribute.AssignGlobalFragment) -->
//
// The comment goes just inside the response's first element, not before
// it: a fragment that reloads itself with hx-swap="outerHTML" only replaces
// its element, so a comment in front would pile up on every reload, and
// htmx drops anything outside a dialog's <template hx type="partial">. A
// toast-only response (a failed op) is left unmarked, since its first
// element is swapped out of band into the toaster.
func (h *FragmentHandler) marked(cc *middleware.CustomContext, name string, comp templ.Component) templ.Component {
	if !h.app.Config.Server.Debug {
		return comp
	}
	t := reflect.TypeOf(comp)
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	source := fmt.Sprintf("%s (%s.%s)", name, strings.TrimPrefix(t.PkgPath(), "echo.go.dev/"), t.Name())
	cc.Response().Header().Set("X-Fragment", source)
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		var buf bytes.Buffer
		if err := comp.Render(ctx, &buf); err != nil {
			return err
		}
		out := buf.String()
		if end := firstTagEnd(out); end >= 0 && !strings.Contains(out[:end], "hx-swap-oob") {
			out = out[:end+1] + "<!-- fragment: " + source + " -->" + out[end+1:]
		}
		_, err := io.WriteString(w, out)
		return err
	})
}

// firstTagEnd returns the index of the '>' closing the first start tag in
// html, skipping quoted attribute values (Alpine expressions such as
// x-show="n > 0" contain '>'), or -1 if there is none.
func firstTagEnd(html string) int {
	start := strings.IndexByte(html, '<')
	if start < 0 || strings.HasPrefix(html[start:], "<!") {
		return -1
	}
	var quote byte
	for i := start + 1; i < len(html); i++ {
		switch c := html[i]; {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '>':
			return i
		}
	}
	return -1
}
