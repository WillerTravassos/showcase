package ingress_test

import (
	"net/http"
	"strings"
	"testing"

	"connectrpc.com/connect/v2"
	"github.com/PuerkitoBio/goquery"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	schedulingv1 "github.com/WillerTravassos/showcase/clinic-scheduler/services/scheduling/api/scheduling/v1"
	"github.com/WillerTravassos/showcase/clinic-scheduler/services/scheduling/api/scheduling/v1/schedulingv1connectmock"
)

func TestClinicSelectionLinksToEachClinicInThePatientsLanguage(t *testing.T) {
	t.Parallel()

	listed := &schedulingv1.ListClinicsResponse{Clinics: []*schedulingv1.ClinicSummary{
		{ClinicId: "clinique-plateau", Name: "Clinique Plateau"},
		{ClinicId: "clinique-rosemont", Name: "Clinique Rosemont"},
	}}

	for language, heading := range map[string]string{"en": "Choose a clinic", "fr": "Choisissez une clinique"} {
		clinics := schedulingv1connectmock.NewClinicQueryServiceClient(t)
		clinics.EXPECT().ListClinics(mock.Anything, mock.Anything).Return(listed, nil)

		resp, _ := openPage(t, "/clinics", language, clinics)
		page, err := goquery.NewDocumentFromReader(resp.Body)
		require.NoError(t, err)
		require.NoError(t, resp.Body.Close())

		links := page.Find("main a").Map(func(_ int, link *goquery.Selection) string {
			return link.Text() + " " + link.AttrOr("href", "")
		})

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Equal(t, heading, page.Find("h1").Text())
		assert.Equal(
			t,
			[]string{"Clinique Plateau /clinics/clinique-plateau", "Clinique Rosemont /clinics/clinique-rosemont"},
			links,
		)
	}
}

func TestClinicSelectionFailsWhenSchedulingIsUnreachable(t *testing.T) {
	t.Parallel()

	clinics := schedulingv1connectmock.NewClinicQueryServiceClient(t)
	clinics.EXPECT().
		ListClinics(mock.Anything, mock.Anything).
		Return(nil, connect.NewError(connect.CodeUnavailable, "connection refused"))

	resp, logged := openPage(t, "/clinics", "en", clinics)
	require.NoError(t, resp.Body.Close())

	assert.Equal(t, http.StatusBadGateway, resp.StatusCode)
	assert.Equal(t, 1, strings.Count(logged, "\n"), "the failure is logged once")
	assert.Contains(t, logged, `"level":"ERROR"`)
	assert.Contains(t, logged, `"error.type":"unavailable"`)
}
