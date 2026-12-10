package format

import "fmt"

// Plural is n followed by whichever form fits: Plural(1, "result",
// "results") is "1 result", Plural(3, "result", "results") "3 results".
// Callers give both forms, so irregular words need nothing extra.
func Plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
