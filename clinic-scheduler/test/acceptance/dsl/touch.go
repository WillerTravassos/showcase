package dsl

import (
	"errors"
	"fmt"
)

const (
	// touchTarget is the least width and height of a control, in CSS pixels (ADR 0019).
	touchTarget = 44
	// controls matches everything on a page that a patient can press.
	controls = "a[href], button, input:not([type=hidden]), select, textarea, summary"
)

// ControlsTooSmallToPress describes each control on the page the patient is on that is
// narrower or shorter than 44px, for example "Dark (56x36px)". It fails when the page has
// no control at all.
func (p *PatientOnDevice) ControlsTooSmallToPress() ([]string, error) {
	elements, err := p.session.Elements(controls)
	if err != nil {
		return nil, fmt.Errorf("find the controls: %w", err)
	}

	spans, err := p.session.Spans(controls)
	if err != nil {
		return nil, fmt.Errorf("measure the controls: %w", err)
	}

	if len(spans) == 0 || len(spans) != len(elements) {
		return nil, errors.New("measure the controls: the page has no controls, or changed while measured")
	}

	var tooSmall []string

	for i, span := range spans {
		width, height := span.Right-span.Left, span.Bottom-span.Top
		if width < touchTarget || height < touchTarget {
			tooSmall = append(tooSmall, fmt.Sprintf("%s (%.0fx%.0fpx)", elements[i].Text, width, height))
		}
	}

	return tooSmall, nil
}
