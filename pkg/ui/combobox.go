package ui

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/starfederation/datastar-go/datastar"
)

// The combobox's signals, under its ID: q is the typed text (the only one
// sent to the server), the rest stay in the browser.
const (
	cbQuery  = "q"
	cbValue  = "_value"  // the picked option's value, bound to the hidden input
	cbOpen   = "_open"   // the listbox shows
	cbActive = "_active" // index of the highlighted option, -1 for none
)

// ComboboxQuery is what the user typed into the combobox with id, read from
// the signals of its options request.
func ComboboxQuery(r *http.Request, id string) string {
	var signals map[string]any
	if err := datastar.ReadSignals(r, &signals); err != nil {
		return ""
	}

	s, _ := signals[id].(map[string]any)
	q, _ := s[cbQuery].(string)

	return q
}

// combobox builds the Datastar expressions of the combobox with id. They
// are long, so each is assembled here from named parts.
type combobox struct {
	id                     string
	q, value, open, active string // the signals' $paths
	activeID               string // JS expression: the highlighted option's id
}

func newCombobox(id string) combobox {
	c := combobox{
		id:     id,
		q:      Sig(id, cbQuery),
		value:  Sig(id, cbValue),
		open:   Sig(id, cbOpen),
		active: Sig(id, cbActive),
	}
	c.activeID = jsString(id+optionSuffix) + " + " + c.active

	return c
}

// signals is the initial signal object: the picked option's text and value.
func (c combobox) signals(text, value string) string {
	b, _ := json.Marshal(map[string]map[string]any{c.id: {
		cbQuery: text, cbValue: value, cbOpen: false, cbActive: -1,
	}})

	return string(b)
}

// fetch opens the list and loads the options for the typed text, sending
// only that signal.
func (c combobox) fetch(url string) string {
	return c.open + " = true; @get(" + jsString(url) + ", {filterSignals: {include: /^" + c.id + `\.` + cbQuery + "$/}})"
}

// onInput: typing drops the picked value (must pick again) and loads
// matching options.
func (c combobox) onInput(url string) string {
	return c.value + " = ''; " + c.active + " = -1; " + c.fetch(url)
}

// onBlur closes the list; text that wasn't picked is cleared, so what the
// field shows always matches what it posts.
func (c combobox) onBlur() string {
	return c.open + " = false; " + c.value + " || (" + c.q + " = '')"
}

// onKeydown: arrows move the highlight (and open the list), Enter picks the
// highlighted option, Escape closes the list.
func (c combobox) onKeydown() string {
	count := "document.querySelectorAll(" + jsString("#"+c.id+listSuffix+" [role=option]") + ").length"
	option := "document.getElementById(" + c.activeID + ")"
	scroll := option + "?.scrollIntoView({block: 'nearest'})"

	return "evt.key === 'ArrowDown' ? (evt.preventDefault(), " + c.open + " = true, " +
		c.active + " = Math.min(" + c.active + " + 1, " + count + " - 1), " + scroll + ")" +
		" : evt.key === 'ArrowUp' ? (evt.preventDefault(), " + c.active + " = Math.max(" + c.active + " - 1, 0), " + scroll + ")" +
		" : evt.key === 'Enter' && " + c.open + " && " + c.active + " >= 0 ? (evt.preventDefault(), " + option + "?.click())" +
		" : evt.key === 'Escape' && " + c.open + " ? (evt.preventDefault(), " + c.open + " = false)" +
		" : null"
}

// activeDescendant points the input at the highlighted option for screen
// readers.
func (c combobox) activeDescendant() string {
	return c.active + " >= 0 ? " + c.activeID + " : ''"
}

func (c combobox) optionID(i int) string {
	return c.id + optionSuffix + strconv.Itoa(i)
}

// pick chooses an option: its value goes to the hidden input, its label
// into the text field.
func (c combobox) pick(o Option) string {
	return c.value + " = " + jsString(o.Value) + "; " + c.q + " = " + jsString(o.Label) + "; " +
		c.open + " = false; " + c.active + " = -1"
}

func (c combobox) isActive(i int) string {
	return c.active + " === " + strconv.Itoa(i)
}
