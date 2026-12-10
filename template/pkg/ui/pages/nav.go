package pages

import "echo.go.dev/pkg/actions"

// NavMenu is the app's menu: its sections and links, shown to each user with
// only the links they may follow. It's the app's own, apart from the shell
// that shows it (page.templ), so a template update to the shell merges
// cleanly.
var NavMenu = []PageNavSection{
	{
		Title: "Admin",
		Items: []PageUrl{
			{Title: "Business Rules", Action: actions.RuleList},
			{Title: "Settings", Action: actions.Settings},
			{Title: "Users", Action: actions.UsersList},
		},
	},
}
