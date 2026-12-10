// Package rules embeds the business rules record, so the app can show it to
// System Admins without the repo (handlers.RuleHandler).
package rules

import "embed"

//go:embed *.md
var Files embed.FS
