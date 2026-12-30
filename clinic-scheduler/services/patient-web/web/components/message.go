package components

import (
	"fmt"

	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// Message returns the message id of the catalogue in l's language. A component that prints
// a message the language does not have fails to render.
func Message(l *i18n.Localizer, id string) (string, error) {
	return messageWith(l, id, nil)
}

// messageWith is [Message] for a message with placeholders, which data fills by name.
func messageWith(l *i18n.Localizer, id string, data map[string]string) (string, error) {
	text, err := l.Localize(&i18n.LocalizeConfig{MessageID: id, TemplateData: data})
	if err != nil {
		return "", fmt.Errorf("localize %s: %w", id, err)
	}

	return text, nil
}
