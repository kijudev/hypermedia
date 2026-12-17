// Package sqlite opens a SQLite database as two connection pools on one file:
// a single-connection writer and a pool of readers.
//
// SQLite allows one writer at a time. With one writer connection, writes
// queue up in Go instead of failing with "database is locked", and
// transactions start with BEGIN IMMEDIATE so they never fail midway when
// upgrading from read to write. WAL mode lets readers run alongside it.
//
// Repositories hold a Conn and have a WithTx method returning a copy bound
// to a transaction, so they stay unaware of transactions. A service opens
// the transaction with Tx and binds the repositories it needs:
//
//	err := s.db.Tx(ctx, func(tx sqlite.DBTX) error {
//		users := s.users.WithTx(tx)
//		...
//	})
package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"runtime"
	"strings"

	_ "modernc.org/sqlite"
)

// DB is one SQLite file opened as a writer and a reader pool.
type DB struct {
	Write *sql.DB
	Read  *sql.DB
}

var pragmas = []string{
	"journal_mode(WAL)",
	fmt.Sprintf("busy_timeout(%d)", busyTimeout.Milliseconds()),
	"foreign_keys(ON)",
	"synchronous(NORMAL)",
}

// Open opens the database file at path, creating it if needed. path must be a
// file: ":memory:" would give the two pools two different databases.
func Open(ctx context.Context, path string) (*DB, error) {
	write, err := open(ctx, path, "_txlock=immediate")
	if err != nil {
		return nil, fmt.Errorf("sqlite: open writer: %w", err)
	}

	write.SetMaxOpenConns(writerConns)

	read, err := open(ctx, path, "_pragma=query_only(1)")
	if err != nil {
		_ = write.Close()

		return nil, fmt.Errorf("sqlite: open reader: %w", err)
	}

	read.SetMaxOpenConns(max(minReaderConns, runtime.NumCPU()))

	return &DB{Write: write, Read: read}, nil
}

func open(ctx context.Context, path, extra string) (*sql.DB, error) {
	params := make([]string, 0, len(pragmas)+1)
	for _, p := range pragmas {
		params = append(params, "_pragma="+p)
	}

	params = append(params, extra)

	db, err := sql.Open("sqlite", "file:"+path+"?"+strings.Join(params, "&"))
	if err != nil {
		return nil, err
	}

	// sql.Open doesn't connect; ping so a bad path fails here, not on first use.
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()

		return nil, err
	}

	return db, nil
}

// Conn returns the pools for a repository to hold.
func (db *DB) Conn() Conn {
	return Conn{Read: db.Read, Write: db.Write}
}

// Tx runs fn in a transaction on the writer: rollback on error or panic,
// commit otherwise. Transactions don't nest: don't call Tx inside fn.
func (db *DB) Tx(ctx context.Context, fn func(tx DBTX) error) error {
	return runTx(ctx, db.Write, fn)
}

func (db *DB) Close() error {
	return errors.Join(db.Read.Close(), db.Write.Close())
}
