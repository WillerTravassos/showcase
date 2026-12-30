package ingress

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"connectrpc.com/connect/v2"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/WillerTravassos/showcase/clinic-scheduler/internal/logctx"
	"github.com/WillerTravassos/showcase/clinic-scheduler/services/patient-web/web/components"
	"github.com/WillerTravassos/showcase/clinic-scheduler/services/patient-web/web/pages"
	schedulingv1 "github.com/WillerTravassos/showcase/clinic-scheduler/services/scheduling/api/scheduling/v1"
)

// clinicIDKey is the log and span attribute that holds the clinic's reference.
const clinicIDKey = "clinic.clinic.id"

// clinic renders the days a clinic can be booked, in the patient's language.
func (h *Handler) clinic(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("clinic")
	ctx := logctx.With(r.Context(), slog.String(clinicIDKey, id))
	trace.SpanFromContext(ctx).SetAttributes(attribute.String(clinicIDKey, id))

	listed, err := h.clinics.ListClinicDays(ctx, &schedulingv1.ListClinicDaysRequest{ClinicId: id})

	// The reference is all the request holds, so an invalid one names no clinic.
	if code := connect.CodeOf(err); code == connect.CodeNotFound || code == connect.CodeInvalidArgument {
		page := pages.ClinicNotFound(h.localizer(r), h.layoutView(r))
		h.render(ctx, w, "render clinic not found page", http.StatusNotFound, page)

		return
	}

	if err != nil {
		h.fail(ctx, w, "list clinic days", connect.CodeOf(err).String(), http.StatusBadGateway, err)

		return
	}

	days, err := dayViews(listed.GetDays())
	if err != nil {
		h.fail(ctx, w, "read clinic days", "invalid_response", http.StatusBadGateway, err)

		return
	}

	view := pages.ClinicView{Layout: h.layoutView(r), ClinicName: listed.GetClinicName(), Days: days}
	h.render(ctx, w, "render clinic page", http.StatusOK, pages.Clinic(h.localizer(r), view))
}

// dayViews maps the days of a clinic to the page's.
func dayViews(days []*schedulingv1.ClinicDay) ([]components.DayView, error) {
	views := make([]components.DayView, 0, len(days))

	for _, day := range days {
		date, err := time.Parse(time.DateOnly, day.GetDate())
		if err != nil {
			return nil, fmt.Errorf("parse the date of a clinic day: %w", err)
		}

		views = append(views, components.DayView{Date: date, Status: dayStatus(day.GetStatus())})
	}

	return views, nil
}

// dayStatus maps status to the page's. A status this portal does not know shows as closed,
// so it is never offered.
func dayStatus(status schedulingv1.DayStatus) components.DayStatus {
	switch status {
	case schedulingv1.DayStatus_DAY_STATUS_OPEN:
		return components.DayOpen
	case schedulingv1.DayStatus_DAY_STATUS_HOLIDAY:
		return components.DayHoliday
	case schedulingv1.DayStatus_DAY_STATUS_CLOSED, schedulingv1.DayStatus_DAY_STATUS_UNSPECIFIED:
		return components.DayClosed
	default:
		return components.DayClosed
	}
}
