# sqlite

`pkg/sqlite` opens one SQLite file as two connection pools, using the pure-Go `modernc.org/sqlite` driver (no cgo), and runs transactions across repositories.

```go
db, err := sqlite.Open(ctx, cfg.DB.Path)
defer db.Close()

db.Write  // *sql.DB, one connection
db.Read   // *sql.DB, max(4, NumCPU) connections, read-only
db.Conn() // sqlite.Conn{Read, Write} for repositories
db.Tx(ctx, fn) // transaction on the writer
```

## Why two pools

SQLite allows one writer at a time.

- **Writer: one connection.** Writes queue in Go instead of failing with "database is locked".
- **`BEGIN IMMEDIATE`** for every transaction, so a transaction that reads then writes can't fail halfway when it upgrades its lock.
- **Readers: a pool with `query_only`.** WAL mode lets them run while a write is in progress; an accidental write through `Read` fails.

## Settings

| Pragma               | Why                                                   |
| -------------------- | ----------------------------------------------------- |
| `journal_mode=WAL`   | readers don't block the writer and vice versa         |
| `busy_timeout=5000`  | wait up to 5s for a lock instead of failing at once   |
| `foreign_keys=ON`    | SQLite leaves them off by default                     |
| `synchronous=NORMAL` | safe with WAL, much faster than `FULL`                |

`Open` pings both pools, so a bad path fails at startup. The path must be a file: `:memory:` would give each pool its own database (tests use a file in a temp dir).

Next to `app.db`, WAL mode keeps `app.db-wal` and `app.db-shm`; they are part of the database.

## Transactions

| Name                | What it is                                                                       |
| ------------------- | -------------------------------------------------------------------------------- |
| `DBTX`              | `ExecContext`, `QueryContext`, `QueryRowContext`: met by `*sql.DB` and `*sql.Tx` |
| `Conn{Read, Write}` | what a repository holds; `WithTx(tx)` points both at the transaction             |
| `db.Tx(ctx, fn)`    | runs `fn(tx DBTX)` on the writer: rollback on error or panic, else commit        |

Modules take the `*sqlite.DB` itself (`auth.Options.DB`, `jobs.Options.DB`): there is one database, so no interface in between.

### Repository

Hold a `sqlite.Conn`; send reads to `Read` and writes to `Write`; add a one-line `WithTx`. Keep it unexported: the service is the module's API.

```go
type repository struct{ conn sqlite.Conn }

func (r *repository) WithTx(tx sqlite.DBTX) *repository {
	return &repository{conn: r.conn.WithTx(tx)}
}

func (r *repository) UserByEmail(ctx context.Context, email string) (User, error) {
	row := r.conn.Read.QueryRowContext(ctx, `SELECT ... WHERE email = ?`, email)
	...
}
```

### Service

```go
err := s.db.Tx(ctx, func(tx sqlite.DBTX) error {
	repo := s.repo.WithTx(tx)

	if err := repo.UpdatePassword(ctx, id, hash); err != nil {
		return err
	}

	return repo.DeleteUserSessions(ctx, id, current)
})
```

Outside a transaction, call the repository directly; it picks the reader or writer itself.

### Rules

- Inside `Tx`, use only the bound repository (`repo`), not `s.repo`: the unbound one would use a different connection and, with SQLite's single writer, wait forever for this transaction.
- No nesting: a service method that opens `Tx` must not call another that opens one. Share repository methods instead.
- Keep transactions short: SQLite has one writer, so a long transaction blocks every other write.
