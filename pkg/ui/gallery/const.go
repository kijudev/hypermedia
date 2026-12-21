package gallery

import "time"

const (
	// demoDelay slows the demo form down so its busy state shows.
	demoDelay = 800 * time.Millisecond

	// demoMinName is the demo form's shortest name.
	demoMinName = 2

	// formID is the demo form's id and signal namespace.
	formID = "galleryDemo"

	// Demo routes, under Options.Prefix.
	formPath       = "/form"
	dialogPath     = "/dialog"
	dialogBodyPath = "/dialog-body"
	confirmOKPath  = "/confirm/ok"
	confirmBadPath = "/confirm/fail"
	countriesPath  = "/countries"
	toastPath      = "/toast"
	flashPath      = "/flash"
	failPath       = "/fail"

	// Ids of the demo dialogs.
	dialogID     = "galleryDialog"
	lazyID       = "galleryLazy"
	confirmOKID  = "galleryConfirmOk"
	confirmBadID = "galleryConfirmFail"
	countryID    = "galleryCountry"

	// maxCountries caps the combobox's options per search.
	maxCountries = 8
)
