package ingress

import (
	"net/http"

	"connectrpc.com/connect/v2"

	"github.com/WillerTravassos/showcase/clinic-scheduler/services/patient-web/web/components"
	"github.com/WillerTravassos/showcase/clinic-scheduler/services/patient-web/web/pages"
	schedulingv1 "github.com/WillerTravassos/showcase/clinic-scheduler/services/scheduling/api/scheduling/v1"
)

// clinicSelection renders the clinics a patient can choose, in the patient's language.
func (h *Handler) clinicSelection(w http.ResponseWriter, r *http.Request) {
	listed, err := h.clinics.ListClinics(r.Context(), &schedulingv1.ListClinicsRequest{})
	if err != nil {
		h.fail(r.Context(), w, "list clinics", connect.CodeOf(err).String(), http.StatusBadGateway, err)

		return
	}

	view := pages.ClinicSelectionView{Layout: h.layoutView(r)}
	for _, c := range listed.GetClinics() {
		view.Clinics = append(view.Clinics, components.ClinicOption{ID: c.GetClinicId(), Name: c.GetName()})
	}

	h.render(r.Context(), w, "render clinic selection page", http.StatusOK, pages.ClinicSelection(h.localizer(r), view))
}
