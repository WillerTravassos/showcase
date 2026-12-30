// Package seed creates synthetic data through the internal APIs (ADR 0014).
package seed

import (
	"context"
	"fmt"

	"connectrpc.com/connect/v2"

	schedulingv1 "github.com/WillerTravassos/showcase/clinic-scheduler/services/scheduling/api/scheduling/v1"
	"github.com/WillerTravassos/showcase/clinic-scheduler/services/scheduling/api/scheduling/v1/schedulingv1connect"
)

// cliniquePlateau is the reference of the only clinic.
const cliniquePlateau = "clinique-plateau"

// Clinics creates Clinique Plateau, in Quebec, open Monday to Friday from 08:00 to 21:00.
// It is idempotent (safe to repeat): what already exists stays as it is.
func Clinics(ctx context.Context, clinics schedulingv1connect.ClinicCommandServiceClient) error {
	_, err := clinics.CreateClinic(ctx, &schedulingv1.CreateClinicRequest{
		ClinicId:     cliniquePlateau,
		Name:         "Clinique Plateau",
		Jurisdiction: "CA-QC",
		TimeZone:     "America/Toronto",
	})
	if err != nil && connect.CodeOf(err) != connect.CodeAlreadyExists {
		return fmt.Errorf("create %s: %w", cliniquePlateau, err)
	}

	hours := &schedulingv1.SetWeeklyHoursRequest{ClinicId: cliniquePlateau, From: "2026-01-01"}
	for weekday := schedulingv1.Weekday_WEEKDAY_MONDAY; weekday <= schedulingv1.Weekday_WEEKDAY_FRIDAY; weekday++ {
		hours.Hours = append(hours.Hours, &schedulingv1.OpeningHours{Weekday: weekday, Opens: "08:00", Closes: "21:00"})
	}

	if _, err = clinics.SetWeeklyHours(ctx, hours); err != nil {
		return fmt.Errorf("set the weekly hours of %s: %w", cliniquePlateau, err)
	}

	return nil
}
