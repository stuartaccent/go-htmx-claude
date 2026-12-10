// Package fragments gathers every domain fragment package's registration
// into one call, so pkg/router/router.go doesn't need to import (and keep in
// step with) each domain under pkg/ui/fragments.
package fragments

import (
	"echo.go.dev/pkg/ui/fragments/settings"
	"echo.go.dev/pkg/ui/fragments/user"
)

// Register wires every domain's fragments into the shared fragment
// registry. Called once from pkg/router/router.go, before any request can
// reach FragmentLoad/FragmentSubmit.
func Register() {
	settings.Register()
	user.Register()
}
