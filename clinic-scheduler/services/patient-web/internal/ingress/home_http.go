package ingress

import (
	"net/http"

	"github.com/WillerTravassos/showcase/clinic-scheduler/services/patient-web/web/pages"
)

// home renders the patient portal home page in the patient's language.
func (h *Handler) home(w http.ResponseWriter, r *http.Request) {
	h.render(r.Context(), w, "render home page", pages.Home(h.localizer(r), pages.HomeView{Layout: h.layoutView(r)}))
}
