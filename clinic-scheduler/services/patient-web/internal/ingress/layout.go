package ingress

import (
	"net/http"

	"github.com/WillerTravassos/showcase/clinic-scheduler/services/patient-web/web/components"
)

// layoutView returns the layout of the page r asked for.
func (h *Handler) layoutView(r *http.Request) components.LayoutView {
	return components.LayoutView{Theme: pickedTheme(r), Path: r.URL.Path, Version: h.version}
}
