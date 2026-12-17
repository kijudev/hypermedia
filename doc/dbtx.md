# dbtx

`pkg/dbtx` lets a service run several repositories in one transaction while each repository stays unaware of transactions.

| Name                | What it is                                                                       |
| ------------------- | -------------------------------------------------------------------------------- |
| `DBTX`              | `ExecContext`, `QueryContext`, `QueryRowContext`: met by `*sql.DB` and `*sql.Tx` |
| `Transactor`        | `Tx(ctx, func(tx DBTX) error) error`: rollback on error or panic, else commit    |
| `Conn{Read, Write}` | what a repository holds; `WithTx(tx)` points both at the transaction             |
| `Run(ctx, db, fn)`  | `Transactor.Tx` for any `*sql.DB`                                                |

`sqlite.DB` implements `Transactor` and hands out a `Conn` (see [sqlite.md](sqlite.md)).

## Repository

Hold a `dbtx.Conn`; send reads to `Read` and writes to `Write`; add a one-line `WithTx`.

```go
type SQLiteRepo struct{ conn dbtx.Conn }

func NewSQLiteRepo(conn dbtx.Conn) *SQLiteRepo { return &SQLiteRepo{conn: conn} }

func (r *SQLiteRepo) WithTx(tx dbtx.DBTX) Repository {
	return &SQLiteRepo{conn: r.conn.WithTx(tx)}
}

func (r *SQLiteRepo) UserByEmail(ctx context.Context, email string) (User, error) {
	row := r.conn.Read.QueryRowContext(ctx, `SELECT ... WHERE email = ?`, email)
	...
}
```

The repository interface includes `WithTx(tx dbtx.DBTX) Repository`, so services (and fakes in tests) can bind it.

## Service

```go
err := s.db.Tx(ctx, func(tx dbtx.DBTX) error {
	users := s.users.WithTx(tx)

	if err := users.UpdatePassword(ctx, id, hash); err != nil {
		return err
	}

	return users.DeleteSessionsExcept(ctx, id, current)
})
```

Outside a transaction, call repositories directly; they pick the reader or writer themselves.

## Rules

- Inside `Tx`, use only the bound repositories (`users`), not `s.users`: the unbound one would use a different connection and, with SQLite's single writer, wait forever for this transaction.
- No nesting: a service method that opens `Tx` must not call another that opens one. Share repository methods instead.
- Keep transactions short: SQLite has one writer, so a long transaction blocks every other write.
