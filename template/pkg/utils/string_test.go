package utils

import (
	"slices"
	"strings"
	"testing"
)

func TestSearchTerms(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"words", "  Blue  Bottle ", []string{"blue", "bottle"}},
		{"wildcard", "dec* *cap*", []string{"dec%", "%cap%"}},
		{"backslash", `\ a\b`, []string{`\\`, `a\\b`}},
		{"percent is literal", "50% 6001%", []string{`50\%`, `6001\%`}},
		{"underscore is literal", "a_b", []string{`a\_b`}},
		{"empty", "   ", nil},
		{"past 10 words ignored", "1 2 3 4 5 6 7 8 9 10 11", []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10"}},
		{"a word stops at 100 characters", strings.Repeat("é", 101), []string{strings.Repeat("é", 100)}},
	}

	for _, tt := range tests {
		if got := SearchTerms(tt.in); !slices.Equal(got, tt.want) {
			t.Errorf("%s: SearchTerms(%q) = %q; want %q", tt.name, tt.in, got, tt.want)
		}
	}
}
