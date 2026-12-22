package ui

const StaticPrefix = "/static/ui/"

const (
	hintSuffix = "-hint"

	// busySignal is the form's signal for a request in flight; the leading
	// underscore keeps Datastar from sending it to the server.
	busySignal = "_busy"

	// checkboxValue is what a checked Checkbox posts, so handlers can
	// strconv.ParseBool it.
	checkboxValue     = "true"
	defaultInputType  = "text"
	defaultButtonType = "button"
)

const (
	titleSuffix = "-title"
	bodySuffix  = "-body"

	// confirmFormSuffix names a Confirm's form: "<id>Form", still a JS
	// identifier for its signals.
	confirmFormSuffix = "Form"
)

const (
	comboboxDebounce = "200ms"
	inputSuffix      = "-input"
	listSuffix       = "-list"
	optionSuffix     = "-opt-"
	comboboxEmpty    = "No matches"
)

// toastHideAnimation is the CSS animation (css/toast.css) that hides success and
// info toasts; when it ends, the toast is removed.
const toastHideAnimation = "ui-toast-hide"
