// Package sqlstore executes explicit SQL using database/sql and sqlx mapping.
// SQL text and arguments are never emitted to application logs.
package sqlstore

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"esx/pkg/lifecycle"

	"github.com/go-sql-driver/mysql"
	x "github.com/jmoiron/sqlx"
)

var ErrNotFound = sql.ErrNoRows

// mysqlDuplicateEntry is MySQL error 1062 (ER_DUP_ENTRY).
const mysqlDuplicateEntry = 1062

// IsDuplicateKey reports whether err is a MySQL unique-key violation, the
// signal stores use to turn a racing insert into "already exists".
func IsDuplicateKey(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == mysqlDuplicateEntry
}

// SqlConf names the driver and DSN.
type SqlConf struct{ DriverName, DataSource string }

// Session is what both connections and transactions offer to models.
type Session interface {
	ExecCtx(context.Context, string, ...any) (sql.Result, error)
	QueryRowCtx(context.Context, any, string, ...any) error
	QueryRowsCtx(context.Context, any, string, ...any) error
}

// SqlConn is a pooled connection that can also run transactions.
type SqlConn interface {
	Session
	RawDB() (*sql.DB, error)
	TransactCtx(context.Context, func(context.Context, Session) error) error
}

// conn implements SqlConn on sqlx; inside TransactCtx ext is the transaction.
type conn struct {
	db  *x.DB
	ext x.ExtContext
	// afterCommit collects hooks registered inside TransactCtx; nil outside a transaction.
	afterCommit *[]func()
}

// NewConn opens a pool with bounded open/idle connections and lifetime, closed at shutdown.
func NewConn(c SqlConf) (SqlConn, error) {
	db, err := x.Open(c.DriverName, c.DataSource)
	if err != nil {
		return nil, err
	}
	lifecycle.TrackResource(db)
	db.SetMaxOpenConns(64)
	db.SetMaxIdleConns(16)
	db.SetConnMaxLifetime(10 * time.Minute)
	return &conn{db: db, ext: db}, nil
}

// NewMysql panics when the MySQL pool cannot be opened (startup only).
func NewMysql(dsn string) SqlConn {
	c, err := NewConn(SqlConf{DriverName: "mysql", DataSource: dsn})
	if err != nil {
		panic(err)
	}
	return c
}

// NewSqlConnFromDB wraps an existing *sql.DB as a MySQL SqlConn.
func NewSqlConnFromDB(db *sql.DB) SqlConn { v := x.NewDb(db, "mysql"); return &conn{db: v, ext: v} }

// RawDB exposes the pool for drivers and migrations.
func (c *conn) RawDB() (*sql.DB, error) { return c.db.DB, nil }

// ExecCtx runs a statement on the pool or transaction.
func (c *conn) ExecCtx(ctx context.Context, q string, args ...any) (sql.Result, error) {
	return c.ext.ExecContext(ctx, q, args...)
}

// QueryRowCtx scans one row; no row yields ErrNotFound.
func (c *conn) QueryRowCtx(ctx context.Context, v any, q string, args ...any) error {
	return x.GetContext(ctx, c.ext, v, q, args...)
}

// QueryRowsCtx scans all rows into a slice.
func (c *conn) QueryRowsCtx(ctx context.Context, v any, q string, args ...any) error {
	return x.SelectContext(ctx, c.ext, v, q, args...)
}

// TransactCtx commits when fn succeeds and rolls back otherwise; AfterCommit hooks run only after commit.
func (c *conn) TransactCtx(ctx context.Context, fn func(context.Context, Session) error) error {
	tx, err := c.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var hooks []func()
	if err = fn(ctx, &conn{db: c.db, ext: tx, afterCommit: &hooks}); err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	for _, hook := range hooks {
		hook()
	}
	return nil
}

// AfterCommit registers fn to run once the TransactCtx transaction owning
// session commits; a rollback discards it. It reports false when session is
// not such a transaction, in which case fn is not registered.
func AfterCommit(session Session, fn func()) bool {
	c, ok := session.(*conn)
	if !ok || c.afterCommit == nil {
		return false
	}
	*c.afterCommit = append(*c.afterCommit, fn)
	return true
}
