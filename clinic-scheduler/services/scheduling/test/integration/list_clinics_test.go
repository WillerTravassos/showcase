package integration_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	schedulingv1 "github.com/WillerTravassos/showcase/clinic-scheduler/services/scheduling/api/scheduling/v1"
)

// Scenario: Start: a patient chooses a clinic from the home page.
func TestClinicsAreListedByName(t *testing.T) {
	t.Parallel()

	s := startAt(t, "2026-11-20 09:00")

	none, err := s.queries.ListClinics(t.Context(), &schedulingv1.ListClinicsRequest{})
	require.NoError(t, err)
	assert.Empty(t, none.GetClinics())

	// Neither the order of creation nor of the references is the order of the names.
	for _, clinic := range []struct{ id, name string }{
		{id: "a", name: "Clinique Rosemont"},
		{id: "b", name: "Clinique Plateau"},
	} {
		req := createPlateau()
		req.ClinicId = clinic.id
		req.Name = clinic.name
		_, err = s.commands.CreateClinic(t.Context(), req)
		require.NoError(t, err)
	}

	listed, err := s.queries.ListClinics(t.Context(), &schedulingv1.ListClinicsRequest{})
	require.NoError(t, err)

	var clinics []string
	for _, clinic := range listed.GetClinics() {
		clinics = append(clinics, clinic.GetClinicId()+" "+clinic.GetName())
	}

	assert.Equal(t, []string{"b Clinique Plateau", "a Clinique Rosemont"}, clinics)
}
