// Package integration_test checks the scheduling API against the Postgres that Tilt runs.
package integration_test

import (
	"log/slog"
	"maps"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/WillerTravassos/showcase/clinic-scheduler/internal/testdb"
	schedulingv1 "github.com/WillerTravassos/showcase/clinic-scheduler/services/scheduling/api/scheduling/v1"
	"github.com/WillerTravassos/showcase/clinic-scheduler/services/scheduling/api/scheduling/v1/schedulingv1connect"
	"github.com/WillerTravassos/showcase/clinic-scheduler/services/scheduling/internal/clinic"
	"github.com/WillerTravassos/showcase/clinic-scheduler/services/scheduling/internal/ingress"
	"github.com/WillerTravassos/showcase/clinic-scheduler/services/scheduling/internal/ingressmock"
	"github.com/WillerTravassos/showcase/clinic-scheduler/services/scheduling/migrations"
)

const (
	plateau = "clinique-plateau"
	// databasePort is where Tilt forwards the scheduling database.
	databasePort = 5432
)

// scheduling is the API running on its own database.
type scheduling struct {
	queries  schedulingv1connect.ClinicQueryServiceClient
	commands schedulingv1connect.ClinicCommandServiceClient
	database *pgxpool.Pool
	spans    *tracetest.SpanRecorder
}

// startAt runs the API with the clock stopped at now, written "2026-11-20 09:00" in
// Montréal time.
func startAt(t *testing.T, now string) *scheduling {
	t.Helper()

	montreal, err := time.LoadLocation("America/Toronto")
	require.NoError(t, err)
	at, err := time.ParseInLocation("2006-01-02 15:04", now, montreal)
	require.NoError(t, err)

	clock := ingressmock.NewClock(t)
	clock.EXPECT().Now().Return(at.UTC()).Maybe()

	database := testdb.New(t, "scheduling", databasePort, migrations.Files)
	spans := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans))
	handler, err := ingress.NewHandler(
		slog.New(slog.DiscardHandler),
		clinic.NewRepository(database),
		clock,
		provider,
	)
	require.NoError(t, err)

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	client := connect.NewClient(connecthttp.NewTransport(server.Client(), server.URL))

	return &scheduling{
		queries:  schedulingv1connect.NewClinicQueryServiceClient(client),
		commands: schedulingv1connect.NewClinicCommandServiceClient(client),
		database: database,
		spans:    spans,
	}
}

// openPlateau creates Clinique Plateau, open Monday to Friday.
func (s *scheduling) openPlateau(t *testing.T) {
	t.Helper()

	_, err := s.commands.CreateClinic(t.Context(), createPlateau())
	require.NoError(t, err)
	_, err = s.commands.SetWeeklyHours(t.Context(), mondayToFriday())
	require.NoError(t, err)
}

func createPlateau() *schedulingv1.CreateClinicRequest {
	return &schedulingv1.CreateClinicRequest{
		ClinicId:     plateau,
		Name:         "Clinique Plateau",
		Jurisdiction: "CA-QC",
		TimeZone:     "America/Toronto",
	}
}

func mondayToFriday() *schedulingv1.SetWeeklyHoursRequest {
	req := &schedulingv1.SetWeeklyHoursRequest{ClinicId: plateau, From: "2026-01-01"}
	for weekday := schedulingv1.Weekday_WEEKDAY_MONDAY; weekday <= schedulingv1.Weekday_WEEKDAY_FRIDAY; weekday++ {
		req.Hours = append(req.Hours, &schedulingv1.OpeningHours{Weekday: weekday, Opens: "08:00", Closes: "21:00"})
	}

	return req
}

// days returns the status of each listed day of Clinique Plateau, and the dates in order.
func (s *scheduling) days(t *testing.T) (map[string]schedulingv1.DayStatus, []string) {
	t.Helper()

	listed, err := s.queries.ListClinicDays(t.Context(), &schedulingv1.ListClinicDaysRequest{ClinicId: plateau})
	require.NoError(t, err)

	var dates []string

	statuses := make(map[string]schedulingv1.DayStatus)

	for _, day := range listed.GetDays() {
		dates = append(dates, day.GetDate())
		statuses[day.GetDate()] = day.GetStatus()
	}

	return statuses, dates
}

