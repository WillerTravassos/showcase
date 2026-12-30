package lifecycle

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	semconv "go.opentelemetry.io/otel/semconv/v1.40.0"

	"github.com/WillerTravassos/showcase/clinic-scheduler/internal/telemetry"
)

// Server timeouts (docs/standards/security.md).
const (
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 10 * time.Second
	writeTimeout      = 30 * time.Second
	idleTimeout       = 2 * time.Minute
)

// telemetryFlushTimeout bounds the telemetry flush after the drain. The preStop wait,
// [DrainTimeout], and this flush fit inside the 30 second grace period.
const telemetryFlushTimeout = 5 * time.Second

// WithTelemetry starts telemetry, calls run with its logger, logs the error run returns,
// and flushes telemetry. version becomes service.version.
func WithTelemetry(ctx context.Context, version string, run func(context.Context, *slog.Logger) error) error {
	tel, err := telemetry.Start(ctx, version)
	if err != nil {
		return fmt.Errorf("start telemetry: %w", err)
	}

	defer func() {
		// The run context has ended by now; shutdown gets its own deadline.
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), telemetryFlushTimeout)
		defer cancel()

		if shutdownErr := tel.Shutdown(shutdownCtx); shutdownErr != nil {
			tel.Logger.ErrorContext(
				shutdownCtx,
				"telemetry shutdown failed",
				slog.String("exception.message", shutdownErr.Error()),
			)
		}
	}()

	if err = run(ctx, tel.Logger); err != nil {
		message, errorType := "service failed", "startup"
		if errors.Is(err, ErrShutdown) {
			message, errorType = "shutdown failed", "shutdown"
		}

		tel.Logger.ErrorContext(
			ctx,
			message,
			slog.String("error.type", errorType),
			slog.String("exception.message", err.Error()),
		)
	}

	return err
}

// Serve listens on addr and probeAddr and serves handler and the probes with [Run], which
// describes checks.
func Serve(
	ctx context.Context,
	logger *slog.Logger,
	addr, probeAddr string,
	handler http.Handler,
	checks ...Check,
) error {
	listener, err := new(net.ListenConfig).Listen(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", addr, err)
	}

	probeListener, err := new(net.ListenConfig).Listen(ctx, "tcp", probeAddr)
	if err != nil {
		// The probe listen error is the one worth reporting; the other listener is unused.
		_ = listener.Close()

		return fmt.Errorf("listen on %s: %w", probeAddr, err)
	}

	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}

	logger.InfoContext(ctx, "server started", slog.String(string(semconv.ServerAddressKey), addr))

	return Run(ctx, logger, server, listener, probeListener, checks...)
}
