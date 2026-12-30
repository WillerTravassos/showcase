// Package service wires scheduling together and runs it until its context ends.
package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go.opentelemetry.io/otel"

	"github.com/WillerTravassos/showcase/clinic-scheduler/internal/lifecycle"
	"github.com/WillerTravassos/showcase/clinic-scheduler/internal/postgres"
	"github.com/WillerTravassos/showcase/clinic-scheduler/services/scheduling/internal/clinic"
	"github.com/WillerTravassos/showcase/clinic-scheduler/services/scheduling/internal/config"
	"github.com/WillerTravassos/showcase/clinic-scheduler/services/scheduling/internal/ingress"
	"github.com/WillerTravassos/showcase/clinic-scheduler/services/scheduling/migrations"
)

// systemClock is the [ingress.Clock] of the machine.
type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }

// Run starts telemetry, migrates the database, and serves the API and the probes until ctx
// ends; then it drains open requests, closes the database, and flushes telemetry. It is
// ready only while the database answers. version becomes service.version.
func Run(ctx context.Context, version string) error {
	err := lifecycle.WithTelemetry(ctx, version, func(ctx context.Context, logger *slog.Logger) error {
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("load the configuration: %w", err)
		}

		pool, err := postgres.Open(ctx, cfg.DatabaseURL, migrations.Files)
		if err != nil {
			return fmt.Errorf("open the database: %w", err)
		}
		defer pool.Close()

		handler, err := ingress.NewHandler(logger, clinic.NewRepository(pool), systemClock{}, otel.GetTracerProvider())
		if err != nil {
			return fmt.Errorf("create the API: %w", err)
		}

		return lifecycle.Serve(ctx, logger, cfg.Addr, cfg.ProbeAddr, handler, pool.Ping)
	})
	if err != nil {
		return fmt.Errorf("run: %w", err)
	}

	return nil
}
