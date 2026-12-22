package ui

import "github.com/a-h/templ"

// Attributes that make a button open or close a Dialog, or toggle a Popover
// or Menu, with HTML's own invokers: no JS needed, focus returns to the
// button on close. Pass them as ButtonProps.Attrs.
//
//	@ui.Button(ui.ButtonProps{Attrs: ui.Opens("editUser")}) { Edit }

func Opens(id string) templ.Attributes {
	return templ.Attributes{"commandfor": id, "command": "show-modal"}
}

func Closes(id string) templ.Attributes {
	return templ.Attributes{"commandfor": id, "command": "close"}
}

func Toggles(id string) templ.Attributes {
	return templ.Attributes{"popovertarget": id, "style": anchorName(id)}
}

func anchorName(id string) string {
	return "anchor-name: --" + id
}

func positionAnchor(id string) string {
	return "position-anchor: --" + id
}
