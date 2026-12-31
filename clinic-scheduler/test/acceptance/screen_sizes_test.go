package acceptance_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/WillerTravassos/showcase/clinic-scheduler/test/acceptance/dsl"
)

// Scenario: Screen sizes: the home page fits phone, tablet, and desktop.
//
// Needs a browser: only a browser lays the page out on a screen.
func TestPatientPortalHomeFitsPhoneTabletAndDesktop(t *testing.T) {
	t.Parallel()

	for _, language := range []dsl.Language{dsl.English, dsl.French} {
		for _, theme := range []dsl.Theme{dsl.LightTheme, dsl.DarkTheme} {
			for _, screen := range []dsl.Screen{dsl.SmallPhone, dsl.LargePhone, dsl.Tablet, dsl.Desktop} {
				t.Run(fmt.Sprintf("%s %s %dpx", language, theme, screen), func(t *testing.T) {
					t.Parallel()
					requireHomeFits(t, language, theme, screen)
				})
			}
		}
	}
}

// requireHomeFits opens the home page in the language and theme on the screen, and checks
// that the patient sees all of it without scrolling sideways.
func requireHomeFits(t *testing.T, language dsl.Language, theme dsl.Theme, screen dsl.Screen) {
	t.Helper()

	patient, err := dsl.NewPatientOnDevice(t.Context(), theme)
	require.NoError(t, err)
	t.Cleanup(patient.Leave)
	require.NoError(t, patient.UseScreen(screen))

	home, err := patient.OpenHome()
	require.NoError(t, err, "the patient should open the home page")
	require.Equal(t, theme, home.Theme, "the home page should be in the %s theme", theme)
	require.NoError(t, patient.ReadIn(language), "the patient should read the home page in %s", language)

	fit, err := patient.Fit(screen)
	require.NoError(t, err, "the patient should see the home page")
	assert.False(t, fit.ScrollsSideways, "the page should fit the screen; it is %.0fpx wide", fit.PageWidth)
	assert.Empty(t, fit.CutOff, "every part of the page should show in full")
}

// Scenario: Screen sizes: the bookable days fit phone, tablet, and desktop.
//
// Needs a browser: only a browser lays the page out on a screen.
func TestBookableDaysFitPhoneTabletAndDesktop(t *testing.T) {
	t.Parallel()

	for _, language := range []dsl.Language{dsl.English, dsl.French} {
		for _, theme := range []dsl.Theme{dsl.LightTheme, dsl.DarkTheme} {
			for _, screen := range []dsl.Screen{dsl.SmallPhone, dsl.LargePhone, dsl.Tablet, dsl.Desktop} {
				t.Run(fmt.Sprintf("%s %s %dpx", language, theme, screen), func(t *testing.T) {
					t.Parallel()
					requireBookableDaysFit(t, language, theme, screen)
				})
			}
		}
	}
}

// requireBookableDaysFit opens the bookable days of Clinique Plateau in the language and
// theme on the screen, and checks that the patient sees every day and every control
// without scrolling sideways, and that every control is large enough to press.
func requireBookableDaysFit(t *testing.T, language dsl.Language, theme dsl.Theme, screen dsl.Screen) {
	t.Helper()

	patient, err := dsl.NewPatientOnDevice(t.Context(), theme)
	require.NoError(t, err)
	t.Cleanup(patient.Leave)
	require.NoError(t, patient.UseScreen(screen))

	page, err := patient.OpenClinic(dsl.CliniquePlateau)
	require.NoError(t, err, "the patient should open the bookable days")
	require.Equal(t, theme, page.Theme, "the bookable days should be in the %s theme", theme)
	require.NoError(t, patient.ReadIn(language), "the patient should read the bookable days in %s", language)

	fit, err := patient.Fit(screen)
	require.NoError(t, err, "the patient should see the bookable days")
	assert.False(t, fit.ScrollsSideways, "the page should fit the screen; it is %.0fpx wide", fit.PageWidth)
	assert.Empty(t, fit.CutOff, "every part of the page should show in full")

	cutOff, err := patient.DaysCutOff(screen)
	require.NoError(t, err, "the patient should see the days")
	assert.Empty(t, cutOff, "every day should show in full")

	tooSmall, err := patient.ControlsTooSmallToPress()
	require.NoError(t, err, "the patient should see the controls")
	assert.Empty(t, tooSmall, "every control should be at least 44px wide and 44px tall")
}

// Every page fits the same screens (AGENTS.md, "Screen sizes").
//
// Needs a browser: only a browser lays the page out on a screen.
func TestClinicSelectionFitsPhoneTabletAndDesktop(t *testing.T) {
	t.Parallel()

	for _, language := range []dsl.Language{dsl.English, dsl.French} {
		for _, theme := range []dsl.Theme{dsl.LightTheme, dsl.DarkTheme} {
			for _, screen := range []dsl.Screen{dsl.SmallPhone, dsl.LargePhone, dsl.Tablet, dsl.Desktop} {
				t.Run(fmt.Sprintf("%s %s %dpx", language, theme, screen), func(t *testing.T) {
					t.Parallel()
					requireClinicSelectionFits(t, language, theme, screen)
				})
			}
		}
	}
}

// requireClinicSelectionFits opens the page where a patient chooses a clinic in the
// language and theme on the screen, and checks that the patient sees all of it without
// scrolling sideways, and that every control is large enough to press.
func requireClinicSelectionFits(t *testing.T, language dsl.Language, theme dsl.Theme, screen dsl.Screen) {
	t.Helper()

	patient, err := dsl.NewPatientOnDevice(t.Context(), theme)
	require.NoError(t, err)
	t.Cleanup(patient.Leave)
	require.NoError(t, patient.UseScreen(screen))

	page, err := patient.OpenClinicSelection()
	require.NoError(t, err, "the patient should open the clinic selection")
	require.Equal(t, theme, page.Theme, "the clinic selection should be in the %s theme", theme)
	require.NoError(t, patient.ReadIn(language), "the patient should read the clinic selection in %s", language)

	fit, err := patient.Fit(screen)
	require.NoError(t, err, "the patient should see the clinic selection")
	assert.False(t, fit.ScrollsSideways, "the page should fit the screen; it is %.0fpx wide", fit.PageWidth)
	assert.Empty(t, fit.CutOff, "every part of the page should show in full")

	tooSmall, err := patient.ControlsTooSmallToPress()
	require.NoError(t, err, "the patient should see the controls")
	assert.Empty(t, tooSmall, "every control should be at least 44px wide and 44px tall")
}
