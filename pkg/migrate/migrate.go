// Package migrate applies each module's SQL migrations with goose.
//
// A module embeds its migrations and exports them under its own name, which
// is its version table (goose_<name>), so modules stay self-contained:
//
//	//go:embed migrations/*.sql
//	var migrations embed.FS
//
//	var Migrations = migrate.Module{Name: "auth", FS: migrations}
//
//	migrate.Up(ctx, db.Write, jobs.Migrations, auth.Migrations)
package migrate

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"time"

	"github.com/pressly/goose/v3"
)

// Module is one set of migrations. FS must hold a "migrations" directory of
// goose SQL files (00001_users.sql, ...), as embedded with
// //go:embed migrations/*.sql.
type Module struct {
	Name string
	FS   fs.FS
}

// Result is one applied migration.
type Result struct {
	Module   string
	Version  int64
	Path     string
	Duration time.Duration
}

// Up applies every pending migration, module by module in the given order.
// It stops at the first failure; a failed migration is rolled back, earlier
// ones stay applied. Run it on the writer.
func Up(ctx context.Context, db *sql.DB, modules ...Module) ([]Result, error) {
	var applied []Result

	for _, m := range modules {
		results, err := up(ctx, db, m)
		applied = append(applied, results...)

		if err != nil {
			return applied, fmt.Errorf("migrate %s: %w", m.Name, err)
		}
	}

	return applied, nil
}

func up(ctx context.Context, db *sql.DB, m Module) ([]Result, error) {
	fsys, err := fs.Sub(m.FS, dir)
	if err != nil {
		return nil, err
	}

	p, err := goose.NewProvider(goose.DialectSQLite3, db, fsys,
		goose.WithTableName(tablePrefix+m.Name),
		goose.WithDisableGlobalRegistry(true),
	)
	if err != nil {
		return nil, err
	}

	// No p.Close(): it closes db, which belongs to the caller.
	results, err := p.Up(ctx)

	applied := make([]Result, 0, len(results))
	for _, r := range results {
		if r.Error != nil {
			continue
		}

		applied = append(applied, Result{
			Module:   m.Name,
			Version:  r.Source.Version,
			Path:     r.Source.Path,
			Duration: r.Duration,
		})
	}

	return applied, err
}
