package ingress

import (
	"net/http"

	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// languageCookie holds the language the patient picked.
const languageCookie = "lang"

// validLanguage reports whether lang is a language cookie value the portal accepts.
func validLanguage(lang string) bool {
	return lang == "en" || lang == "fr"
}

// localizer picks the page language: the patient's language cookie, then the browser's
// Accept-Language, then the catalogue's default, English. A cookie outside the allowlist
// is ignored.
func (h *Handler) localizer(r *http.Request) *i18n.Localizer {
	var picked string
	if c, err := r.Cookie(languageCookie); err == nil && validLanguage(c.Value) {
		picked = c.Value
	}

	return i18n.NewLocalizer(h.catalogue, picked, r.Header.Get("Accept-Language"))
}
