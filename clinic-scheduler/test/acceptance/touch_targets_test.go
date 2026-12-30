package acceptance_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/WillerTravassos/showcase/clinic-scheduler/test/acceptance/dsl"
)

// Scenario: Touch targets: every control is large enough to press.
//
// Needs a browser: only a browser knows how large it draws a control.
func TestPatientPortalHomeControlsAreLargeEnoughToPress(t *testing.T) {
	t.Parallel()

	for _, language := range []dsl.Language{dsl.English, dsl.French} {
		for _, theme := range []dsl.Theme{dsl.LightTheme, dsl.DarkTheme} {
			t.Run(fmt.Sprintf("%s %s", language, theme), func(t *testing.T) {
				t.Parallel()

				patient, err := dsl.NewPatientOnDevice(t.Context(), theme)
				require.NoError(t, err)
				t.Cleanup(patient.Leave)
				require.NoError(t, patient.UseScreen(dsl.SmallPhone))

				home, err := patient.OpenHome()
				require.NoError(t, err, "the patient should open the home page")
				require.Equal(t, theme, home.Theme, "the home page should be in the %s theme", theme)
				require.NoError(t, patient.ReadIn(language), "the patient should read the home page in %s", language)

				tooSmall, err := patient.ControlsTooSmallToPress()
				require.NoError(t, err, "the patient should see the controls")
				assert.Empty(t, tooSmall, "every control should be at least 44px wide and 44px tall")
			})
		}
	}
}
