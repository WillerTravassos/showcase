package dsl

import (
	"fmt"
	"strings"

	"github.com/WillerTravassos/showcase/clinic-scheduler/test/acceptance/driver/browser"
)

// noBackground is the computed background of an element that shows what is behind it.
const noBackground = "rgba(0, 0, 0, 0)"

// Look is how the page a patient is on looks to them.
type Look struct {
	// Page is the theme whose background and text colours the page shows, or "" when they
	// match none.
	Page Theme
	// MainColumn is the theme whose background and text colours the main column shows, or
	// "" when they match none.
	MainColumn Theme
	// PickedThemes are the options the theme switch shows as picked, named by their English
	// label in lower case: "light", "dark", or "match device".
	PickedThemes []Theme
}

// Look returns how the page the patient is on looks.
func (p *PatientOnDevice) Look() (*Look, error) {
	page, err := p.only("body")
	if err != nil {
		return nil, err
	}

	mainColumn, err := p.only("main")
	if err != nil {
		return nil, err
	}

	if mainColumn.Background == noBackground {
		mainColumn.Background = page.Background
	}

	options, err := p.session.Elements("button[name=theme]")
	if err != nil {
		return nil, fmt.Errorf("look at the theme switch: %w", err)
	}

	look := &Look{Page: themeColoursOf(page), MainColumn: themeColoursOf(mainColumn)}

	for _, option := range options {
		if shownAsPicked(option) {
			look.PickedThemes = append(look.PickedThemes, Theme(strings.ToLower(option.Text)))
		}
	}

	return look, nil
}

// only returns the page's single element that matches the CSS selector.
func (p *PatientOnDevice) only(selector string) (browser.Element, error) {
	elements, err := p.session.Elements(selector)
	if err != nil {
		return browser.Element{}, fmt.Errorf("look at the page: %w", err)
	}

	if len(elements) != 1 {
		return browser.Element{}, fmt.Errorf("look at the page: it has %d %s elements, want 1", len(elements), selector)
	}

	return elements[0], nil
}

// themeColoursOf names the theme whose text and bg tokens (ADR 0013) the element shows.
func themeColoursOf(element browser.Element) Theme {
	theme := themeOf(element.Background)
	if (theme == LightTheme && element.Color == "rgb(15, 23, 42)") ||
		(theme == DarkTheme && element.Color == "rgb(241, 245, 249)") {
		return theme
	}

	return ""
}

// shownAsPicked reports whether the option is filled like a picked choice (ADR 0019): the
// on-primary token on the primary token, in either theme.
func shownAsPicked(option browser.Element) bool {
	return (option.Color == "rgb(255, 255, 255)" && option.Background == "rgb(79, 70, 229)") ||
		(option.Color == "rgb(30, 27, 75)" && option.Background == "rgb(165, 180, 252)")
}
