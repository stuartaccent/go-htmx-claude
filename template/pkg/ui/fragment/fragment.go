// Package fragment provides a generic dispatch mechanism for htmx fragments:
// a single POST endpoint (see pkg/handlers/fragment.go) looks up a Component
// by name and lets it load its own data and render itself, instead of every
// fragment needing its own SiteAction + handler + router.go bind. Concrete
// fragments (the Component implementations) live in pkg/ui/fragments.
package fragment

import (
	"context"
	"fmt"

	"echo.go.dev/pkg/auth"
	"echo.go.dev/pkg/middleware"
	"github.com/a-h/templ"
	"github.com/labstack/echo/v5"
)

// Component is a self-loading, self-rendering htmx fragment. A zero-value
// Component must be safe to populate via json.Unmarshal of the request's
// "data" field (see pkg/handlers/fragment.go), after which Load fetches
// whatever it needs and Render draws it (usually by delegating straight to
// an existing templ-generated function).
type Component interface {
	templ.Component
	Load(ctx context.Context, cc *middleware.CustomContext) error
}

// Factory returns a fresh, zero-value Component.
type Factory func() Component

// Registration pairs a factory with optional permission gates, mirroring
// actions.SiteAction.Permission. LoadPermission gates FragmentLoad and
// SubmitPermission gates FragmentSubmit; a fragment without a
// SubmitPermission submits under its LoadPermission, and one with neither
// needs System Admin to submit: every edit needs a permission.
type Registration struct {
	Factory          Factory
	LoadPermission   auth.Permission
	SubmitPermission auth.Permission

	mutable bool
}

// SubmitPerm is the permission a submit needs: SubmitPermission, or
// LoadPermission when none is set.
func (r Registration) SubmitPerm() auth.Permission {
	if r.SubmitPermission != 0 {
		return r.SubmitPermission
	}
	return r.LoadPermission
}

// Mutable reports whether the fragment takes submits (a MutableComponent).
func (r Registration) Mutable() bool {
	return r.mutable
}

// Guarded is a MutableComponent whose right to edit depends on the record
// it loaded, beyond its registration's SubmitPerm: an item's edit is open to
// a permission for some item types only. FragmentHandler.Load calls CanEdit
// after Load to render the fragment read-only; the fragment's own Submit
// must make the same check, since a submit is bound by the fragment itself.
type Guarded interface {
	CanEdit(ctx context.Context, cc *middleware.CustomContext) (bool, error)
}

var registry = make(map[string]Registration)

// Register wires a Component under name. Call once during startup wiring
// (pkg/router/router.go), never from an init() -- this codebase avoids
// init-magic registration. Panics on a duplicate name: a silent map
// overwrite would make the first registration's route unreachable with no
// error at the call site that broke it.
func Register(name string, reg Registration) {
	if _, exists := registry[name]; exists {
		panic(fmt.Sprintf("fragment: component %q already registered", name))
	}
	if reg.SubmitPermission == 0 && reg.LoadPermission == 0 {
		reg.SubmitPermission = auth.PermSystemAdmin
	}
	_, reg.mutable = reg.Factory().(MutableComponent)
	registry[name] = reg
}

// Lookup returns the Registration for name, for use by the dispatch handler.
func Lookup(name string) (Registration, bool) {
	reg, ok := registry[name]
	return reg, ok
}

// SubmitResult is the outcome of a MutableComponent's Submit.
type SubmitResult int

const (
	// SubmitOK: success. The dispatcher responds with no body, which is
	// what closes an hx-swap="outerHTML" dialog target. Submit itself is
	// responsible for firing any HX-Trigger via cc.HTMXTrigger, so this
	// stays a plain int rather than an app-specific event type, keeping
	// fragment independent of the app's event-naming package.
	SubmitOK SubmitResult = iota
	// SubmitInvalid: validation or a business-rule failure the component
	// has already recorded on itself (e.g. via SetErrors, if it implements
	// utils.Form). The dispatcher re-renders the component via Render so
	// the user sees what went wrong.
	SubmitInvalid
	// SubmitOKRender: success with something to say. The dispatcher renders
	// the component, which outputs its success toast
	// (components.AlertSuccess) and, for a dialog, components.DialogClose.
	SubmitOKRender
)

// MutableComponent is a Component that can also process its own
// submission. Submit takes the raw *echo.Context (unlike Load) because it
// typically needs to bind submitted fields itself -- sometimes after
// fetching a dependency the request doesn't carry, to make conditional
// validation possible.
type MutableComponent interface {
	Component
	Submit(c *echo.Context, cc *middleware.CustomContext) (SubmitResult, error)
}
