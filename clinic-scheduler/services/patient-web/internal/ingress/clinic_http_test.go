package ingress_test

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect/v2"
	"github.com/PuerkitoBio/goquery"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/trace/noop"

	"github.com/WillerTravassos/showcase/clinic-scheduler/internal/logctx"
	"github.com/WillerTravassos/showcase/clinic-scheduler/services/patient-web/internal/ingress"
	"github.com/WillerTravassos/showcase/clinic-scheduler/services/patient-web/web"
	schedulingv1 "github.com/WillerTravassos/showcase/clinic-scheduler/services/scheduling/api/scheduling/v1"
	"github.com/WillerTravassos/showcase/clinic-scheduler/services/scheduling/api/scheduling/v1/schedulingv1connectmock"
)

// openClinic opens Clinique Plateau's page in language when scheduling answers with days
// or err. It returns the response and what the portal logged.
func openClinic(
	t *testing.T,
	language string,
	days *schedulingv1.ListClinicDaysResponse,
	err error,
) (*http.Response, string) {
	t.Helper()

	clinics := schedulingv1connectmock.NewClinicQueryServiceClient(t)
	clinics.EXPECT().
		ListClinicDays(mock.Anything, &schedulingv1.ListClinicDaysRequest{ClinicId: "clinique-plateau"}).
		Return(days, err)

	return openPage(t, "/clinics/clinique-plateau", language, clinics)
}

// openPage opens the page at path in language, with scheduling answering through clinics.
// It returns the response and what the portal logged.
func openPage(
	t *testing.T,
	path, language string,
	clinics *schedulingv1connectmock.ClinicQueryServiceClient,
) (*http.Response, string) {
	t.Helper()

	catalogue, err := web.Catalogue()
	require.NoError(t, err)

	var logged bytes.Buffer

	logger := slog.New(logctx.NewHandler(slog.NewJSONHandler(&logged, nil)))
	handler := ingress.NewHandler(logger, catalogue, "1.2.3", clinics, noop.NewTracerProvider())

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	req.Header.Set("Accept-Language", language)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	return rec.Result(), logged.String()
}

func TestClinicPageShowsEachDayInThePatientsLanguage(t *testing.T) {
	t.Parallel()

	days := &schedulingv1.ListClinicDaysResponse{
		ClinicName: "Clinique Plateau",
		Days: []*schedulingv1.ClinicDay{
			{Date: "2026-12-24", Status: schedulingv1.DayStatus_DAY_STATUS_OPEN},
			{Date: "2026-12-25", Status: schedulingv1.DayStatus_DAY_STATUS_HOLIDAY},
			{Date: "2026-12-26", Status: schedulingv1.DayStatus_DAY_STATUS_CLOSED},
			{Date: "2027-02-01", Status: 99},
		},
	}

	for language, want := range map[string][]string{
		"en": {"Thu 24 Dec Open", "Fri 25 Dec Holiday", "Sat 26 Dec Closed", "Mon 1 Feb Closed"},
		"fr": {"jeu. 24 déc. Ouvert", "ven. 25 déc. Férié", "sam. 26 déc. Fermé", "lun. 1 févr. Fermé"},
	} {
		resp, _ := openClinic(t, language, days, nil)
		page, err := goquery.NewDocumentFromReader(resp.Body)
		require.NoError(t, err)
		require.NoError(t, resp.Body.Close())

		shown := page.Find("main li").Map(func(_ int, day *goquery.Selection) string {
			return strings.Join(strings.Fields(day.Find("time").Text()+" "+day.Children().Last().Text()), " ")
		})

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Equal(t, want, shown)
		assert.Equal(t, 3, page.Find("main li.border-dashed").Length(), "only the open day has no dashed outline")
		assert.Contains(t, page.Find("main").Text(), "Clinique Plateau")
	}
}

func TestClinicPageNamesEveryWeekdayAndMonth(t *testing.T) {
	t.Parallel()

	// The first seven days of each month hold every weekday.
	year := &schedulingv1.ListClinicDaysResponse{}

	for month := range 12 {
		for day := range 7 {
			date := time.Date(2027, time.January+time.Month(month), 1+day, 0, 0, 0, 0, time.UTC)
			year.Days = append(year.Days, &schedulingv1.ClinicDay{Date: date.Format(time.DateOnly)})
		}
	}

	for _, language := range []string{"en", "fr"} {
		resp, logged := openClinic(t, language, year, nil)
		require.NoError(t, resp.Body.Close())

		assert.Equal(t, http.StatusOK, resp.StatusCode, logged)
	}
}

func TestUnknownClinicIsNotFoundInThePatientsLanguage(t *testing.T) {
	t.Parallel()

	for _, code := range []connect.Code{connect.CodeNotFound, connect.CodeInvalidArgument} {
		for language, want := range map[string]string{"en": "Clinic not found", "fr": "Clinique introuvable"} {
			resp, logged := openClinic(t, language, nil, connect.NewError(code, "internal detail"))
			page, err := goquery.NewDocumentFromReader(resp.Body)
			require.NoError(t, err)
			require.NoError(t, resp.Body.Close())

			assert.Equal(t, http.StatusNotFound, resp.StatusCode)
			assert.Equal(t, want, page.Find("main").Text(), "nothing but the message")
			assert.Equal(t, want, page.Find("title").Text())
			assert.Empty(t, logged, "a wrong address is not a failure")
		}
	}
}

func TestClinicPageFailsWhenADateCannotBeRead(t *testing.T) {
	t.Parallel()

	days := &schedulingv1.ListClinicDaysResponse{Days: []*schedulingv1.ClinicDay{{Date: "24/12/2026"}}}

	resp, logged := openClinic(t, "en", days, nil)
	require.NoError(t, resp.Body.Close())

	assert.Equal(t, http.StatusBadGateway, resp.StatusCode)
	assert.Contains(t, logged, `"error.type":"invalid_response"`)
}

func TestClinicPageFailsWithoutDetailsWhenSchedulingIsUnreachable(t *testing.T) {
	t.Parallel()

	unreachable := connect.NewError(connect.CodeUnavailable, "dial tcp scheduling:80: connection refused")

	resp, logged := openClinic(t, "en", nil, unreachable)
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)

	require.NoError(t, err)
	assert.Equal(t, http.StatusBadGateway, resp.StatusCode)
	assert.Equal(t, "Bad Gateway\n", string(body))
	assert.Equal(t, 1, strings.Count(logged, "\n"), "the failure is logged once")
	assert.Contains(t, logged, `"level":"ERROR"`)
	assert.Contains(t, logged, `"clinic.clinic.id":"clinique-plateau"`)
	assert.Contains(t, logged, `"error.type":"unavailable"`)
}
