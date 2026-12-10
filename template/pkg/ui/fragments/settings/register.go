package settings

import (
	"echo.go.dev/pkg/auth"
	"echo.go.dev/pkg/ui/fragment"
)

// Register wires every fragment.Component in this package into the shared
// registry. Called once from Register in pkg/ui/fragments/register.go,
// before any request can reach FragmentLoad/FragmentSubmit. Settings are for
// System Admins only.
func Register() {
	fragment.Register(GeneralFragmentName, fragment.Registration{
		Factory:        func() fragment.Component { return &GeneralFragment{} },
		LoadPermission: auth.PermSystemAdmin,
	})
}
