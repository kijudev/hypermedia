package ui

import (
	"github.com/a-h/templ"

	"hypermedia/pkg/web"
)

// Field is what every form control shares; embed it in the control's props.
type Field struct {
	Name     string // input name and id; dot paths ("items.0.name") are fine
	Label    string
	Hint     string // help text under the control
	Value    string // initial value, e.g. from the database
	Required bool
	Disabled bool

	// State is the posted values and messages after a failed post without
	// JS (web.Renderer.FormError); the zero value is a fresh form.
	State web.FormState
}

// Option is one choice of a Select, RadioGroup or Combobox.
type Option struct {
	Value string
	Label string
}

// value is what the control shows: the posted value after a failed post,
// the initial Value otherwise.
func (f Field) value() string {
	if f.State.Posted() {
		return f.State.Value(f.Name)
	}

	return f.Value
}

// errText is the field's message after a failed post.
func (f Field) errText() string {
	return f.State.Error(f.Name)
}

func (f Field) hintID() string {
	return f.Name + hintSuffix
}

// describedBy points the control at its hint and its error slot.
func (f Field) describedBy() string {
	if f.Hint == "" {
		return web.FieldErrorID(f.Name)
	}

	return f.hintID() + " " + web.FieldErrorID(f.Name)
}

// control is the attributes every control element shares: id and name,
// the HTML flags, its hint and error slot, and aria-invalid after a failed
// post.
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

// or is s, or fallback when s is empty.
func or(s, fallback string) string {
	if s == "" {
		return fallback
	}

	return s
}
