package auth

import (
	"embed"

	"hypermedia/pkg/migrate"
)

//go:embed migrations/*.sql
var migrations embed.FS

var Migrations = migrate.Module{Name: "auth", FS: migrations}
