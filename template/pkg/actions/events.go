package actions

import "strings"

// HTMXEvent is a custom event name used with the HX-Trigger response header
// on the server side and an hx-trigger="... from:body" listener in templates.
// Centralizing these mirrors SiteAction: the string exists in exactly one
// place instead of being duplicated (and able to drift) between a handler
// and the template listening for it.
//
// Every event name is prefixed Reload<Domain>, one event per distinct region
// it invalidates — two unrelated regions never share a name, even if they'd
// otherwise read the same (e.g. ReloadOrderNotes vs
// ReloadCustomerNotes), so firing one can never accidentally reload the
// other.
type HTMXEvent string

// FromBody returns the htmx trigger specifier for this event scoped to
// "from:body", the convention used throughout the app for cross-component
// reloads (the firing element is rarely the listening element).
// Triggers joins events into one HX-Trigger header value, for a response
// that fires more than one.
func Triggers(events ...HTMXEvent) string {
	names := make([]string, len(events))
	for i, e := range events {
		names[i] = string(e)
	}
	return strings.Join(names, ", ")
}

func (e HTMXEvent) FromBody() string {
	return string(e) + " from:body"
}

// Declare each event here as it's needed, e.g.
//
//	const ReloadWidgets HTMXEvent = "reload-widgets"
