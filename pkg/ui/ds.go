package ui

import (
	"strings"

	"hypermedia/pkg/web"
)

func PostForm(url string) string {
	return "@post(" + jsString(url) + ", {contentType: 'form'})"
}

// postFormAs is PostForm for the Form with id form: the request names it
// in web.FormHeader, so its message goes to that form's slot.
func postFormAs(url, form string) string {
	return "@post(" + jsString(url) + ", {contentType: 'form', headers: {" +
		jsString(web.FormHeader) + ": " + jsString(form) + "}})"
}

func Get(url string) string {
	return "@get(" + jsString(url) + ")"
}

// Sig is the path of a component's signal: Sig("country", "open") is
// "$country.open". id must be a valid JS identifier (camelCase, no dashes).
func Sig(id, name string) string {
	return "$" + signalPath(id, name)
}

func signalPath(id, name string) string {
	return id + "." + name
}

func jsString(s string) string {
	return "'" + jsStringEscaper.Replace(s) + "'"
}

var jsStringEscaper = strings.NewReplacer(`\`, `\\`, `'`, `\'`, "\n", `\n`, "\r", `\r`)

// ariaBool turns a boolean expression into "true"/"false" for an aria-*
// attribute: data-attr would write true as an empty attribute and drop it
// on false, neither of which ARIA understands.
func ariaBool(expr string) string {
	return "(" + expr + ") ? 'true' : 'false'"
}
