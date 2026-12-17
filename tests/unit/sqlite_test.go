package unit

import (
	"errors"
	"sync"
	"testing"

	"hypermedia/pkg/dbtx"
	"hypermedia/pkg/jobs"
	"hypermedia/pkg/migrate"
)

const concurrentWrites = 50

func TestTxCommitRollbackPanic(t *testing.T) {
	db := newDB(t)
	ctx := t.Context()

	if _, err := db.Write.ExecContext(ctx, `CREATE TABLE items (name TEXT)`); err != nil {
		t.Fatal(err)
	}

	count := func() (n int) {
		db.Read.QueryRowContext(ctx, `SELECT count(*) FROM items`).Scan(&n)

		return n
	}

	insert := func(tx dbtx.DBTX) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO items VALUES ('x')`)

		return err
	}

	if err := db.Tx(ctx, insert); err != nil || count() != 1 {
		t.Fatalf("commit: err=%v count=%d", err, count())
	}

	boom := errors.New("boom")
	if err := db.Tx(ctx, func(tx dbtx.DBTX) error { insert(tx); return boom }); !errors.Is(err, boom) || count() != 1 {
		t.Fatalf("rollback: err=%v count=%d", err, count())
	}

	func() {
		defer func() { recover() }()

		db.Tx(ctx, func(tx dbtx.DBTX) error { insert(tx); panic("p") })
	}()

	if count() != 1 {
		t.Fatalf("panic should roll back, count=%d", count())
	}

	if _, err := db.Read.ExecContext(ctx, `INSERT INTO items VALUES ('x')`); err == nil {
		t.Error("reader pool must be read-only")
	}
}

func TestConcurrentWritesDontLock(t *testing.T) {
	db := newDB(t)
	ctx := t.Context()
	db.Write.ExecContext(ctx, `CREATE TABLE n (v INTEGER)`)

	var wg sync.WaitGroup
	errs := make(chan error, concurrentWrites)

	for range concurrentWrites {
		wg.Go(func() {
			errs <- db.Tx(ctx, func(tx dbtx.DBTX) error {
				var c int
				if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM n`).Scan(&c); err != nil {
					return err
				}

				_, err := tx.ExecContext(ctx, `INSERT INTO n VALUES (?)`, c)

				return err
			})
		})
	}

	wg.Wait()
	close(errs)

	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestMigrationsAreIdempotent(t *testing.T) {
	db := newDB(t) // jobs already applied once

	applied, err := migrate.Up(t.Context(), db.Write, migrate.Module{Name: "jobs", FS: jobs.Migrations})
	if err != nil || len(applied) != 0 {
		t.Fatalf("rerun applied %d, err %v", len(applied), err)
	}
}
