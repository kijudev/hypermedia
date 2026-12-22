package logging

const ModuleKey = "module"

const (
	// callerSkip skips runtime.Callers and Trace itself, so a TRACE record's
	// source is the line that called Trace.
	callerSkip       = 2
	prettyTimeFormat = "15:04:05.000"
	levelWidth       = 5
	lineBufSize      = 256
)

const (
	reset  = "\x1b[0m"
	dim    = "\x1b[2m"
	red    = "\x1b[31m"
	green  = "\x1b[32m"
	yellow = "\x1b[33m"
	blue   = "\x1b[34m"
	cyan   = "\x1b[36m"
)
