package cmd

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"echo.go.dev/pkg/config"
	"echo.go.dev/pkg/core"
	"echo.go.dev/pkg/router"
	"echo.go.dev/pkg/static"
	"github.com/spf13/cobra"
)

var cmdServer = &cobra.Command{
	Use:   "server",
	Short: "Start the server",
	Run: func(cmd *cobra.Command, args []string) {
		runServer(cmd.Context())
	},
}

func runServer(ctx context.Context) {
	cfg := config.GetConfig()

	app, err := core.NewApplication(cfg)
	if err != nil {
		log.Fatalf("Failed to create application: %v", err)
	}

	static.Router(app.Echo)
	router.Router(app)

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	go func() {
		if err := app.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("Server error: %v", err)
			cancel()
		}
	}()

	<-ctx.Done()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := app.Shutdown(shutdownCtx); err != nil {
		log.Printf("Error during shutdown: %v", err)
	}
}