// events counts the stored events.
func (s *scheduling) events(t *testing.T) int {
	t.Helper()

	var count int

	require.NoError(t, s.database.QueryRow(t.Context(), "SELECT count(*) FROM event").Scan(&count))

	return count
}

// Scenario: 45-day window, examples.
func TestBookingWindowFollowsTheDayInMontreal(t *testing.T) {
	t.Parallel()

	for _, now := range []string{
		"2026-11-20 09:00",
		"2026-11-20 23:30", // already 2026-11-21 in UTC
	} {
		t.Run(now, func(t *testing.T) {
			t.Parallel()

			s := startAt(t, now)
			s.openPlateau(t)

			statuses, dates := s.days(t)

			require.Len(t, dates, 46, "today and the 45 days after it")
			assert.IsIncreasing(t, dates)
			assert.Equal(t, "2026-11-20", dates[0])
			assert.Equal(t, "2027-01-04", dates[45])
			assert.Equal(t, schedulingv1.DayStatus_DAY_STATUS_OPEN, statuses["2026-11-20"], "a Friday")
			assert.Equal(t, schedulingv1.DayStatus_DAY_STATUS_CLOSED, statuses["2026-11-21"], "a Saturday")
			assert.Equal(t, schedulingv1.DayStatus_DAY_STATUS_CLOSED, statuses["2026-11-22"], "a Sunday")
			assert.Equal(t, schedulingv1.DayStatus_DAY_STATUS_OPEN, statuses["2026-11-23"], "a Monday")
			assert.Equal(t, schedulingv1.DayStatus_DAY_STATUS_OPEN, statuses["2027-01-04"], "a Monday")
		})
	}
}

// Scenario: Holidays, examples, and the rest of the CNESST list.
func TestQuebecHolidaysAreNotBookable(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		today    string
		holidays []string
	}{
		{today: "2026-11-20", holidays: []string{"2026-12-25", "2027-01-01"}},
		{today: "2027-03-01", holidays: []string{"2027-03-26"}}, // not Easter Monday, March 29
		{today: "2029-06-01", holidays: []string{"2029-06-25", "2029-07-02"}},
		{today: "2027-05-01", holidays: []string{"2027-05-24"}},
		{today: "2027-06-01", holidays: []string{"2027-06-24", "2027-07-01"}},
		{today: "2027-09-01", holidays: []string{"2027-09-06", "2027-10-11"}},
		{today: "2027-12-01", holidays: []string{"2027-12-25", "2028-01-01"}}, // Saturdays, not moved
	} {
		t.Run(tc.today, func(t *testing.T) {
			t.Parallel()

			s := startAt(t, tc.today+" 09:00")
			s.openPlateau(t)

			statuses, dates := s.days(t)

			var holidays []string

			for _, date := range dates {
				if statuses[date] == schedulingv1.DayStatus_DAY_STATUS_HOLIDAY {
					holidays = append(holidays, date)
				}
			}

			assert.Equal(t, tc.holidays, holidays)
		})
	}
}

// Scenario: Holidays, example: Quebec lets the employer choose one of the two Easter days,
// and the clinics close on Good Friday.
func TestEasterMondayIsBookable(t *testing.T) {
	t.Parallel()

	s := startAt(t, "2027-03-01 09:00")
	s.openPlateau(t)

	statuses, _ := s.days(t)

	assert.Equal(t, schedulingv1.DayStatus_DAY_STATUS_OPEN, statuses["2027-03-29"])
}

func TestTheServerSpanNamesTheClinic(t *testing.T) {
	t.Parallel()

	s := startAt(t, "2026-11-20 09:00")
	s.openPlateau(t)
	s.days(t)

	ended := s.spans.Ended()
	listed := ended[len(ended)-1]

	assert.Equal(t, "scheduling.v1.ClinicQueryService/ListClinicDays", listed.Name())
	assert.Contains(t, listed.Attributes(), attribute.String("clinic.clinic.id", plateau))
}

