package forms

import "github.com/jackc/pgx/v5/pgtype"

// OptText is s as a nullable column, null when s is empty: an optional text
// field left blank.
func OptText(s string) pgtype.Text {
	return pgtype.Text{String: s, Valid: s != ""}
}
