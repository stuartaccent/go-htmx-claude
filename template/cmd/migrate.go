package cmd

import (
	"database/sql"
	"echo.go.dev/pkg/config"
	"echo.go.dev/pkg/storage/db"
	"errors"
	"fmt"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/spf13/cobra"
	"strconv"
)

var cmdMigrate = &cobra.Command{
	Use:   "migrate",
	Short: "Migrates the database",
}

var cmdMigrateUp = &cobra.Command{
	Use:   "up",
	Short: "Apply all up migrations",
	Run: func(cmd *cobra.Command, args []string) {
		if err := migrateDatabase(func(m *migrate.Migrate) error {
			return m.Up()
		}); err != nil {
			fmt.Println(err)
		}
	},
}

var cmdMigrateDown = &cobra.Command{
	Use:   "down",
	Short: "Apply all down migrations",
	Run: func(cmd *cobra.Command, args []string) {
		if err := migrateDatabase(func(m *migrate.Migrate) error {
			return m.Down()
		}); err != nil {
			fmt.Println(err)
		}
	},
}

var cmdMigrateGoto = &cobra.Command{
	Use:   "goto [v]",
	Short: "Migrate to version v",
	Args: func(cmd *cobra.Command, args []string) error {
		if err := cobra.ExactArgs(1)(cmd, args); err != nil {
			return err
		}
		if _, err := strconv.ParseUint(args[0], 10, 0); err != nil {
			return fmt.Errorf("invalid version: %v", err)
		}
		return nil
	},
	Run: func(cmd *cobra.Command, args []string) {
		v, _ := strconv.ParseUint(args[0], 10, 0)
		if err := migrateDatabase(func(m *migrate.Migrate) error {
			return m.Migrate(uint(v))
		}); err != nil {
			fmt.Println(err)
		}
	},
}

func migrateDatabase(migrateFunc func(*migrate.Migrate) error) error {
	cfg := config.GetConfig()

	conn, err := sql.Open("postgres", cfg.Database.URL().String())
	if err != nil {
		return fmt.Errorf("open postgres: %w", err)
	}

	if err = conn.Ping(); err != nil {
		return fmt.Errorf("ping postgres: %w", err)
	}

	driver, err := postgres.WithInstance(conn, &postgres.Config{})
	if err != nil {
		return fmt.Errorf("init migrate driver: %w", err)
	}

	fs, err := iofs.New(db.Migrations, "migrations")
	if err != nil {
		return fmt.Errorf("init migrations fs: %w", err)
	}

	migrator, err := migrate.NewWithInstance("iofs", fs, "postgres", driver)
	if err != nil {
		return fmt.Errorf("create migrator: %w", err)
	}

	if err = migrateFunc(migrator); err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			fmt.Println("No migrations to apply")
		} else {
			return fmt.Errorf("run migration: %w", err)
		}
	} else {
		fmt.Println("Migrations applied successfully")
	}
	return nil
}

func init() {
	cmdMigrate.AddCommand(cmdMigrateUp)
	cmdMigrate.AddCommand(cmdMigrateDown)
	cmdMigrate.AddCommand(cmdMigrateGoto)
}
