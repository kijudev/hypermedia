package ui

import (
	"github.com/a-h/templ"

	"hypermedia/pkg/web"
)

type Field struct {
	Name     string // input name and id; dot paths ("items.0.name") are fine
	Label    string
	Hint     string
	Value    string
	Required bool
	Disabled bool

	// State is the posted values and messages after a failed post without
	// JS (web.Renderer.FormError); the zero value is a fresh form.
	State web.FormState
}

type Option struct {
	Value string
	Label string
}

func (f Field) value() string {
	if f.State.Posted() {
		return f.State.Value(f.Name)
	}

	return f.Value
}

func (f Field) errText() string {
	return f.State.Error(f.Name)
}

func (f Field) hintID() string {
	return f.Name + hintSuffix
}

func (f Field) describedBy() string {
	if f.Hint == "" {
		return web.FieldErrorID(f.Name)
	}

	return f.hintID() + " " + web.FieldErrorID(f.Name)
}

func (f Field) control() templ.Attributes {
	a := templ.Attributes{
		"id":               f.Name,
		"name":             f.Name,
		"required":         f.Required,
		"disabled":         f.Disabled,
		"aria-describedby": f.describedBy(),
	}
	if f.errText() != "" {
		a["aria-invalid"] = "true"
	}

	return a
}

// checked is whether a Checkbox is ticked: what was posted after a failed
// post, the initial Checked otherwise.
func (p CheckboxProps) checked() bool {
	if p.State.Posted() {
		return p.State.Value(p.Name) == checkboxValue
	}

	return p.Checked
}

func or(s, fallback string) string {
	if s == "" {
		return fallback
	}

	return s
}
