// Package service wires the seeder together and runs it once.
package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"connectrpc.com/otelconnect"

	"github.com/WillerTravassos/showcase/clinic-scheduler/internal/lifecycle"
	"github.com/WillerTravassos/showcase/clinic-scheduler/services/scheduling/api/scheduling/v1/schedulingv1connect"
	"github.com/WillerTravassos/showcase/clinic-scheduler/services/seeder/internal/seed"
)

// callTimeout bounds every call to an internal service.
const callTimeout = 10 * time.Second

// Run creates the synthetic data through the scheduling service (SCHEDULING_URL,
// required). version becomes service.version.
func Run(ctx context.Context, version string) error {
	err := lifecycle.WithTelemetry(ctx, version, func(ctx context.Context, logger *slog.Logger) error {
		url := os.Getenv("SCHEDULING_URL")
		if url == "" {
			return errors.New("SCHEDULING_URL is not set")
		}

		tracing, err := otelconnect.NewClientInterceptor()
		if err != nil {
			return fmt.Errorf("create the client tracing: %w", err)
		}

		scheduling := connect.NewClient(connecthttp.NewTransport(&http.Client{Timeout: callTimeout}, url), tracing)

		if err = seed.Clinics(ctx, schedulingv1connect.NewClinicCommandServiceClient(scheduling)); err != nil {
			return fmt.Errorf("seed clinics: %w", err)
		}

		logger.InfoContext(ctx, "clinics seeded")

		return nil
	})
	if err != nil {
		return fmt.Errorf("run: %w", err)
	}

	return nil
}
