package ingress

import (
	"context"

	schedulingv1 "github.com/WillerTravassos/showcase/clinic-scheduler/services/scheduling/api/scheduling/v1"
)

// ListClinics returns the clinics a patient can choose from.
func (h *Handler) ListClinics(
	ctx context.Context,
	_ *schedulingv1.ListClinicsRequest,
) (*schedulingv1.ListClinicsResponse, error) {
	clinics, err := h.clinics.List(ctx)
	if err != nil {
		return nil, h.failed(ctx, "list clinics", err)
	}

	resp := &schedulingv1.ListClinicsResponse{}
	for _, c := range clinics {
		resp.Clinics = append(resp.Clinics, &schedulingv1.ClinicSummary{ClinicId: c.ID.String(), Name: c.Name})
	}

	return resp, nil
}
