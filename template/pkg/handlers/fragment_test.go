package handlers

import "testing"

func TestFirstTagEnd(t *testing.T) {
	tests := []struct {
		html string
		want int
	}{
		{`<div id="x">hi</div>`, 11},
		{`<div x-show="n > 0" class='a>b'>hi</div>`, 31},
		{`  <tr>`, 5},
		{`<!-- note --><div>`, -1},
		{`plain text`, -1},
		{`<div x-show="unterminated`, -1},
	}
	for _, tt := range tests {
		if got := firstTagEnd(tt.html); got != tt.want {
			t.Errorf("firstTagEnd(%q) = %d, want %d", tt.html, got, tt.want)
		}
	}
}
