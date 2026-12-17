// Package dbtx lets services run several repositories in one transaction
// while the repositories stay unaware of it.
//
// A repository holds a Conn and has a WithTx method returning a copy bound to
// a transaction. A service opens the transaction with a Transactor and binds
// the repositories it needs:
//
//	err := s.db.Tx(ctx, func(tx dbtx.DBTX) error {
//		users := s.users.WithTx(tx)
//		...
//	})
package dbtx

import (
	"context"
	"database/sql"
	"errors"
)

// DBTX is what both *sql.DB and *sql.Tx satisfy, so repository code runs the
// same inside or outside a transaction.
type DBTX interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Transactor runs fn in a transaction: rollback on error or panic, commit
// otherwise. Transactions don't nest: don't call Tx inside fn.
type Transactor interface {
	Tx(ctx context.Context, fn func(tx DBTX) error) error
}

// Conn is what a repository holds: reads go to Read, writes to Write.
type Conn struct {
	Read  DBTX
	Write DBTX
}

// WithTx returns a Conn that sends reads and writes to tx, so reads see the
// transaction's own writes.
func (c Conn) WithTx(tx DBTX) Conn {
	return Conn{Read: tx, Write: tx}
}

// Run implements Transactor.Tx for a *sql.DB.
func Run(ctx context.Context, db *sql.DB, fn func(tx DBTX) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()

			panic(p)
		}
	}()

	if err := fn(tx); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return errors.Join(err, rbErr)
		}

		return err
	}

	return tx.Commit()
}
