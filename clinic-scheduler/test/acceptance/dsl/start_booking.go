package dsl

import (
	"context"
	"errors"
	"fmt"
	nethttp "net/http"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// clinicSelectionURL is the page where a patient chooses a clinic.
const clinicSelectionURL = patientPortalURL + "clinics"

// BookAppointment presses "Book appointment" on the page the patient is on, and returns the
// names of the clinics they can choose, in page order. It fails when the page does not
// offer to book an appointment.
func (p *Patient) BookAppointment(ctx context.Context) ([]string, error) {
	if err := p.follow(ctx, "Book appointment"); err != nil {
		return nil, fmt.Errorf("book an appointment: %w", err)
	}

	return p.page.Document.Find("main li a[href]").Map(func(_ int, link *goquery.Selection) string {
		return strings.TrimSpace(link.Text())
	}), nil
}

// ChooseClinic presses the clinic called name on the page the patient is on, and returns
// the days the next page shows as bookable, as [LookAtBookableDays] does. It fails when the
// page does not offer the clinic.
func (p *Patient) ChooseClinic(ctx context.Context, name string) ([]string, error) {
	if err := p.follow(ctx, name); err != nil {
		return nil, fmt.Errorf("choose %s: %w", name, err)
	}

	return bookableDays(p.page), nil
}

// follow opens the page that the link labelled label leads to.
func (p *Patient) follow(ctx context.Context, label string) error {
	if p.page == nil {
		return errors.New("the patient has no page open")
	}

	link := p.page.Document.Find("main a[href]").FilterFunction(func(_ int, a *goquery.Selection) bool {
		return strings.TrimSpace(a.Text()) == label
	})
	if link.Length() == 0 {
		return fmt.Errorf("the page offers no link %q", label)
	}

	address, err := p.page.URL.Parse(link.AttrOr("href", ""))
	if err != nil {
		return fmt.Errorf("parse the address of the link %q: %w", label, err)
	}

	page, err := p.client.Get(ctx, address.String())
	if err != nil {
		return fmt.Errorf("follow the link %q: %w", label, err)
	}

	if page.Status != nethttp.StatusOK {
		return fmt.Errorf("follow the link %q: status %d", label, page.Status)
	}

	p.page = page

	return nil
}

// OpenClinicSelection opens the page where a patient chooses a clinic and returns how it
// looks.
func (p *PatientOnDevice) OpenClinicSelection() (*FirstPaint, error) {
	if err := p.session.Open(clinicSelectionURL); err != nil {
		return nil, fmt.Errorf("open the clinic selection: %w", err)
	}

	return p.shown()
}

// CheckClinicSelectionAccessibility does what [CheckPatientPortalHomeAccessibility] does,
// on the page where a patient chooses a clinic.
func CheckClinicSelectionAccessibility(ctx context.Context, theme Theme) ([]string, error) {
	return checkAccessibility(ctx, clinicSelectionURL, theme)
}
