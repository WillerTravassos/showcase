package ingress

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"

	"github.com/a-h/templ"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// render answers with status and component. It renders the whole page first, so a failure of operation
// answers with an error and never with half a page.
func (h *Handler) render(
	ctx context.Context,
	w http.ResponseWriter,
	operation string,
	status int,
	component templ.Component,
) {
	var page bytes.Buffer
	if err := component.Render(ctx, &page); err != nil {
		h.fail(ctx, w, operation, "render", http.StatusInternalServerError, err)

		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	// A write fails only when the patient has left.
	_, _ = page.WriteTo(w)
}

// fail logs an error of operation once, records it on the span, and answers with status.
func (h *Handler) fail(
	ctx context.Context,
	w http.ResponseWriter,
	operation, errorType string,
	status int,
	err error,
) {
	span := trace.SpanFromContext(ctx)
	span.RecordError(err)
	span.SetStatus(codes.Error, operation)
	h.logger.ErrorContext(
		ctx,
		operation+" failed",
		slog.String("error.type", errorType),
		slog.String("exception.message", err.Error()),
	)
	http.Error(w, http.StatusText(status), status)
}
