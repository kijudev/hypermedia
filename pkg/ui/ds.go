package ui

import "strings"

// Helpers for the Datastar expressions every component repeats. One-off
// expressions can stay raw strings.

// PostForm posts the form the element is in, form-encoded, so the handler
// reads r.FormValue: @post('/login', {contentType: 'form'}).
func PostForm(url string) string {
	return "@post(" + jsString(url) + ", {contentType: 'form'})"
}

// Get sends a GET with the page's signals: @get('/hello').
func Get(url string) string {
	return "@get(" + jsString(url) + ")"
}

// Sig is the path of a component's signal: Sig("country", "open") is
// "$country.open". id must be a valid JS identifier (camelCase, no dashes).
func Sig(id, name string) string {
	return "$" + signalPath(id, name)
}

// signalPath is a signal's path without the $, as data-indicator and
// data-bind take it: "country.open".
func signalPath(id, name string) string {
	return id + "." + name
}

// jsString quotes s as a single-quoted JS string literal.
func jsString(s string) string {
	return "'" + jsStringEscaper.Replace(s) + "'"
}

var jsStringEscaper = strings.NewReplacer(`\`, `\\`, `'`, `\'`, "\n", `\n`, "\r", `\r`)
