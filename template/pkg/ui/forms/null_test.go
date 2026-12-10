package forms

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestOptText(t *testing.T) {
	tests := []struct {
		s        string
		expected pgtype.Text
	}{
		{"", pgtype.Text{}},
		{"abc", pgtype.Text{String: "abc", Valid: true}},
	}

	for _, tt := range tests {
		got := OptText(tt.s)
		if got != tt.expected {
			t.Errorf("OptText(%q) = %+v; want %+v", tt.s, got, tt.expected)
		}
	}
}