func TestClinicWithoutOpeningHoursIsClosed(t *testing.T) {
	t.Parallel()

	s := startAt(t, "2026-11-20 09:00")
	_, err := s.commands.CreateClinic(t.Context(), createPlateau())
	require.NoError(t, err)

	statuses, _ := s.days(t)

	assert.NotContains(t, slices.Collect(maps.Values(statuses)), schedulingv1.DayStatus_DAY_STATUS_OPEN)
	assert.Equal(t, schedulingv1.DayStatus_DAY_STATUS_CLOSED, statuses["2026-11-20"])
}

func TestWeeklyHoursApplyFromTheirFirstDay(t *testing.T) {
	t.Parallel()

	s := startAt(t, "2026-11-20 09:00")
	s.openPlateau(t)

	saturdays := &schedulingv1.SetWeeklyHoursRequest{
		ClinicId: plateau,
		From:     "2026-12-01",
		Hours: []*schedulingv1.OpeningHours{
			{Weekday: schedulingv1.Weekday_WEEKDAY_SATURDAY, Opens: "10:00", Closes: "14:00"},
			{Weekday: schedulingv1.Weekday_WEEKDAY_SUNDAY, Opens: "10:00", Closes: "14:00"},
		},
	}
	_, err := s.commands.SetWeeklyHours(t.Context(), saturdays)
	require.NoError(t, err)

	statuses, _ := s.days(t)

	assert.Equal(t, schedulingv1.DayStatus_DAY_STATUS_OPEN, statuses["2026-11-30"], "Monday, before the change")
	assert.Equal(t, schedulingv1.DayStatus_DAY_STATUS_CLOSED, statuses["2026-12-01"], "Tuesday, the first day")
	assert.Equal(t, schedulingv1.DayStatus_DAY_STATUS_OPEN, statuses["2026-12-05"], "Saturday, after it")
	assert.Equal(t, schedulingv1.DayStatus_DAY_STATUS_OPEN, statuses["2026-12-06"], "Sunday, after it")
}

func TestHoursSetAgainFromTheSameDayReplaceTheEarlierOnes(t *testing.T) {
	t.Parallel()

	s := startAt(t, "2026-11-20 09:00")
	s.openPlateau(t)

	withoutMondays := mondayToFriday()
	withoutMondays.Hours = withoutMondays.GetHours()[1:]
	_, err := s.commands.SetWeeklyHours(t.Context(), withoutMondays)
	require.NoError(t, err)

	statuses, _ := s.days(t)

	assert.Equal(t, schedulingv1.DayStatus_DAY_STATUS_CLOSED, statuses["2026-11-23"], "a Monday")
	assert.Equal(t, schedulingv1.DayStatus_DAY_STATUS_OPEN, statuses["2026-11-24"], "a Tuesday")
}

func TestRepeatedCommandsChangeNothing(t *testing.T) {
	t.Parallel()

	s := startAt(t, "2026-11-20 09:00")
	s.openPlateau(t)
	before := s.events(t)

	_, err := s.commands.CreateClinic(t.Context(), createPlateau())
	assert.Equal(t, connect.CodeAlreadyExists, connect.CodeOf(err))
	_, err = s.commands.SetWeeklyHours(t.Context(), mondayToFriday())
	require.NoError(t, err)

	assert.Equal(t, 2, before)
	assert.Equal(t, before, s.events(t))
}

