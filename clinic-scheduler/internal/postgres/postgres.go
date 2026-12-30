// Package postgres opens a service's database (ADR 0006): it applies the service's schema
// changes, and its connections emit traces and metrics.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"io/fs"

	"github.com/exaring/otelpgx"
	"github.com/golang-migrate/migrate/v4"
	migratepgx "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
)

// Open applies the migrations not applied yet to the database at url and returns a
// connection pool to it, which the caller closes. Replicas may start together: a database
// lock lets one migrate at a time.
func Open(ctx context.Context, url string, migrations fs.FS) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("parse the database URL: %w", err)
	}

	if err = Migrate(cfg.ConnConfig, migrations); err != nil {
		return nil, err
	}

	cfg.ConnConfig.Tracer = otelpgx.NewTracer()

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("open the database pool: %w", err)
	}

	if err = otelpgx.RecordStats(pool); err != nil {
		pool.Close()

		return nil, fmt.Errorf("record database pool metrics: %w", err)
	}

	return pool, nil
}

// Migrate applies the migrations not applied yet to the database cfg connects to.
func Migrate(cfg *pgx.ConnConfig, migrations fs.FS) error {
	source, err := iofs.New(migrations, ".")
	if err != nil {
		return fmt.Errorf("read the migrations: %w", err)
	}

	database := stdlib.OpenDB(*cfg)

	driver, err := migratepgx.WithInstance(database, &migratepgx.Config{})
	if err != nil {
		return fmt.Errorf("connect to migrate the database: %w", errors.Join(err, database.Close()))
	}

	m, err := migrate.NewWithInstance("iofs", source, "pgx5", driver)
	if err != nil {
		return fmt.Errorf("prepare the migrations: %w", errors.Join(err, driver.Close()))
	}

	if err = m.Up(); errors.Is(err, migrate.ErrNoChange) {
		err = nil
	}

	sourceErr, databaseErr := m.Close()
	if err = errors.Join(err, sourceErr, databaseErr); err != nil {
		return fmt.Errorf("migrate the database: %w", err)
	}

	return nil
}
