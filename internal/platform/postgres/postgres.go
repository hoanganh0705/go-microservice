<<<<<<< HEAD
// Package postgres opens the connection pool a service uses to reach its own database.
=======
// package postgres opens the connection pool a service uses to reach its own database
>>>>>>> origin/main
package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

<<<<<<< HEAD
// Open connects a pool to the database at url, and checks that Postgres answers.
// The service's name shows up next to its connections in pg_stat_activity.
=======
// Open connects a pool to the database at url, and checks that Postgres is reachable. The service's name shows up next to its connections in pg_stat_activity
>>>>>>> origin/main
func Open(ctx context.Context, url, service string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("database url: %w", err)
	}
<<<<<<< HEAD
=======

>>>>>>> origin/main
	cfg.MaxConns = 8
	cfg.MaxConnLifetime = 30 * time.Minute
	cfg.MaxConnIdleTime = 5 * time.Minute
	cfg.ConnConfig.ConnectTimeout = 3 * time.Second
	cfg.ConnConfig.RuntimeParams["application_name"] = service
	cfg.ConnConfig.RuntimeParams["timezone"] = "UTC"

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
<<<<<<< HEAD
=======
	// Ping the database to check if it's reachable. If not, close the pool and return an error
>>>>>>> origin/main
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("postgres: %w", err)
	}
	return pool, nil
<<<<<<< HEAD
}
=======
}
>>>>>>> origin/main
