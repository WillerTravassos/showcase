package dsl

import (
	"context"
	"fmt"
	nethttp "net/http"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/WillerTravassos/showcase/clinic-scheduler/test/acceptance/driver/http"
)

// CliniquePlateau is the reference of the clinic the seeder creates: in Quebec, on Montréal
// time, open Monday to Friday.
const CliniquePlateau = "clinique-plateau"

// bookable is the word an English page shows on a day a patient can book.
const bookable = "Open"

// LookAtBookableDays opens the page of the clinic's days, in English, and returns the days
// it shows as bookable, in page order, each written as "2026-12-01". It fails when the
// portal does not show the page.
func LookAtBookableDays(ctx context.Context, clinic string) ([]string, error) {
	client, err := http.New(ctx)
	if err != nil {
		return nil, fmt.Errorf("look at the bookable days of %s: %w", clinic, err)
	}

	page, err := client.Get(ctx, patientPortalURL+"clinics/"+clinic)
	if err != nil {
		return nil, fmt.Errorf("look at the bookable days of %s: %w", clinic, err)
	}

	if page.Status != nethttp.StatusOK {
		return nil, fmt.Errorf("look at the bookable days of %s: status %d", clinic, page.Status)
	}

	return bookableDays(page), nil
}

// bookableDays returns the days page shows as bookable, in page order.
func bookableDays(page *http.Page) []string {
	var days []string

	// Each day is a list item: its date in a time element, then the word that says whether
	// it can be booked.
	page.Document.Find("main li:has(time)").Each(func(_ int, item *goquery.Selection) {
		date := item.Find("time")
		if word := strings.TrimSpace(item.Contents().NotSelection(date).Text()); word == bookable {
			days = append(days, date.AttrOr("datetime", ""))
		}
	})

	return days
}

// OpenClinic opens the page of clinic, in English, whether or not the clinic exists.
func OpenClinic(ctx context.Context, clinic string) (*LocalizedPage, error) {
	client, err := http.New(ctx)
	if err != nil {
		return nil, fmt.Errorf("open the page of %s: %w", clinic, err)
	}

	page, err := client.Get(ctx, patientPortalURL+"clinics/"+clinic)
	if err != nil {
		return nil, fmt.Errorf("open the page of %s: %w", clinic, err)
	}

	return localized(page), nil
}
