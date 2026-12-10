package fragment

import (
	"context"

	"echo.go.dev/pkg/auth"
)

// WithEditable records, for a fragment's render, whether the user may edit
// it. FragmentHandler sets it for every fragment it renders; a page about
// one record sets it too, through CustomContext.SetEditable.
func WithEditable(ctx context.Context, ok bool) context.Context {
	return auth.WithEditable(ctx, ok)
}

// Editable reports whether the fragment being rendered may be edited by the
// user: its templates render edit controls (add, edit, remove, reorder,
// inline editors, a dialog's save) only when it is, so a read-only user's
// HTML has none. Unset is false: a template rendered some way that never
// decided shows read-only.
func Editable(ctx context.Context) bool {
	ok, _ := auth.CtxEditable(ctx)
	return ok
}

// CanOpen reports whether a button opening the fragment registered as name
// may render: the user holds its submit permission, and the page or
// fragment around the button, if it decided, is one they may edit (a
// Development user on a tool's page holds the permission parts need, but
// mayn't edit the tool).
func CanOpen(ctx context.Context, name string) bool {
	if ok, set := auth.CtxEditable(ctx); set && !ok {
		return false
	}
	reg, ok := Lookup(name)
	return ok && auth.CtxHasPerm(ctx, reg.SubmitPerm())
}
