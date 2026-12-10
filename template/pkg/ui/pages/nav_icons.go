package pages

import "echo.go.dev/pkg/actions"

// navIcons is each sidebar link's lucide icon, by the path of the page it
// opens, so a concept has the same icon everywhere (every record's details
// page a file) and a link's title can change without losing it. It's the
// app's own list: add a page's icon here, and the icon to pkg/ui/js/icons.js
// if lucide.js doesn't have it (TestIconsRegistered checks).
var navIcons = map[string]string{
	actions.UserDetail.Path:      "file-text",
	actions.UserPermissions.Path: "key-round",
	actions.UsersList.Path:       "users",
	actions.RuleList.Path:        "book-open",
	actions.RuleDetail.Path:      "book-open",
	actions.Settings.Path:        "settings",
}
