package clinic

import (
	"fmt"
	"time"
)

// bookingWindow is how many days ahead of today a clinic can be booked.
const bookingWindow = 45

// DayStatus says whether a day can be booked, or why not.
type DayStatus string

const (
	// Closed is a day the clinic schedule does not open.
	Closed DayStatus = "closed"
	// Open is a day that can be booked.
	Open DayStatus = "open"
	// Holiday is a holiday of the clinic's jurisdiction.
	Holiday DayStatus = "holiday"
)

// Day is one day of a clinic.
type Day struct {
	Date   Date
	Status DayStatus
}

// Days returns every day from the day it is at the clinic at now to 45 days ahead, in
// order.
func (c *Clinic) Days(now time.Time) ([]Day, error) {
	zone, err := time.LoadLocation(c.state.TimeZone)
	if err != nil {
		return nil, fmt.Errorf("load the time zone of clinic %s: %w", c.id, err)
	}

	year, month, today := now.In(zone).Date()
	days := make([]Day, 0, bookingWindow+1)

	for ahead := range bookingWindow + 1 {
		// Calendar arithmetic in UTC, which has no daylight saving changes.
		date := time.Date(year, month, today+ahead, 0, 0, 0, 0, time.UTC)
		days = append(days, Day{Date: dateOf(date), Status: c.statusOn(date)})
	}

	return days, nil
}

func (c *Clinic) statusOn(date time.Time) DayStatus {
	if c.state.Jurisdiction.isHoliday(date) {
		return Holiday
	}

	if _, open := c.state.hoursOn(date); open {
		return Open
	}

	return Closed
}
