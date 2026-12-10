package cmd

import (
	"context"
	"fmt"
	"io/fs"
	"os"

	"github.com/spf13/cobra"

	"echo.go.dev/pkg/storage/db"
)

var cmdSeed = &cobra.Command{
	Use:   "seed",
	Short: "Load reference and example data into a migrated database",
	Run: func(cmd *cobra.Command, args []string) {
		if err := seedDatabase(cmd.Context()); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
	},
}

func seedDatabase(ctx context.Context) error {
	conn, err := db.GetConn(ctx)
	if err != nil {
		return fmt.Errorf("connect to postgres: %w", err)
	}
	defer conn.Close(ctx)

	// fs.Glob returns names in lexical order, so the numeric prefixes
	// (001_reference, 002_example, ...) define the run order.
	files, err := fs.Glob(db.Seed, "seed/*.sql")
	if err != nil {
		return fmt.Errorf("list seed files: %w", err)
	}

	for _, name := range files {
		sql, err := fs.ReadFile(db.Seed, name)
		if err != nil {
			return fmt.Errorf("read %s: %w", name, err)
		}
		// No arguments, so pgx uses the simple protocol and the whole
		// multi-statement file runs as one Exec.
		if _, err = conn.Exec(ctx, string(sql)); err != nil {
			return fmt.Errorf("run %s: %w", name, err)
		}
		fmt.Printf("Applied %s\n", name)
	}

	fmt.Println("Seed applied successfully")
	return nil
}
