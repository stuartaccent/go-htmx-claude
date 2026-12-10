package fragment

import (
	"context"
	"log/slog"

	"echo.go.dev/pkg/ui/components"
	"github.com/a-h/templ"
)

// LogError logs err, with args as extra attributes (e.g. the fragment's
// ids), and returns msg, the user-facing text a fragment shows in its place
// (e.g. f.dbErr = fragment.LogError(ctx, "Couldn't save the unit.", err)).
// Database error text isn't meant for users. A nil err, a refusal the
// fragment expected, isn't logged.
func LogError(ctx context.Context, msg string, err error, args ...any) string {
	if err != nil {
		slog.ErrorContext(ctx, msg, append(args, "err", err)...)
	}
	return msg
}

// WithError renders view, joined with an error toast when msg is set: a
// dialog whose save failed stays open alongside the toast (e.g.
// fragment.WithError(f.view(), f.dbErr).Render(ctx, w)).
func WithError(view templ.Component, msg string) templ.Component {
	if msg == "" {
		return view
	}
	return templ.Join(view, components.AlertError(msg))
}
