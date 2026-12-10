package static

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
)

func TestRouter(t *testing.T) {
	e := echo.New()
	Router(e)

	tests := []struct {
		path string
		want int
	}{
		{URL("css/global.css"), http.StatusOK},
		{"/static/old/css/global.css", http.StatusOK},
		{"/static/old/css/missing.css", http.StatusNotFound},
		{"/static/old/../router.go", http.StatusNotFound},
	}
	for _, tt := range tests {
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))
		if rec.Code != tt.want {
			t.Errorf("GET %s = %d, want %d", tt.path, rec.Code, tt.want)
		}
		if tt.want == http.StatusOK && rec.Header().Get(echo.HeaderCacheControl) == "" {
			t.Errorf("GET %s has no Cache-Control", tt.path)
		}
	}
}
