package acceptance_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/WillerTravassos/showcase/clinic-scheduler/test/acceptance/dsl"
)

// Scenario: Themes: the calm look shows in light and in dark.
//
// Needs a browser: only a browser computes the colours a page shows. Each patient's device
// prefers the other theme, so the look comes from the theme they picked.
func TestPatientPortalShowsTheCalmLookInThePickedTheme(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ picked, device dsl.Theme }{
		{picked: dsl.LightTheme, device: dsl.DarkTheme},
		{picked: dsl.DarkTheme, device: dsl.LightTheme},
	} {
		t.Run(string(tc.picked), func(t *testing.T) {
			t.Parallel()

			patient, err := dsl.NewPatientOnDevice(t.Context(), tc.device)
			require.NoError(t, err)
			t.Cleanup(patient.Leave)

			_, err = patient.OpenHome()
			require.NoError(t, err, "the patient should open the home page")
			_, err = patient.PickTheme(tc.picked)
			require.NoError(t, err, "the patient should pick the %s theme", tc.picked)

			_, err = patient.OpenHome()
			require.NoError(t, err, "the patient should open the home page again")

			look, err := patient.Look()
			require.NoError(t, err, "the patient should see the home page")
			assert.Equal(t, tc.picked, look.Page, "the page should use the picked theme's colours")
			assert.Equal(t, tc.picked, look.MainColumn, "the main column should use the picked theme's colours")
			assert.Equal(
				t,
				[]dsl.Theme{tc.picked},
				look.PickedThemes,
				"the theme switch should show only the picked theme as picked",
			)
		})
	}
}
