package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNextPath(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		uri        string
		htmx       bool
		currentURL string
		wantOk     bool
		wantVal    string
	}{
		{"page GET", http.MethodGet, "/tools/5/packing-options", false, "", true, "/tools/5/packing-options"},
		{"page GET keeps query", http.MethodGet, "/tools?search=jar", false, "", true, "/tools?search=jar"},
		{"plain POST has no page", http.MethodPost, "/tools/5", false, "", false, ""},
		{"htmx badge GET returns the page, not the badge", http.MethodGet, "/items/5/status-badge", true, "http://localhost/tools/5/detail", true, "/tools/5/detail"},
		{"htmx fragment POST returns the page", http.MethodPost, "/fragments/load", true, "http://localhost/tools/5/packing-options?tab=x", true, "/tools/5/packing-options?tab=x"},
		{"htmx without HX-Current-URL", http.MethodGet, "/items/5/status-badge", true, "", false, ""},
		{"htmx current URL on another host keeps only the path", http.MethodGet, "/fragments/load", true, "https://evil.com/tools/5", true, "/tools/5"},
		{"htmx current URL into the auth flow", http.MethodGet, "/fragments/load", true, "http://localhost/auth/getting-started", false, ""},
		{"htmx current URL unparseable", http.MethodGet, "/fragments/load", true, "http://[::1", false, ""},
	}

	for _, tt := range tests {
		req := httptest.NewRequest(tt.method, tt.uri, nil)
		if tt.htmx {
			req.Header.Set("HX-Request", "true")
			if tt.currentURL != "" {
				req.Header.Set("HX-Current-URL", tt.currentURL)
			}
		}
		got, ok := nextPath(req)
		if ok != tt.wantOk || got != tt.wantVal {
			t.Errorf("%s: nextPath = (%q, %v); want (%q, %v)", tt.name, got, ok, tt.wantVal, tt.wantOk)
		}
	}
}