func TestConcurrentChangeIsRefused(t *testing.T) {
	t.Parallel()

	s := startAt(t, "2026-11-20 09:00")
	s.openPlateau(t)
	clinics := clinic.NewRepository(s.database)

	first, err := clinics.Load(t.Context(), plateau)
	require.NoError(t, err)
	second, err := clinics.Load(t.Context(), plateau)
	require.NoError(t, err)

	first.SetWeeklyHours(clinic.WeeklyHours{From: "2027-01-01"})
	require.NoError(t, clinics.Save(t.Context(), first))
	second.SetWeeklyHours(clinic.WeeklyHours{From: "2026-11-20"})
	require.ErrorIs(t, clinics.Save(t.Context(), second), clinic.ErrConflict)

	statuses, _ := s.days(t)
	assert.Equal(t, schedulingv1.DayStatus_DAY_STATUS_OPEN, statuses["2026-11-20"], "the refused change is not applied")
	assert.Equal(t, 3, s.events(t))
}

func TestUnknownClinicIsNotFound(t *testing.T) {
	t.Parallel()

	s := startAt(t, "2026-11-20 09:00")

	_, err := s.queries.ListClinicDays(t.Context(), &schedulingv1.ListClinicDaysRequest{ClinicId: plateau})
	assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	_, err = s.commands.SetWeeklyHours(t.Context(), mondayToFriday())
	assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
}

func TestInvalidRequestsAreRefused(t *testing.T) {
	t.Parallel()

	s := startAt(t, "2026-11-20 09:00")

	_, listErr := s.queries.ListClinicDays(
		t.Context(),
		&schedulingv1.ListClinicDaysRequest{ClinicId: "Clinique Plateau"},
	)
	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(listErr))

	for name, change := range map[string]func(*schedulingv1.CreateClinicRequest){
		"reference with spaces":    func(r *schedulingv1.CreateClinicRequest) { r.ClinicId = "Clinique Plateau" },
		"reference too long":       func(r *schedulingv1.CreateClinicRequest) { r.ClinicId = strings.Repeat("a", 64) },
		"name too long":            func(r *schedulingv1.CreateClinicRequest) { r.Name = strings.Repeat("é", 101) },
		"no name":                  func(r *schedulingv1.CreateClinicRequest) { r.Name = " " },
		"unsupported jurisdiction": func(r *schedulingv1.CreateClinicRequest) { r.Jurisdiction = "CA-ON" },
		"unknown time zone":        func(r *schedulingv1.CreateClinicRequest) { r.TimeZone = "America/Plateau" },
		"no time zone":             func(r *schedulingv1.CreateClinicRequest) { r.TimeZone = "" },
	} {
		req := createPlateau()
		change(req)
		_, err := s.commands.CreateClinic(t.Context(), req)
		assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err), name)
	}

	for name, change := range map[string]func(*schedulingv1.SetWeeklyHoursRequest){
		"date in another order":  func(r *schedulingv1.SetWeeklyHoursRequest) { r.From = "01-01-2026" },
		"no weekday":             func(r *schedulingv1.SetWeeklyHoursRequest) { r.Hours[0].Weekday = 0 },
		"unknown weekday":        func(r *schedulingv1.SetWeeklyHoursRequest) { r.Hours[0].Weekday = 8 },
		"same weekday twice":     func(r *schedulingv1.SetWeeklyHoursRequest) { r.Hours[0].Weekday = r.GetHours()[1].GetWeekday() },
		"one-digit opening hour": func(r *schedulingv1.SetWeeklyHoursRequest) { r.Hours[0].Opens = "8:00" },
		"one-digit closing hour": func(r *schedulingv1.SetWeeklyHoursRequest) { r.Hours[0].Closes = "9:00" },
		"no closing time":        func(r *schedulingv1.SetWeeklyHoursRequest) { r.Hours[0].Closes = "" },
		"closes when it opens":   func(r *schedulingv1.SetWeeklyHoursRequest) { r.Hours[0].Closes = r.GetHours()[0].GetOpens() },
		"reference with capital": func(r *schedulingv1.SetWeeklyHoursRequest) { r.ClinicId = "Plateau" },
	} {
		req := mondayToFriday()
		change(req)
		_, err := s.commands.SetWeeklyHours(t.Context(), req)
		assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err), name)
	}

	assert.Zero(t, s.events(t))
}
