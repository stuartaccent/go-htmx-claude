package fragment

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"echo.go.dev/pkg/actions"

	"github.com/a-h/templ"
)

// Vals returns the hx-vals JSON for actions.FragmentLoad. "data" must be a
// JSON *string* (not a nested object) -- htmx's hx-vals flattens the outer
// object's keys into submitted form fields, so this produces exactly one
// "data" field whose value is itself JSON text, which
// handlers.FragmentHandler.Load then json.Unmarshal's onto the concrete
// Component.
func Vals(component string, data any) (string, error) {
	inner, err := json.Marshal(data)
	if err != nil {
		return "", err
	}
	return templ.JSONString(struct {
		Component string `json:"component"`
		Data      string `json:"data"`
	}{Component: component, Data: string(inner)})
}

// Trigger is what makes an element load its fragment: its hx-trigger. Every
// LoadAttrs names one, since htmx's default, a click, silently never loads a
// fragment meant to load itself into a <div>.
type Trigger string

// OnClick loads the fragment when its element is clicked: a button or link
// opening a dialog, or reloading a piece of the page.
const OnClick Trigger = "click"

// OnLoad loads the fragment as soon as its element renders, and again
// whenever one of events fires elsewhere on the page.
func OnLoad(events ...actions.HTMXEvent) Trigger {
	return Trigger(strings.Join(append([]string{"load"}, fromBody(events)...), ", "))
}

// OnEvent loads the fragment only when event, or one of more, fires: for a
// fragment's own rendered root, which reloads itself in place (load would
// loop).
func OnEvent(event actions.HTMXEvent, more ...actions.HTMXEvent) Trigger {
	return Trigger(strings.Join(fromBody(append([]actions.HTMXEvent{event}, more...)), ", "))
}

func fromBody(events []actions.HTMXEvent) []string {
	s := make([]string, len(events))
	for i, e := range events {
		s[i] = e.FromBody()
	}
	return s
}

// LoadAttrs returns the hx-post/hx-vals/hx-trigger attributes that load the
// fragment registered as name, with f's fields as its data, via
// actions.FragmentLoad, on trigger. A fragment's own LoadAttrs method returns
// this. Vals only fails on a type json can't encode, a programming error, so
// it panics.
func LoadAttrs(ctx context.Context, name string, f any, trigger Trigger) templ.Attributes {
	vals, err := Vals(name, f)
	if err != nil {
		panic(fmt.Sprintf("fragment: %s LoadAttrs: %v", name, err))
	}
	return templ.Attributes{
		"hx-post":    string(actions.FragmentLoad.SafeURL(ctx)),
		"hx-vals":    vals,
		"hx-trigger": string(trigger),
	}
}
