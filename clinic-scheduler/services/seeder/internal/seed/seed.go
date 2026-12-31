// Package seed creates synthetic data through the internal APIs (ADR 0014).
package seed

import (
	"context"
	"fmt"

	"connectrpc.com/connect/v2"

	schedulingv1 "github.com/WillerTravassos/showcase/clinic-scheduler/services/scheduling/api/scheduling/v1"
	"github.com/WillerTravassos/showcase/clinic-scheduler/services/scheduling/api/scheduling/v1/schedulingv1connect"
)

// Clinics creates Clinique Plateau, open Monday to Friday, and Clinique Rosemont, open
// Tuesday to Saturday, both in Quebec and open from 08:00 to 21:00. It is idempotent (safe
// to repeat): what already exists stays as it is.
func Clinics(ctx context.Context, clinics schedulingv1connect.ClinicCommandServiceClient) error {
	for _, clinic := range []struct {
		id, name          string
		firstDay, lastDay schedulingv1.Weekday
	}{
		{
			id:       "clinique-plateau",
			name:     "Clinique Plateau",
			firstDay: schedulingv1.Weekday_WEEKDAY_MONDAY,
			lastDay:  schedulingv1.Weekday_WEEKDAY_FRIDAY,
		},
		{
			id:       "clinique-rosemont",
			name:     "Clinique Rosemont",
			firstDay: schedulingv1.Weekday_WEEKDAY_TUESDAY,
			lastDay:  schedulingv1.Weekday_WEEKDAY_SATURDAY,
		},
	} {
		_, err := clinics.CreateClinic(ctx, &schedulingv1.CreateClinicRequest{
			ClinicId:     clinic.id,
			Name:         clinic.name,
			Jurisdiction: "CA-QC",
			TimeZone:     "America/Toronto",
		})
		if err != nil && connect.CodeOf(err) != connect.CodeAlreadyExists {
			return fmt.Errorf("create %s: %w", clinic.id, err)
		}

		hours := &schedulingv1.SetWeeklyHoursRequest{ClinicId: clinic.id, From: "2026-01-01"}
		for weekday := clinic.firstDay; weekday <= clinic.lastDay; weekday++ {
			hours.Hours = append(
				hours.Hours,
				&schedulingv1.OpeningHours{Weekday: weekday, Opens: "08:00", Closes: "21:00"},
			)
		}

		if _, err = clinics.SetWeeklyHours(ctx, hours); err != nil {
			return fmt.Errorf("set the weekly hours of %s: %w", clinic.id, err)
		}
	}

	return nil
}
