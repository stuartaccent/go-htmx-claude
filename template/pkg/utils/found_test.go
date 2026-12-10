package utils

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v5"
)

func TestFound(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		wantCode int
	}{
		{"row", nil, 0},
		{"no row", pgx.ErrNoRows, http.StatusNotFound},
		{"wrapped no row", fmt.Errorf("query: %w", pgx.ErrNoRows), http.StatusNotFound},
		{"database error", errors.New("connection refused"), http.StatusInternalServerError},
	}

	for _, tt := range tests {
		got, err := Found(42, tt.err)
		if tt.wantCode == 0 {
			if err != nil || got == nil || *got != 42 {
				t.Errorf("%s: Found = %v, %v; want 42, nil", tt.name, got, err)
			}
			continue
		}
		var sc echo.HTTPStatusCoder
		if got != nil || !errors.As(err, &sc) || sc.StatusCode() != tt.wantCode {
			t.Errorf("%s: Found = %v, %v; want nil, %d", tt.name, got, err, tt.wantCode)
		}
		if !errors.Is(err, tt.err) {
			t.Errorf("%s: Found error %v doesn't wrap %v", tt.name, err, tt.err)
		}
	}
}
