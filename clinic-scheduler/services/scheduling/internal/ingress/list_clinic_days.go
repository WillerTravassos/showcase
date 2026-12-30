package ingress

import (
	"context"

	schedulingv1 "github.com/WillerTravassos/showcase/clinic-scheduler/services/scheduling/api/scheduling/v1"
	"github.com/WillerTravassos/showcase/clinic-scheduler/services/scheduling/internal/clinic"
)

// ListClinicDays returns the days of a clinic in the booking window.
func (h *Handler) ListClinicDays(
	ctx context.Context,
	req *schedulingv1.ListClinicDaysRequest,
) (*schedulingv1.ListClinicDaysResponse, error) {
	id, err := clinic.ParseID(req.GetClinicId())
	if err != nil {
		return nil, invalid(err)
	}

	ctx = identify(ctx, id)

	found, err := h.clinics.Find(ctx, id)
	if err != nil {
		return nil, h.failed(ctx, "list clinic days", err)
	}

	days, err := found.Days(h.clock.Now())
	if err != nil {
		return nil, h.failed(ctx, "list clinic days", err)
	}

	resp := &schedulingv1.ListClinicDaysResponse{ClinicName: found.Name()}
	for _, day := range days {
		resp.Days = append(resp.Days, &schedulingv1.ClinicDay{Date: day.Date.String(), Status: dayStatus(day.Status)})
	}

	return resp, nil
}

func dayStatus(status clinic.DayStatus) schedulingv1.DayStatus {
	switch status {
	case clinic.Open:
		return schedulingv1.DayStatus_DAY_STATUS_OPEN
	case clinic.Closed:
		return schedulingv1.DayStatus_DAY_STATUS_CLOSED
	case clinic.Holiday:
		return schedulingv1.DayStatus_DAY_STATUS_HOLIDAY
	default:
		return schedulingv1.DayStatus_DAY_STATUS_UNSPECIFIED
	}
}
