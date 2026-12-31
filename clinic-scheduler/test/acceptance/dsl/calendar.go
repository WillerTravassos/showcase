package dsl

import (
	"fmt"
	"slices"
	"time"
)

// TodayInMontreal returns the current time in Montréal.
func TodayInMontreal() (time.Time, error) {
	montreal, err := time.LoadLocation("America/Toronto")
	if err != nil {
		return time.Time{}, fmt.Errorf("load the Montréal time zone: %w", err)
	}

	return time.Now().In(montreal), nil
}

// MondaysToFridaysExcept returns the days from first to last, both included, that are
// neither on a weekend nor a holiday, each written as "2026-12-01". holiday is the calendar
// of the clinic's jurisdiction, for example [QuebecHoliday].
func MondaysToFridaysExcept(holiday func(time.Time) bool, first, last time.Time) []string {
	return daysExcept(func(day time.Time) bool {
		return day.Weekday() == time.Saturday || day.Weekday() == time.Sunday || holiday(day)
	}, first, last)
}

// TuesdaysToSaturdaysExcept does what [MondaysToFridaysExcept] does, for a clinic closed on
// Sundays and Mondays.
func TuesdaysToSaturdaysExcept(holiday func(time.Time) bool, first, last time.Time) []string {
	return daysExcept(func(day time.Time) bool {
		return day.Weekday() == time.Sunday || day.Weekday() == time.Monday || holiday(day)
	}, first, last)
}

// daysExcept returns the days from first to last, both included, that are not closed, each
// written as "2026-12-01".
func daysExcept(closed func(time.Time) bool, first, last time.Time) []string {
	var days []string

	for day := first; !day.After(last); day = day.AddDate(0, 0, 1) {
		if !closed(day) {
			days = append(days, day.Format(time.DateOnly))
		}
	}

	return days
}

// HolidaysOnMondaysToFridays returns the holidays from first to last, both included, that
// are not on a weekend, each written as "2026-12-01".
func HolidaysOnMondaysToFridays(holiday func(time.Time) bool, first, last time.Time) []string {
	return MondaysToFridaysExcept(func(day time.Time) bool { return !holiday(day) }, first, last)
}

// QuebecHoliday reports whether day is one of the eight statutory holidays of the CNESST
// (Quebec's labour standards board). It is written from the CNESST list, without the
// calendar library the clinics use, so a mistake in one does not hide in the other.
func QuebecHoliday(day time.Time) bool {
	weekday := day.Weekday()

	switch date := day.Format("01-02"); {
	case date == "01-01", date == "12-25":
		return true
	case date == "06-24", date == "07-01":
		return weekday != time.Sunday
	case date == "06-25", date == "07-02": // The holiday moves here from a Sunday.
		return weekday == time.Monday
	case date >= "05-18" && date <= "05-24", // The Monday before May 25.
		date >= "09-01" && date <= "09-07", // Labour Day.
		date >= "10-08" && date <= "10-14": // Thanksgiving.
		return weekday == time.Monday
	default:
		return goodFriday(day)
	}
}

// goodFriday reports whether day is a Good Friday, for the years listed. In a later year it
// is always false, so a test run near that day fails instead of passing by mistake.
func goodFriday(day time.Time) bool {
	return slices.Contains([]string{
		"2027-03-26", "2028-04-14", "2029-03-30", "2030-04-19", "2031-04-11",
		"2032-03-26", "2033-04-15", "2034-04-07", "2035-03-23", "2036-04-11",
	}, day.Format(time.DateOnly))
}
