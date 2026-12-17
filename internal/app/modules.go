package app

import (
	"hypermedia/pkg/jobs"
	"hypermedia/pkg/migrate"
)

// Adding a module means: its migrations here, in dependency order, and its
// event and job handlers in register.

func (a *App) migrations() []migrate.Module {
	return []migrate.Module{
		{Name: "jobs", FS: jobs.Migrations},
	}
}

// registerEventHandlers subscribes event handlers before Run starts the bus and the queue.
func (a *App) registerEventHandlers() {}

// registerJobHandlers registers job handlers and recurring jobs, before Run starts the queue.
func (a *App) registerJobHandlers() {}
