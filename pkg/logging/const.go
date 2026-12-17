package logging

// ModuleKey is the attribute that names a logger's module, for per-module
// levels and the module column in pretty output.
const ModuleKey = "module"

const (
	// callerSkip skips runtime.Callers and Trace itself, so a TRACE record's
	// source is the line that called Trace.
	callerSkip = 2

	// prettyTimeFormat is the time column of pretty output.
	prettyTimeFormat = "15:04:05.000"

	// levelWidth pads the level column to the longest name ("TRACE",
	// "ERROR").
	levelWidth = 5

	// lineBufSize is the starting capacity of a pretty output line.
	lineBufSize = 256
)

// ANSI colours for pretty output.
const (
	reset  = "\x1b[0m"
	dim    = "\x1b[2m"
	red    = "\x1b[31m"
	green  = "\x1b[32m"
	yellow = "\x1b[33m"
	blue   = "\x1b[34m"
	cyan   = "\x1b[36m"
)
