package utils

import "github.com/jackc/pgx/v5/pgtype"

// ListMax is how many rows a searchable list shows. Past it, the list says
// so and asks for a word to narrow the search, rather than paging.
const ListMax = 500

// ListLimit is the max_rows to give a list query: one past ListMax, so
// Capped can tell there are more.
func ListLimit() pgtype.Int4 {
	return pgtype.Int4{Int32: ListMax + 1, Valid: true}
}

// Capped keeps a list's first ListMax rows, and says whether there were more.
func Capped[T any](rows []T) ([]T, bool) {
	if len(rows) > ListMax {
		return rows[:ListMax], true
	}
	return rows, false
}
