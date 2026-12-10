package user

import (
	"echo.go.dev/pkg/auth"
	"echo.go.dev/pkg/ui/fragment"
)

// Register wires every fragment.Component in this package into the shared
// registry. Called once from Register in pkg/ui/fragments/register.go,
// before any request can reach FragmentLoad/FragmentSubmit. All are
// admin-only, matching the user pages they sit on.
func Register() {
	fragment.Register(EditFragmentName, fragment.Registration{
		Factory:        func() fragment.Component { return &EditFragment{} },
		LoadPermission: auth.PermSystemAdmin,
	})
	fragment.Register(CreateFragmentName, fragment.Registration{
		Factory:        func() fragment.Component { return &CreateFragment{} },
		LoadPermission: auth.PermSystemAdmin,
	})
	fragment.Register(PermissionsEditFragmentName, fragment.Registration{
		Factory:        func() fragment.Component { return &PermissionsEditFragment{} },
		LoadPermission: auth.PermSystemAdmin,
	})
}
