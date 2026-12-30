// Package service wires patient-web together and runs it until its context ends.
package service

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"connectrpc.com/otelconnect"
	"go.opentelemetry.io/otel"

	"github.com/WillerTravassos/showcase/clinic-scheduler/internal/lifecycle"
	"github.com/WillerTravassos/showcase/clinic-scheduler/services/patient-web/internal/config"
	"github.com/WillerTravassos/showcase/clinic-scheduler/services/patient-web/internal/ingress"
	"github.com/WillerTravassos/showcase/clinic-scheduler/services/patient-web/web"
	"github.com/WillerTravassos/showcase/clinic-scheduler/services/scheduling/api/scheduling/v1/schedulingv1connect"
)

// callTimeout bounds every call to an internal service.
const callTimeout = 5 * time.Second

// Run starts telemetry, the HTTP server, and the probes, and serves until ctx ends; then
// it drains open requests and flushes telemetry. version becomes service.version.
func Run(ctx context.Context, version string) error {
	err := lifecycle.WithTelemetry(ctx, version, func(ctx context.Context, logger *slog.Logger) error {
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("load the configuration: %w", err)
		}

		catalogue, err := web.Catalogue()
		if err != nil {
			return fmt.Errorf("load message catalogue: %w", err)
		}

		tracing, err := otelconnect.NewClientInterceptor()
		if err != nil {
			return fmt.Errorf("create the client tracing: %w", err)
		}

		scheduling := connect.NewClient(
			connecthttp.NewTransport(&http.Client{Timeout: callTimeout}, cfg.SchedulingURL),
			tracing,
		)
		clinics := schedulingv1connect.NewClinicQueryServiceClient(scheduling)
		handler := ingress.NewHandler(logger, catalogue, version, clinics, otel.GetTracerProvider())

		return lifecycle.Serve(ctx, logger, cfg.Addr, cfg.ProbeAddr, handler)
	})
	if err != nil {
		return fmt.Errorf("run: %w", err)
	}

	return nil
}
