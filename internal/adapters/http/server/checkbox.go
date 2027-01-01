package server

import (
	"net/url"
	"strings"
)

// checkboxOf reads a checkbox of a form, and gives nil when the form does not post it. A browser
// posts the hidden "false" of a box and then, for a ticked one, the box, so the last value counts.
func checkboxOf(form url.Values, name string) *bool {
	values := form[name]
	if len(values) == 0 {
		return nil
	}
	v := strings.TrimSpace(strings.ToLower(values[len(values)-1]))
	return new(v == "true" || v == "on" || v == "1")
}

// ticked reads a checkbox where a form without it means an unticked one.
func ticked(form url.Values, name string) bool {
	box := checkboxOf(form, name)
	return box != nil && *box
}
