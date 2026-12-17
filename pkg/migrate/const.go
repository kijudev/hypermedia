package migrate

const (
	// dir is the folder inside a Module's FS that holds its migrations.
	dir = "migrations"

	// tablePrefix + module name is the module's goose version table.
	tablePrefix = "goose_"
)
