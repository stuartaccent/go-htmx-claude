package utils

import (
	"testing"
)

func TestSafeNextPath(t *testing.T) {
	tests := []struct {
		path    string
		wantOk  bool
		wantVal string
	}{
		{"/items/42", true, "/items/42"},
		{"/items/42?tab=history", true, "/items/42?tab=history"},
		{"", false, ""},
		{"items/42", false, ""},
		{"//evil.com", false, ""},
		{"/\\evil.com", false, ""},
		{"/\t/evil.com", false, ""},
		{"/\n/evil.com", false, ""},
		{"/\r/evil.com", false, ""},
		{"/\t\\evil.com", false, ""},
		{"/items\x7f", false, ""},
		{"/items/42?q=a%09b", true, "/items/42?q=a%09b"},
		{"/auth/getting-started", false, ""},
		{"/auth/mock/login", false, ""},
	}

	for _, tt := range tests {
		got, ok := SafeNextPath(tt.path)
		if ok != tt.wantOk || got != tt.wantVal {
			t.Errorf("SafeNextPath(%q) = (%q, %v); want (%q, %v)", tt.path, got, ok, tt.wantVal, tt.wantOk)
		}
	}
}
