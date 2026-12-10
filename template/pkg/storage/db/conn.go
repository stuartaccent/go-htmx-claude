package db

import (
	"context"
	"maps"

	"echo.go.dev/pkg/config"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// runtimeParams are set on every connection. JIT is off: it pays off on
// long reports, not on the app's short queries, where compiling can cost far
// more than running (a pricing query took 300 ms compiling for 3 ms of work,
// because its estimated cost crossed jit_above_cost).
var runtimeParams = map[string]string{"jit": "off"}

// execMode sends each query as an unnamed statement, so Postgres plans it with
// the run's parameter values every time. A named prepared statement (pgx's
// default) may switch after five runs to one plan for any parameter values,
// made without seeing them. Queries with optional parameters (`$1 is null or
// col = $1`, empty search terms, a sort picked by a case) then plan for a
// handful of rows and loop row by row: a list can go from 40 ms to seconds.
// Planning every run costs a few ms at most.
//
// This beats plan_cache_mode = force_custom_plan, which does the same for the
// app's queries but also stops PL/pgSQL from keeping plans for the queries
// inside triggers and functions: every row a write touches re-plans the
// trigger checks, several times slower.
const execMode = pgx.QueryExecModeCacheDescribe

func GetConn(ctx context.Context) (*pgx.Conn, error) {
	cfg := config.GetConfig()

	connCfg, err := pgx.ParseConfig(cfg.Database.URL().String())
	if err != nil {
		return nil, err
	}
	maps.Copy(connCfg.RuntimeParams, runtimeParams)
	connCfg.DefaultQueryExecMode = execMode

	conn, err := pgx.ConnectConfig(ctx, connCfg)
	if err != nil {
		return nil, err
	}

	return conn, nil
}

func GetPool(ctx context.Context) (*pgxpool.Pool, error) {
	cfg := config.GetConfig()

	poolCfg, err := pgxpool.ParseConfig(cfg.Database.URL().String())
	if err != nil {
		return nil, err
	}
	maps.Copy(poolCfg.ConnConfig.RuntimeParams, runtimeParams)
	poolCfg.ConnConfig.DefaultQueryExecMode = execMode
	poolCfg.PrepareConn = prepareAuditUser
	if cfg.Database.MaxConns > 0 {
		poolCfg.MaxConns = cfg.Database.MaxConns
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, err
	}

	if err = pool.Ping(ctx); err != nil {
		return nil, err
	}

	return pool, nil
}
