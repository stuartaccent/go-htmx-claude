package errs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"echo.go.dev/pkg/middleware"
	"echo.go.dev/pkg/ui/pages"
	sentryecho "github.com/getsentry/sentry-go/echo"
	"github.com/labstack/echo/v5"
)

func HttpErrorHandler(c *echo.Context, err error) {
	if resp, uErr := echo.UnwrapResponse(c.Response()); uErr == nil {
		if resp.Committed {
			return
		}
	}

	var (
		code    = http.StatusInternalServerError
		message = "An unexpected error occurred on the server."
	)

	var sc echo.HTTPStatusCoder
	if errors.As(err, &sc) {
		if tmp := sc.StatusCode(); tmp != 0 {
			code = tmp
		}
	}

	switch code {
	case http.StatusBadRequest:
		message = "The request was invalid."
	case http.StatusNotFound:
		message = "The requested URL was not found on this server."
	case http.StatusForbidden:
		message = "You don't have permission for this."
	}

	if errors.Is(err, context.Canceled) {
		return
	}

	if code >= http.StatusInternalServerError {
		if hub := sentryecho.GetHubFromContext(c); hub != nil {
			hub.CaptureException(err)
		}
	}

	ctx := c.Request().Context()

	cc, ok := c.Get("custom_context").(*middleware.CustomContext)
	if !ok {
		c.Logger().LogAttrs(ctx, slog.LevelError, "REQUEST_ERROR", slog.String("error", err.Error()))
		_ = c.String(code, message)
		return
	}

	if rerr := cc.RenderComponent(
		ctx,
		code,
		pages.Error(pages.ErrorProps{Code: code, Title: http.StatusText(code), Message: message}),
	); rerr != nil {
		c.Logger().LogAttrs(ctx, slog.LevelError, "REQUEST_RENDER_ERROR", slog.String("error", fmt.Errorf("%s: %w", rerr.Error(), err).Error()))
	}
}
