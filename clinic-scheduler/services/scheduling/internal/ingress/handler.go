// Package ingress holds the scheduling service's internal API handlers.
package ingress

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"connectrpc.com/otelconnect"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/WillerTravassos/showcase/clinic-scheduler/internal/logctx"
	"github.com/WillerTravassos/showcase/clinic-scheduler/services/scheduling/api/scheduling/v1/schedulingv1connect"
	"github.com/WillerTravassos/showcase/clinic-scheduler/services/scheduling/internal/clinic"
)

const (
	// maxRequestBytes bounds every request message.
	maxRequestBytes = 64 << 10
	// clinicIDKey is the log and span attribute that holds the clinic's reference.
	clinicIDKey = "clinic.clinic.id"
)

// Clock tells the time.
type Clock interface {
	// Now returns the current time, in any time zone.
	Now() time.Time
}

// Handler answers the scheduling API.
type Handler struct {
	logger  *slog.Logger
	clinics *clinic.Repository
	clock   Clock
}

// NewHandler returns the scheduling API as an [http.Handler]. Every request message is
// limited, and every call gets a server span from tracerProvider that continues the
// caller's trace.
func NewHandler(
	logger *slog.Logger,
	clinics *clinic.Repository,
	clock Clock,
	tracerProvider trace.TracerProvider,
) (http.Handler, error) {
	tracing, err := otelconnect.NewServerInterceptor(
		otelconnect.WithTracerProvider(tracerProvider),
		// Only this project's services can reach the API.
		otelconnect.WithTrustRemote(),
	)
	if err != nil {
		return nil, fmt.Errorf("create the server tracing: %w", err)
	}

	h := &Handler{logger: logger, clinics: clinics, clock: clock}
	server := connect.NewServer(tracing)
	schedulingv1connect.RegisterClinicQueryServiceHandler(server, h)
	schedulingv1connect.RegisterClinicCommandServiceHandler(server, h)

	mux := http.NewServeMux()
	connecthttp.Mount(mux, server, connecthttp.WithReadMaxBytes(maxRequestBytes))

	return mux, nil
}

// identify adds the clinic's reference to the context's logs and span.
func identify(ctx context.Context, id clinic.ID) context.Context {
	trace.SpanFromContext(ctx).SetAttributes(attribute.String(clinicIDKey, id.String()))

	return logctx.With(ctx, slog.String(clinicIDKey, id.String()))
}

// invalid turns a parse error into the answer to an invalid request. Parse errors describe
// only the caller's own input.
func invalid(err error) error {
	return connect.NewError(connect.CodeInvalidArgument, err.Error())
}

// failed turns an error of operation into the answer to the caller. Anything but a missing
// clinic is unexpected: it is logged here, and the caller learns only that it happened.
func (h *Handler) failed(ctx context.Context, operation string, err error) error {
	if errors.Is(err, clinic.ErrNotFound) {
		return connect.NewError(connect.CodeNotFound, clinic.ErrNotFound.Error())
	}

	span := trace.SpanFromContext(ctx)
	span.RecordError(err)
	span.SetStatus(codes.Error, operation)
	h.logger.ErrorContext(
		ctx,
		operation+" failed",
		slog.String("error.type", "internal"),
		slog.String("exception.message", err.Error()),
	)

	return connect.NewError(connect.CodeInternal, operation+" failed").WithCause(err)
}
