package auth

import (
	"context"
	"fmt"
	"slices"
)

type Permission uint64

const (
	PermSystemAdmin Permission = 1 << iota
	// Add new permissions at the end: the bit positions are stored in
	// auth_user.permissions, so reordering them changes who holds what.
)

type PermissionOption struct {
	Permission Permission
	Name       string
}

var AllPermissions = []PermissionOption{
	{PermSystemAdmin, "System Admin"},
}

// Mask ORs permission values posted from a form into one mask. Forms offer
// only AllPermissions, so any other value (-1, or a bit no permission uses
// yet, which a permission added later would quietly grant) is refused.
func Mask(perms []int64) (Permission, error) {
	var mask Permission
	for _, p := range perms {
		if !slices.ContainsFunc(AllPermissions, func(o PermissionOption) bool { return int64(o.Permission) == p }) {
			return 0, fmt.Errorf("unknown permission %d", p)
		}
		mask |= Permission(p)
	}
	return mask, nil
}

// HasPermission returns true if the user has ALL of the target permissions.
func HasPermission(p Permission, target Permission) bool {
	return (p & target) == target
}

// HasAnyPermission returns true if the user has AT LEAST ONE of the target permissions.
func HasAnyPermission(p Permission, target Permission) bool {
	return (p & target) != 0
}

// Allows is every permission check, for a user with perms: System Admin
// always passes, and a target naming several passes with any one of them.
func Allows(perms, target Permission) bool {
	return HasPermission(perms, PermSystemAdmin) || HasAnyPermission(perms, target)
}

type hasPermKey struct{}

// HasPermFunc reports whether the current user holds permission p.
type HasPermFunc func(ctx context.Context, p Permission) bool

// WithHasPerm stores the permission check read by CtxHasPerm.
func WithHasPerm(ctx context.Context, fn HasPermFunc) context.Context {
	return context.WithValue(ctx, hasPermKey{}, fn)
}

// CtxHasPermFunc returns the permission check stored by WithHasPerm.
func CtxHasPermFunc(ctx context.Context) (HasPermFunc, bool) {
	fn, ok := ctx.Value(hasPermKey{}).(HasPermFunc)
	return fn, ok
}

// CtxHasPerm checks if the provided context contains the target permission.
func CtxHasPerm(ctx context.Context, target Permission) bool {
	if hasPerm, ok := CtxHasPermFunc(ctx); ok {
		return hasPerm(ctx, target)
	}
	return false
}

type editableKey struct{}

// WithEditable records whether the user may edit what's being rendered (a
// fragment, or a page about one record). Here rather than in
// pkg/ui/fragment so CustomContext.RenderComponent can set it, as it sets
// WithHasPerm.
func WithEditable(ctx context.Context, ok bool) context.Context {
	return context.WithValue(ctx, editableKey{}, ok)
}

// CtxEditable is what WithEditable recorded, and whether anything did.
func CtxEditable(ctx context.Context) (ok, set bool) {
	ok, set = ctx.Value(editableKey{}).(bool)
	return ok, set
}
