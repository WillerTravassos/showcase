package clinic

import (
	"encoding/json"
	"fmt"
)

// Event types, as stored. A breaking change to a payload adds a new version (ADR 0005).
const (
	createdV1        = "clinic.created.v1"
	weeklyHoursSetV1 = "clinic.weekly_hours_set.v1"
)

// event is one fact about a clinic, stored as JSON under its type.
type event interface {
	eventType() string
	applyTo(s *state)
}

// created is the first event of every clinic.
type created struct {
	Name         string       `json:"name"`
	Jurisdiction Jurisdiction `json:"jurisdiction"`
	TimeZone     string       `json:"time_zone"`
}

func (created) eventType() string { return createdV1 }

func (e created) applyTo(s *state) {
	s.Name = e.Name
	s.Jurisdiction = e.Jurisdiction
	s.TimeZone = e.TimeZone
}

// weeklyHoursSet replaces the opening hours from a day on.
type weeklyHoursSet WeeklyHours

func (weeklyHoursSet) eventType() string { return weeklyHoursSetV1 }

func (e weeklyHoursSet) applyTo(s *state) {
	s.WeeklyHours = append(s.WeeklyHours, WeeklyHours(e))
}

// replay applies a stored event.
func (c *Clinic) replay(eventType string, payload []byte) error {
	switch eventType {
	case createdV1:
		return replayAs[created](c, payload)
	case weeklyHoursSetV1:
		return replayAs[weeklyHoursSet](c, payload)
	default:
		return fmt.Errorf("unknown event type %q", eventType)
	}
}

func replayAs[E event](c *Clinic, payload []byte) error {
	var e E
	if err := json.Unmarshal(payload, &e); err != nil {
		return fmt.Errorf("decode %s: %w", e.eventType(), err)
	}

	c.apply(e)

	return nil
}
