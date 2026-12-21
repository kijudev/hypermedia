package gallery

import "time"

const (
	// demoDelay slows the demo form down so its busy state shows.
	demoDelay = 800 * time.Millisecond

	// demoMinName is the demo form's shortest name.
	demoMinName = 2

	// formID is the demo form's id and signal namespace.
	formID = "galleryDemo"

	// formPath is where the demo form posts, under Options.Prefix.
	formPath = "/form"
)
