package adaptor

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"runtime"

	"github.com/xoctopus/sqlx/pkg/frag"
)

// Wrap adapts *sql.DB to DB. If ew is non-nil, it wraps non-nil errors returned
// by Exec, Query, and Tx commit.
func Wrap(d *sql.DB, ew func(error) error) DB {
	return &db{
		DB: d,
		ew: ew,
	}
}

type db struct {
	*sql.DB
	ew func(error) error
}

func (d *db) wrapErr(err error) error {
	if err == nil || d.ew == nil {
		return err
	}
	return d.ew(err)
}

func (d *db) D() *sql.DB {
	return d.DB
}

// Exec runs f. Prefer ExecutorFrom(ctx) when present; otherwise use *sql.DB.
// A nil fragment is a no-op.
func (d *db) Exec(ctx context.Context, f frag.Fragment) (sql.Result, error) {
	if frag.IsNil(f) {
		return nil, nil
	}
	q, args := frag.Collect(ctx, f)
	if exec := ExecutorFrom(ctx); exec != nil {
		result, err := exec.ExecContext(ctx, q, args...)
		if err != nil {
			return nil, d.wrapErr(err)
		}
		return result, nil
	}

	result, err := d.ExecContext(ctx, q, args...)
	if err != nil {
		return nil, d.wrapErr(err)
	}
	return result, nil
}

// Query runs f. Prefer ExecutorFrom(ctx) when present; otherwise use *sql.DB.
// A nil fragment is a no-op.
func (d *db) Query(ctx context.Context, f frag.Fragment) (*sql.Rows, error) {
	if frag.IsNil(f) {
		return nil, nil
	}
	q, args := frag.Collect(ctx, f)
	if exec := ExecutorFrom(ctx); exec != nil {
		result, err := exec.QueryContext(ctx, q, args...)
		if err != nil {
			return nil, d.wrapErr(err)
		}
		return result, nil
	}

	result, err := d.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, d.wrapErr(err)
	}
	return result, nil
}

// Tx runs f inside a transaction.
// If ctx already carries *sql.Tx, it is reused; otherwise a new transaction is begun.
// Panics that are error values are converted to returned errors after rollback.
func (d *db) Tx(ctx context.Context, f func(context.Context) error) (err error) {
	var (
		entry = false // if tx scope created
		tx    *sql.Tx // tx from context or begin tx.
	)

	if exec := ExecutorFrom(ctx); exec != nil {
		if _tx, ok := exec.(*sql.Tx); ok {
			tx = _tx
		}
	}

	if tx == nil {
		_tx, _err := d.BeginTx(ctx, nil)
		if _err != nil {
			return _err
		}
		tx = _tx
		entry = true
	}

	defer func() {
		if caught := recover(); caught != nil {
			rollback := tx.Rollback() // make sure rollback
			cause := func(caught, rollback error) error {
				if rollback == nil {
					return fmt.Errorf("cause: %w", caught)
				}
				return fmt.Errorf("caught: %w rollback: %w", caught, rollback)
			}
			switch e := caught.(type) {
			case runtime.Error:
				panic(cause(e, rollback))
			case error:
				err = cause(e, rollback)
				return
			default:
				panic(cause(fmt.Errorf("%v", e), rollback))
			}
		}
		if entry {
			if err != nil {
				if rollback := tx.Rollback(); rollback != nil {
					err = errors.Join(err, rollback)
				}
			} else {
				err = d.wrapErr(tx.Commit())
			}
		}
	}()

	err = f(WithExecutor(ctx, tx))
	return err
}
