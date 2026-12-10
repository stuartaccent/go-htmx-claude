package utils

import "testing"

func TestCapped(t *testing.T) {
	tests := []struct {
		name     string
		rows     int
		wantLen  int
		wantMore bool
	}{
		{"empty", 0, 0, false},
		{"under", ListMax - 1, ListMax - 1, false},
		{"exactly the max", ListMax, ListMax, false},
		{"one past, as ListLimit asks for", ListMax + 1, ListMax, true},
	}

	for _, tt := range tests {
		got, more := Capped(make([]int, tt.rows))
		if len(got) != tt.wantLen || more != tt.wantMore {
			t.Errorf("%s: Capped(%d rows) = %d rows, %v; want %d, %v", tt.name, tt.rows, len(got), more, tt.wantLen, tt.wantMore)
		}
	}
	if got := ListLimit(); !got.Valid || got.Int32 != ListMax+1 {
		t.Errorf("ListLimit() = %v; want %d", got, ListMax+1)
	}
}
