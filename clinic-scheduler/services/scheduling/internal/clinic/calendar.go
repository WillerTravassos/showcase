package clinic

import (
	"fmt"
	"time"

	"github.com/rickar/cal/v2"
	"github.com/rickar/cal/v2/ca"
)

// timeOfDayLayout is a 24-hour clock with two-digit hours.
const timeOfDayLayout = "15:04"

// Date is a calendar day with no time zone, written "2026-12-01". Dates compare in calendar
// order.
type Date string

// ParseDate returns s as a [Date].
func ParseDate(s string) (Date, error) {
	if _, err := time.Parse(time.DateOnly, s); err != nil {
		return "", fmt.Errorf("date %q must be written like 2026-12-01", s)
	}

	return Date(s), nil
}

// String returns the date as text.
func (d Date) String() string {
	return string(d)
}

// dateOf returns the day of t in t's time zone.
func dateOf(t time.Time) Date {
	return Date(t.Format(time.DateOnly))
}

// TimeOfDay is a time on a 24-hour clock with no time zone, written "08:00". Times compare
// in clock order.
type TimeOfDay string

// ParseTimeOfDay returns s as a [TimeOfDay].
func ParseTimeOfDay(s string) (TimeOfDay, error) {
	// Parse also accepts "8:00", which would not compare in clock order.
	if t, err := time.Parse(timeOfDayLayout, s); err != nil || t.Format(timeOfDayLayout) != s {
		return "", fmt.Errorf("time %q must be written like 08:00", s)
	}

	return TimeOfDay(s), nil
}

// String returns the time as text.
func (t TimeOfDay) String() string {
	return string(t)
}

// Jurisdiction is the ISO 3166-2 code of a region whose holidays apply to its clinics.
type Jurisdiction string

// quebec is the only jurisdiction whose holidays have been checked (ADR 0018).
const quebec Jurisdiction = "CA-QC"

// ParseJurisdiction returns s as a [Jurisdiction]. It fails for one whose holidays are not
// known here.
func ParseJurisdiction(s string) (Jurisdiction, error) {
	if j := Jurisdiction(s); j.holidays() != nil {
		return j, nil
	}

	return "", fmt.Errorf("jurisdiction %q is not supported", s)
}

// String returns the code as text.
func (j Jurisdiction) String() string {
	return string(j)
}

// isHoliday reports whether date is a holiday in the jurisdiction.
func (j Jurisdiction) isHoliday(date time.Time) bool {
	for _, holiday := range j.holidays() {
		if _, observed := holiday.Calc(date.Year()); dateOf(observed) == dateOf(date) {
			return true
		}
	}

	return false
}

// holidays lists the jurisdiction's holidays, or nil when it is not supported.
//
// Quebec's are the statutory holidays of the CNESST (its labour standards board):
// https://www.cnesst.gouv.qc.ca/en/working-conditions/leave/statutory-holidays/list-paid-statutory-holidays
func (j Jurisdiction) holidays() []*cal.Holiday {
	switch j {
	case quebec:
		// The holiday is the Monday after when the date is a Sunday, never when it is a
		// Saturday.
		sundayToMonday := []cal.AltDay{{Day: time.Sunday, Offset: 1}}

		return []*cal.Holiday{
			onItsDate(ca.NewYear),
			ca.GoodFriday,
			ca.VictoriaDay, // Same day as Quebec's National Patriots' Day.
			//nolint:mnd // June 24, the National Holiday, which the library does not have.
			{Month: time.June, Day: 24, Observed: sundayToMonday, Func: cal.CalcDayOfMonth},
			ca.CanadaDay.Clone(&cal.Holiday{Observed: sundayToMonday}),
			ca.LabourDay,
			ca.ThanksgivingDay,
			onItsDate(ca.ChristmasDay),
		}
	default:
		return nil
	}
}

// onItsDate returns holiday without its rule that moves it off a weekend.
func onItsDate(holiday *cal.Holiday) *cal.Holiday {
	return holiday.Clone(&cal.Holiday{Observed: []cal.AltDay{}})
}
