// Package clinic manages clinics and their schedules. A clinic is event-sourced (ADR
// 0005): its events are the source of truth, and its current state is their fold (replay
// in order).
package clinic

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// maxIDLength is the most characters a clinic reference has.
	maxIDLength = 63
	// maxNameLength is the most characters a clinic name has.
	maxNameLength = 100
)

// ErrNotFound means no clinic has the given reference.
var ErrNotFound = errors.New("clinic not found")

// ErrConflict means another change to the clinic was saved first.
var ErrConflict = errors.New("clinic changed by someone else")

var idPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// ID is a clinic's public reference, for example "clinique-plateau". It never changes.
type ID string

// ParseID returns s as an [ID]: lowercase letters, digits, and single hyphens.
func ParseID(s string) (ID, error) {
	if len(s) > maxIDLength || !idPattern.MatchString(s) {
		return "", fmt.Errorf(
			"clinic reference must be at most %d lowercase letters, digits, and single hyphens",
			maxIDLength,
		)
	}

	return ID(s), nil
}

// String returns the reference as text.
func (id ID) String() string {
	return string(id)
}

// Clinic is the aggregate root: one clinic and its schedule. [New] creates one and
// [Repository] loads and saves it. It is not safe for concurrent use.
type Clinic struct {
	id    ID
	state state
	// version is the number of events applied to state.
	version int
	// changes are the events not saved yet.
	changes []event
}

// state is what a clinic's events add up to. It is stored as JSON in the clinic projection.
type state struct {
	Name         string       `json:"name"`
	Jurisdiction Jurisdiction `json:"jurisdiction"`
	TimeZone     string       `json:"time_zone"`
	// WeeklyHours are in the order they were set.
	WeeklyHours []WeeklyHours `json:"weekly_hours"`
}

// New returns a clinic with no opening hours. timeZone is an IANA name, for example
// "America/Toronto".
func New(id ID, name string, jurisdiction Jurisdiction, timeZone string) (*Clinic, error) {
	if strings.TrimSpace(name) == "" || utf8.RuneCountInString(name) > maxNameLength {
		return nil, fmt.Errorf("clinic name must have 1 to %d characters", maxNameLength)
	}

	// LoadLocation also accepts "" (UTC) and "Local" (the server's zone).
	if _, err := time.LoadLocation(timeZone); err != nil || timeZone == "" || timeZone == "Local" {
		return nil, errors.New("clinic time zone must be an IANA time zone name")
	}

	c := &Clinic{id: id}
	c.record(created{Name: name, Jurisdiction: jurisdiction, TimeZone: timeZone})

	return c, nil
}

// Name returns the clinic's name.
func (c *Clinic) Name() string {
	return c.state.Name
}

// SetWeeklyHours sets the clinic's opening hours from hours.From on. Setting the hours set
// last again changes nothing.
func (c *Clinic) SetWeeklyHours(hours WeeklyHours) {
	if last := len(c.state.WeeklyHours) - 1; last >= 0 && c.state.WeeklyHours[last].equal(hours) {
		return
	}

	c.record(weeklyHoursSet(hours))
}

// record applies a new event and keeps it to be saved.
func (c *Clinic) record(e event) {
	c.apply(e)
	c.changes = append(c.changes, e)
}

func (c *Clinic) apply(e event) {
	e.applyTo(&c.state)
	c.version++
}

// WeeklyHours are a clinic's opening hours, repeated every week from a day on until other
// hours replace them.
type WeeklyHours struct {
	// From is the first day the hours apply to.
	From Date `json:"from"`
	// Days holds the weekdays the clinic opens, keyed by number (0 is Sunday).
	Days map[time.Weekday]OpeningHours `json:"days"`
}

func (h WeeklyHours) equal(other WeeklyHours) bool {
	return h.From == other.From && maps.Equal(h.Days, other.Days)
}

// OpeningHours are the hours a clinic is open on one day, in clinic local time.
type OpeningHours struct {
	Opens  TimeOfDay `json:"opens"`
	Closes TimeOfDay `json:"closes"`
}

// NewOpeningHours returns the hours from opens to closes, which must be later.
func NewOpeningHours(opens, closes TimeOfDay) (OpeningHours, error) {
	if opens >= closes {
		return OpeningHours{}, fmt.Errorf("closing time %s must be after opening time %s", closes, opens)
	}

	return OpeningHours{Opens: opens, Closes: closes}, nil
}

// hoursOn returns the opening hours of date, and false when the clinic is closed. The hours
// set last win over earlier ones that also apply.
func (s *state) hoursOn(date time.Time) (OpeningHours, bool) {
	for _, weekly := range slices.Backward(s.WeeklyHours) {
		if weekly.From <= dateOf(date) {
			hours, open := weekly.Days[date.Weekday()]

			return hours, open
		}
	}

	return OpeningHours{}, false
}
