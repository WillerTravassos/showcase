package ingress

import (
	"context"
	"errors"
	"fmt"
	"time"

	"connectrpc.com/connect/v2"

	schedulingv1 "github.com/WillerTravassos/showcase/clinic-scheduler/services/scheduling/api/scheduling/v1"
	"github.com/WillerTravassos/showcase/clinic-scheduler/services/scheduling/internal/clinic"
)

// daysInWeek is the number of days in a week.
const daysInWeek = 7

// CreateClinic adds a clinic with no opening hours.
func (h *Handler) CreateClinic(
	ctx context.Context,
	req *schedulingv1.CreateClinicRequest,
) (*schedulingv1.CreateClinicResponse, error) {
	id, err := clinic.ParseID(req.GetClinicId())
	if err != nil {
		return nil, invalid(err)
	}

	jurisdiction, err := clinic.ParseJurisdiction(req.GetJurisdiction())
	if err != nil {
		return nil, invalid(err)
	}

	created, err := clinic.New(id, req.GetName(), jurisdiction, req.GetTimeZone())
	if err != nil {
		return nil, invalid(err)
	}

	ctx = identify(ctx, id)

	err = h.clinics.Save(ctx, created)
	if errors.Is(err, clinic.ErrConflict) {
		return nil, connect.NewError(connect.CodeAlreadyExists, "clinic reference already in use")
	}

	if err != nil {
		return nil, h.failed(ctx, "create clinic", err)
	}

	h.logger.InfoContext(ctx, "clinic created")

	return &schedulingv1.CreateClinicResponse{}, nil
}

// SetWeeklyHours sets a clinic's opening hours from a day on.
func (h *Handler) SetWeeklyHours(
	ctx context.Context,
	req *schedulingv1.SetWeeklyHoursRequest,
) (*schedulingv1.SetWeeklyHoursResponse, error) {
	id, err := clinic.ParseID(req.GetClinicId())
	if err != nil {
		return nil, invalid(err)
	}

	hours, err := weeklyHours(req)
	if err != nil {
		return nil, invalid(err)
	}

	ctx = identify(ctx, id)

	changed, err := h.clinics.Load(ctx, id)
	if err != nil {
		return nil, h.failed(ctx, "set weekly hours", err)
	}

	changed.SetWeeklyHours(hours)

	err = h.clinics.Save(ctx, changed)
	if errors.Is(err, clinic.ErrConflict) {
		return nil, connect.NewError(connect.CodeAborted, clinic.ErrConflict.Error())
	}

	if err != nil {
		return nil, h.failed(ctx, "set weekly hours", err)
	}

	h.logger.InfoContext(ctx, "weekly hours set")

	return &schedulingv1.SetWeeklyHoursResponse{}, nil
}

// weeklyHours parses the opening hours of req.
func weeklyHours(req *schedulingv1.SetWeeklyHoursRequest) (clinic.WeeklyHours, error) {
	from, err := clinic.ParseDate(req.GetFrom())
	if err != nil {
		return clinic.WeeklyHours{}, fmt.Errorf("from: %w", err)
	}

	days := make(map[time.Weekday]clinic.OpeningHours, daysInWeek)

	for _, day := range req.GetHours() {
		if day.GetWeekday() < schedulingv1.Weekday_WEEKDAY_MONDAY ||
			day.GetWeekday() > schedulingv1.Weekday_WEEKDAY_SUNDAY {
			return clinic.WeeklyHours{}, errors.New("weekday must be Monday to Sunday")
		}

		// The API counts Sunday as 7, Go as 0.
		weekday := time.Weekday(day.GetWeekday() % daysInWeek)
		if _, repeated := days[weekday]; repeated {
			return clinic.WeeklyHours{}, errors.New("each weekday may appear only once")
		}

		opens, parseErr := clinic.ParseTimeOfDay(day.GetOpens())
		if parseErr != nil {
			return clinic.WeeklyHours{}, fmt.Errorf("opens: %w", parseErr)
		}

		closes, parseErr := clinic.ParseTimeOfDay(day.GetCloses())
		if parseErr != nil {
			return clinic.WeeklyHours{}, fmt.Errorf("closes: %w", parseErr)
		}

		if days[weekday], err = clinic.NewOpeningHours(opens, closes); err != nil {
			return clinic.WeeklyHours{}, fmt.Errorf("%s: %w", weekday, err)
		}
	}

	return clinic.WeeklyHours{From: from, Days: days}, nil
}
