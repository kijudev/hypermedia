package ui

// StaticPrefix is where Static is mounted; Asset URLs start with it.
const StaticPrefix = "/static/ui/"

const (
	// field name + hintSuffix is the id of a field's hint: "<name>-hint".
	hintSuffix = "-hint"

	// busySignal is the form's signal for a request in flight; the leading
	// underscore keeps Datastar from sending it to the server.
	busySignal = "_busy"

	// checkboxValue is what a checked Checkbox posts, so handlers can
	// strconv.ParseBool it.
	checkboxValue = "true"

	// defaultInputType and defaultButtonType are used when props leave the
	// type empty.
	defaultInputType  = "text"
	defaultButtonType = "button"
)

// Suffixes of a component's part ids: "<id>-title", "<id>-body".
const (
	titleSuffix = "-title"
	bodySuffix  = "-body"

	// confirmFormSuffix names a Confirm's form: "<id>Form", still a JS
	// identifier for its signals.
	confirmFormSuffix = "Form"
)

// Combobox tuning and part ids.
const (
	// comboboxDebounce is how long typing pauses before the options load.
	comboboxDebounce = "200ms"

	// Combobox parts: "<id>-input", "<id>-list", "<id>-opt-<i>".
	inputSuffix  = "-input"
	listSuffix   = "-list"
	optionSuffix = "-opt-"

	// comboboxEmpty is shown when the server finds no options.
	comboboxEmpty = "No matches"
)

// toastHideAnimation is the CSS animation (css/toast.css) that hides success and
// info toasts; when it ends, the toast is removed.
const toastHideAnimation = "ui-toast-hide"
