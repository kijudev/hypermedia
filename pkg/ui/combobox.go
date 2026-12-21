package ui

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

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
	var signals map[string]json.RawMessage
	if err := datastar.ReadSignals(r, &signals); err != nil {
		return ""
	}

	var s struct {
		Q string `json:"q"`
	}

	_ = json.Unmarshal(signals[id], &s)

	return s.Q
}

// combobox builds the Datastar expressions of the combobox with id. They
// are long, so each is assembled here from named parts.
type combobox struct {
	id string
}

func (c combobox) sig(name string) string {
	return Sig(c.id, name)
}

// signals is the initial signal object: the picked option's text and value.
func (c combobox) signals(text, value string) string {
	b, _ := json.Marshal(map[string]map[string]any{c.id: {
		cbQuery: text, cbValue: value, cbOpen: false, cbActive: -1,
	}})

	return string(b)
}

// fetch loads the options for the typed text, sending only that signal.
func (c combobox) fetch(url string) string {
	return "@get(" + jsString(url) + ", {filterSignals: {include: /^" + c.id + `\.` + cbQuery + "$/}})"
}

// onInput: typing drops the picked value (must pick again), opens the list
// and loads matching options.
func (c combobox) onInput(url string) string {
	return c.sig(cbValue) + " = ''; " + c.sig(cbOpen) + " = true; " + c.sig(cbActive) + " = -1; " + c.fetch(url)
}

func (c combobox) onFocus(url string) string {
	return c.sig(cbOpen) + " = true; " + c.fetch(url)
}

// onBlur closes the list; text that wasn't picked is cleared, so what the
// field shows always matches what it posts.
func (c combobox) onBlur() string {
	return c.sig(cbOpen) + " = false; " + c.sig(cbValue) + " || (" + c.sig(cbQuery) + " = '')"
}

// onKeydown: arrows move the highlight (and open the list), Enter picks the
// highlighted option, Escape closes the list.
func (c combobox) onKeydown() string {
	active := c.sig(cbActive)
	count := "document.querySelectorAll(" + jsString("#"+c.id+listSuffix+" [role=option]") + ").length"
	scroll := "document.getElementById(" + c.optionIDExpr() + ")?.scrollIntoView({block: 'nearest'})"

	return strings.Join([]string{
		"evt.key === 'ArrowDown' ? (evt.preventDefault(), " + c.sig(cbOpen) + " = true, " +
			active + " = Math.min(" + active + " + 1, " + count + " - 1), " + scroll + ")",
		"evt.key === 'ArrowUp' ? (evt.preventDefault(), " + active + " = Math.max(" + active + " - 1, 0), " + scroll + ")",
		"evt.key === 'Enter' && " + c.sig(cbOpen) + " && " + active + " >= 0 ? " +
			"(evt.preventDefault(), document.getElementById(" + c.optionIDExpr() + ")?.click())",
		"evt.key === 'Escape' && " + c.sig(cbOpen) + " ? (evt.preventDefault(), " + c.sig(cbOpen) + " = false)",
		"null",
	}, " : ")
}

// activeDescendant points the input at the highlighted option for screen
// readers.
func (c combobox) activeDescendant() string {
	return c.sig(cbActive) + " >= 0 ? " + c.optionIDExpr() + " : ''"
}

// optionIDExpr is the id of the highlighted option, as a JS expression.
func (c combobox) optionIDExpr() string {
	return jsString(c.id+optionSuffix) + " + " + c.sig(cbActive)
}

func (c combobox) optionID(i int) string {
	return c.id + optionSuffix + strconv.Itoa(i)
}

// pick chooses an option: its value goes to the hidden input, its label
// into the text field.
func (c combobox) pick(o Option) string {
	return c.sig(cbValue) + " = " + jsString(o.Value) + "; " + c.sig(cbQuery) + " = " + jsString(o.Label) + "; " +
		c.sig(cbOpen) + " = false; " + c.sig(cbActive) + " = -1"
}

func (c combobox) isActive(i int) string {
	return c.sig(cbActive) + " === " + strconv.Itoa(i)
}
