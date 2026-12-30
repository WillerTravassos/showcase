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
