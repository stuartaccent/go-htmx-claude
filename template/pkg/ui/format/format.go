package format

import (
	"strconv"
	"strings"
)

// Layouts for time.Time.Format when displaying dates in the UI.
const (
	DateTimeLayout = "02 Jan 2006 15:04 MST"
	// DateTimeStackedLayout puts the time on a second line; render it inside a whitespace-pre-wrap element.
	DateTimeStackedLayout = "02 Jan 2006\n15:04 MST"
)

// Thousands formats n with comma thousands separators: 1000000 -> "1,000,000".
func Thousands(n int64) string {
	return groupThousands(strconv.FormatInt(n, 10))
}

// groupThousands inserts commas into s, a whole number with an optional
// leading minus sign.
func groupThousands(s string) string {
	sign := ""
	if strings.HasPrefix(s, "-") {
		sign, s = "-", s[1:]
	}
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	return sign + b.String()
}
