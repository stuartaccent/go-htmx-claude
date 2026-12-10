package auth

import "testing"

func TestMask(t *testing.T) {
	tests := []struct {
		perms  []int64
		want   Permission
		wantOk bool
	}{
		{nil, 0, true},
		{[]int64{1}, PermSystemAdmin, true},
		{[]int64{1, 1}, PermSystemAdmin, true},
		{[]int64{-1}, 0, false},
		{[]int64{0}, 0, false},
		// a bit no permission uses yet
		{[]int64{1, 1 << 62}, 0, false},
	}

	for _, tt := range tests {
		got, err := Mask(tt.perms)
		if (err == nil) != tt.wantOk || got != tt.want {
			t.Errorf("Mask(%v) = (%d, %v); want (%d, ok %v)", tt.perms, got, err, tt.want, tt.wantOk)
		}
	}
}

func TestAllows(t *testing.T) {
	const other Permission = 1 << 1
	tests := []struct {
		perms, target Permission
		want          bool
	}{
		{PermSystemAdmin, other, true},
		{other, other, true},
		{other, other | 1<<2, true}, // any one of a combined mask
		{0, other, false},
	}

	for _, tt := range tests {
		if got := Allows(tt.perms, tt.target); got != tt.want {
			t.Errorf("Allows(%d, %d) = %v; want %v", tt.perms, tt.target, got, tt.want)
		}
	}
}
