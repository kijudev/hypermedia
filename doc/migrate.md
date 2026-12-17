# migrate

`pkg/migrate` applies SQL migrations with [goose](https://github.com/pressly/goose). Each module ships its own migrations and has its own version table (`goose_<name>`), so modules stay self-contained.

## In a module

```
pkg/auth/
  migrations/
    00001_users.sql
    00002_sessions.sql
  auth.go
```

```go
//go:embed migrations/*.sql
var Migrations embed.FS
```

A migration file:

```sql
-- +goose Up
CREATE TABLE users (
    id    TEXT PRIMARY KEY,
    email TEXT NOT NULL UNIQUE
);
```

- Name files `NNNNN_description.sql`; numbers only grow, never reuse or edit an applied one.
- Forward-only: write an `Up` section; we don't run `Down`.
- Each file runs in a transaction; a failing one is rolled back.

## In the app

`cmd/web/app.go` applies every module at startup, on the writer, in dependency order. The list is at the bottom of `cmd/web/app.go`:

```go
func (a *App) migrations() []migrate.Module {
	return []migrate.Module{
		{Name: "jobs", FS: jobs.Migrations},
		{Name: "auth", FS: auth.Migrations},
	}
}
```

`Up` returns what it applied (`Module`, `Version`, `Path`, `Duration`) and stops at the first failure; earlier migrations stay applied.

Don't call goose's `Provider.Close` on a shared pool: it closes the `*sql.DB`. `migrate` doesn't.
