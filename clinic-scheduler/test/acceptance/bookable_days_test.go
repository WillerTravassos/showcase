package acceptance_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/WillerTravassos/showcase/clinic-scheduler/test/acceptance/dsl"
)

// Scenario: 45-day window: only days within 45 days are bookable.
func TestOnlyClinicDaysWithin45DaysAreBookable(t *testing.T) {
	t.Parallel()

	today, err := dsl.TodayInMontreal()
	require.NoError(t, err)

	bookable, err := dsl.LookAtBookableDays(t.Context(), dsl.CliniquePlateau)

	require.NoError(t, err, "the patient should see the days of Clinique Plateau")
	assert.Equal(
		t,
		dsl.MondaysToFridaysExcept(dsl.QuebecHoliday, today, today.AddDate(0, 0, 45)),
		bookable,
		"every Monday to Friday from today to 45 days ahead, except Quebec holidays, should be bookable, and no other day",
	)
}

// Scenario: Holidays: a Quebec holiday is never bookable.
func TestQuebecHolidaysAreNeverBookable(t *testing.T) {
	t.Parallel()

	today, err := dsl.TodayInMontreal()
	require.NoError(t, err)

	holidays := dsl.HolidaysOnMondaysToFridays(dsl.QuebecHoliday, today, today.AddDate(0, 0, 45))
	if len(holidays) == 0 {
		t.Skip("no Quebec holiday falls on a Monday to Friday in the next 45 days")
	}

	bookable, err := dsl.LookAtBookableDays(t.Context(), dsl.CliniquePlateau)

	require.NoError(t, err, "the patient should see the days of Clinique Plateau")
	require.NotEmpty(t, bookable, "other days should be bookable")

	for _, holiday := range holidays {
		assert.NotContains(t, bookable, holiday, "a Quebec holiday should not be bookable")
	}
}

// Scenario: Unknown clinic: not found.
func TestUnknownClinicIsNotFound(t *testing.T) {
	t.Parallel()

	page, err := dsl.OpenClinic(t.Context(), "clinique-inconnue")

	require.NoError(t, err)
	assert.Equal(t, "Clinic not found", page.Heading, "the patient should be told the clinic was not found")
}
