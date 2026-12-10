// Package messages holds the wording users see when something goes wrong
// or comes up empty, so it can change in one place. A message specific to
// one dialog stays in that dialog; anything shared by several lives here.
package messages

// Failed is the toast for an action that didn't go through, e.g.
// Failed("save the unit") is "Couldn't save the unit.". The cause is logged,
// never shown.
func Failed(action string) string {
	return "Couldn't " + action + "."
}

// Field errors shared by several dialogs.
const (
	// NameTaken is a name already used by another of its kind (names are
	// unique whatever their case).
	NameTaken = "That name is already used."
)

// Inactive labels something shown although it's been made inactive.
func Inactive(name string) string {
	return name + " (inactive)"
}
