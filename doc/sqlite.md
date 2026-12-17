# sqlite

`pkg/sqlite` opens one SQLite file as two connection pools, using the pure-Go `modernc.org/sqlite` driver (no cgo).

```go
db, err := sqlite.Open(ctx, cfg.DB.Path)
defer db.Close()

db.Write  // *sql.DB, one connection
db.Read   // *sql.DB, max(4, NumCPU) connections, read-only
db.Conn() // dbtx.Conn{Read, Write} for repositories
db.Tx(ctx, fn) // transaction on the writer (dbtx.Transactor)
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
