package acceptance_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/WillerTravassos/showcase/clinic-scheduler/test/acceptance/dsl"
)

// Scenario: Start: a patient chooses a clinic from the home page.
func TestPatientChoosesAClinicFromTheHomePage(t *testing.T) {
	t.Parallel()

	today, err := dsl.TodayInMontreal()
	require.NoError(t, err)

	patient, err := dsl.NewPatient(t.Context())
	require.NoError(t, err)

	_, err = patient.OpenHome(t.Context())
	require.NoError(t, err, "the patient should open the home page")

	clinics, err := patient.BookAppointment(t.Context())
	require.NoError(t, err, "the home page should let the patient book an appointment")
	assert.Subset(
		t,
		clinics,
		[]string{"Clinique Plateau", "Clinique Rosemont"},
		"the patient should be able to choose either clinic",
	)

	bookable, err := patient.ChooseClinic(t.Context(), "Clinique Rosemont")
	require.NoError(t, err, "the patient should choose Clinique Rosemont")
	assert.Equal(
		t,
		dsl.TuesdaysToSaturdaysExcept(dsl.QuebecHoliday, today, today.AddDate(0, 0, 45)),
		bookable,
		"the patient should see the bookable days of Clinique Rosemont, open Tuesday to Saturday",
	)
}
