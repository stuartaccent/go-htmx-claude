package db

import "embed"

var (
	//go:embed migrations/*.sql
	Migrations embed.FS

	//go:embed seed/*.sql
	Seed embed.FS
)
