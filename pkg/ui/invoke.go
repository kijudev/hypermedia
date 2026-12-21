package ui

import "github.com/a-h/templ"

// Attributes that make a button open or close a Dialog, or toggle a Popover
// or Menu, with HTML's own invokers: no JS needed, focus returns to the
// button on close. Pass them as ButtonProps.Attrs.
//
//	@ui.Button(ui.ButtonProps{Attrs: ui.Opens("editUser")}) { Edit }

// Opens makes a button open the Dialog with id, as a modal.
func Opens(id string) templ.Attributes {
	return templ.Attributes{"commandfor": id, "command": "show-modal"}
}

// Closes makes a button close the Dialog with id.
func Closes(id string) templ.Attributes {
	return templ.Attributes{"commandfor": id, "command": "close"}
}

// Toggles makes a button show and hide the Popover or Menu with id, which
// is placed next to the button (CSS anchor positioning).
func Toggles(id string) templ.Attributes {
	return templ.Attributes{"popovertarget": id, "style": anchorName(id)}
}

// anchorName and positionAnchor tie a popover to its button.
func anchorName(id string) string {
	return "anchor-name: --" + id
}

func positionAnchor(id string) string {
	return "position-anchor: --" + id
}
