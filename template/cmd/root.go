package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"echo.go.dev/pkg/config"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "app",
	Short: "The main app command",
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		fmt.Printf("Go version: %s\n", runtime.Version())
		fmt.Printf("OS: %s\n", runtime.GOOS)
		fmt.Printf("Arch: %s\n", runtime.GOARCH)
		fmt.Printf("CPUs: %d\n\n", runtime.NumCPU())
	},
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&config.Path, "config", "c", "", "config file (default is config.toml)")
	rootCmd.AddCommand(cmdServer)
	rootCmd.AddCommand(cmdMigrate)
	rootCmd.AddCommand(cmdSeed)
	rootCmd.AddCommand(cmdUser)
}

// Execute runs the root command with a context cancelled on SIGINT/SIGTERM,
// which every subcommand reads via cmd.Context().
func Execute() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := rootCmd.ExecuteContext(ctx)
	stop()
	if err != nil {
		fmt.Printf("%v\n", err)
		os.Exit(1)
	}
}
