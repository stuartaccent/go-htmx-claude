package middleware

import (
	"crypto/rand"
	"encoding/base64"
	"strings"

	"echo.go.dev/pkg/config"
	"github.com/a-h/templ"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

// Secure returns an Echo middleware that sets the security headers, with a
// fresh CSP nonce per request (also put on the context for templ's scripts).
// The fixed headers' middleware is built once; only the CSP changes.
func Secure(cfg *config.Config) echo.MiddlewareFunc {
	headers := middleware.SecureWithConfig(middleware.SecureConfig{
		XSSProtection:      cfg.Security.XSSProtection,
		ContentTypeNosniff: cfg.Security.ContentTypeNosniff,
		XFrameOptions:      cfg.Security.XFrameOptions,
		HSTSMaxAge:         cfg.Security.HSTSMaxAge,
		ReferrerPolicy:     cfg.Security.ReferrerPolicy,
	})
	csp := cfg.Security.CSP()
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		next = headers(next)
		return func(c *echo.Context) error {
			nonce := generateNonce()
			if csp != "" {
				c.Response().Header().Set(echo.HeaderContentSecurityPolicy, strings.ReplaceAll(csp, "nonce-", "nonce-"+nonce))
			}

			ctx := templ.WithNonce(c.Request().Context(), nonce)
			c.SetRequest(c.Request().WithContext(ctx))

			return next(c)
		}
	}
}

// generateNonce generates a random base64 nonce.
func generateNonce() string {
	nonce := make([]byte, 16)
	_, err := rand.Read(nonce)
	if err != nil {
		return "failed-nonce-generation"
	}
	return base64.StdEncoding.EncodeToString(nonce)
}
