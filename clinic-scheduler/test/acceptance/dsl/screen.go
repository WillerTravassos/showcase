package dsl

import "fmt"

// Screen is the width of a patient's screen in CSS pixels.
type Screen int64

// The screens every page is checked on (ADR 0019).
const (
	SmallPhone Screen = 320
	LargePhone Screen = 440
	Tablet     Screen = 768
	Desktop    Screen = 1280
)

// Fit is how the page a patient is on fits their screen.
type Fit struct {
	// ScrollsSideways is true when the page is wider than the screen.
	ScrollsSideways bool
	// PageWidth is the width of the page in CSS pixels.
	PageWidth float64
	// CutOff names the parts that are missing, or that the patient does not see in full
	// without scrolling sideways: "portal name", "language switch", "theme switch", or
	// "version".
	CutOff []string
}

// UseScreen puts the patient on a screen of that width.
func (p *PatientOnDevice) UseScreen(screen Screen) error {
	if err := p.session.Resize(int64(screen)); err != nil {
		return fmt.Errorf("use a %dpx screen: %w", screen, err)
	}

	return nil
}

// Fit returns how the page the patient is on fits the screen.
func (p *PatientOnDevice) Fit(screen Screen) (*Fit, error) {
	width, err := p.session.ContentWidth()
	if err != nil {
		return nil, fmt.Errorf("fit the page on a %dpx screen: %w", screen, err)
	}

	fit := &Fit{ScrollsSideways: width > float64(screen), PageWidth: width}

	for _, part := range []struct{ name, selector string }{
		{name: "portal name", selector: "header a"},
		{name: "language switch", selector: "button[name=lang]"},
		{name: "theme switch", selector: "button[name=theme]"},
		{name: "version", selector: "footer p"},
	} {
		spans, spansErr := p.session.Spans(part.selector)
		if spansErr != nil {
			return nil, fmt.Errorf("fit the %s on a %dpx screen: %w", part.name, screen, spansErr)
		}

		cutOff := len(spans) == 0
		for _, span := range spans {
			cutOff = cutOff || span.Left < 0 || span.Right > float64(screen) || span.Right <= span.Left
		}

		if cutOff {
			fit.CutOff = append(fit.CutOff, part.name)
		}
	}

	return fit, nil
}
