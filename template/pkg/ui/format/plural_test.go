package format

import "testing"

func TestPlural(t *testing.T) {
	tests := []struct {
		n        int
		expected string
	}{
		{0, "0 tertiaries"},
		{1, "1 tertiary"},
		{2, "2 tertiaries"},
		{-1, "-1 tertiaries"},
	}
	for _, tt := range tests {
		if got := Plural(tt.n, "tertiary", "tertiaries"); got != tt.expected {
			t.Errorf("Plural(%d) = %q; want %q", tt.n, got, tt.expected)
		}
	}
}
