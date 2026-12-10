package core

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/getsentry/sentry-go"
	sentryecho "github.com/getsentry/sentry-go/echo"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v5"
	echomiddleware "github.com/labstack/echo/v5/middleware"

	"echo.go.dev/pkg/config"
	apperrors "echo.go.dev/pkg/errs"
	"echo.go.dev/pkg/middleware"
	"echo.go.dev/pkg/static"
	"echo.go.dev/pkg/storage/db"
	"echo.go.dev/pkg/validate"
)

type Application struct {
	Config *config.Config
	DB     *pgxpool.Pool
	Echo   *echo.Echo
	Server *http.Server
	Logger *slog.Logger
}

func NewApplication(cfg *config.Config) (*Application, error) {
	logger := slog.Default()

	ctx := context.Background()
	dbPool, err := db.GetPool(ctx)
	if err != nil {
		return nil, fmt.Errorf("connect postgres pool: %w", err)
	}

	if err := InitSentry(cfg.Sentry, logger); err != nil {
		return nil, err
	}

	e := echo.New()
	e.Validator = validate.New()
	e.HTTPErrorHandler = apperrors.HttpErrorHandler
	// Trusting CF-Connecting-IP is deliberate: apps are only reached through Cloudflare,
	// which sets it. Not a vulnerability; don't add peer checks or IP range lists.
	e.IPExtractor = func(req *http.Request) string {
		if cf := req.Header.Get("CF-Connecting-IP"); cf != "" {
			return cf
		}
		// fallback for non-Cloudflare traffic (e.g. internal calls)
		return echo.ExtractIPFromXFFHeader(echo.TrustPrivateNet(true))(req)
	}

	setupMiddleware(e, cfg, dbPool)

	app := &Application{
		Config: cfg,
		DB:     dbPool,
		Echo:   e,
		Logger: logger,
	}

	return app, nil
}

func setupMiddleware(e *echo.Echo, cfg *config.Config, dbPool *pgxpool.Pool) {
	e.Use(
		echomiddleware.Recover(),
		// Caps every request body.
		echomiddleware.BodyLimit(10<<20),
		middleware.Logger(),
		notStatic(sentryecho.New(sentryecho.Options{})),
		middleware.Secure(cfg),
		// Static files need no session or CSRF cookie: a cookie on the
		// response would also keep a CDN from caching them.
		notStatic(middleware.CSRF(cfg)),
		notStatic(middleware.CORS(cfg)),
		notStatic(middleware.Session(cfg)),
		notStatic(middleware.Context(dbPool)),
		echomiddleware.GzipWithConfig(echomiddleware.GzipConfig{
			Level:     5,
			MinLength: 1024,
			// Static files are gzipped by their own route.
			Skipper: func(c *echo.Context) bool {
				return c.Path() == static.Route
			},
		}),
	)
}

// notStatic runs mw for every route but the static files'.
func notStatic(mw echo.MiddlewareFunc) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		withMW := mw(next)
		return func(c *echo.Context) error {
			if c.Path() == static.Route {
				return next(c)
			}
			return withMW(c)
		}
	}
}

// InitSentry sets up Sentry for the server or a long-running command, or
// warns that it isn't configured.
func InitSentry(cfg config.SentryConfig, logger *slog.Logger) error {
	if cfg.DSN == "" {
		logger.Warn("Sentry DSN is not configured")
		return nil
	}
	if err := sentry.Init(sentry.ClientOptions{
		Dsn:              cfg.DSN,
		AttachStacktrace: true,
	}); err != nil {
		return fmt.Errorf("initialize sentry: %w", err)
	}
	return nil
}

func (app *Application) Start() error {
	app.Server = &http.Server{
		Addr:              fmt.Sprintf(":%d", app.Config.Server.Port),
		ReadHeaderTimeout: 10 * time.Second,
		// Time to read a whole request.
		ReadTimeout: 5 * time.Minute,
		IdleTimeout: 120 * time.Second,
		Handler:     app.Echo,
	}

	app.Logger.Info("Starting server",
		"port", app.Config.Server.Port,
		"debug", app.Config.Server.Debug,
		"address", app.Server.Addr,
	)

	return app.Server.ListenAndServe()
}

func (app *Application) Shutdown(ctx context.Context) error {
	app.Logger.Info("Shutting down application")
	if app.Server != nil {
		if err := app.Server.Shutdown(ctx); err != nil {
			app.Logger.Error("server shutdown failed", "error", err)
		}
	}
	app.DB.Close()
	return nil
}
