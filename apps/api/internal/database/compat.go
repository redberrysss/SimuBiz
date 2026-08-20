package database

import (
	"context"
	"database/sql"
	"strconv"
	"strings"
)

type CompatDB struct {
	*sql.DB
	isSQLite bool
}

func NewCompatDB(db *sql.DB, isSQLite bool) *CompatDB {
	return &CompatDB{DB: db, isSQLite: isSQLite}
}

func (d *CompatDB) rewriteQuery(query string) string {
	if !d.isSQLite {
		return query
	}
	result := query
	n := 1
	for {
		idx := strings.Index(result, "$"+strconv.Itoa(n))
		if idx == -1 {
			break
		}
		result = result[:idx] + "?" + result[idx+len("$"+strconv.Itoa(n)):]
		n++
	}
	return result
}

func (d *CompatDB) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return d.DB.ExecContext(ctx, d.rewriteQuery(query), args...)
}

func (d *CompatDB) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return d.DB.QueryContext(ctx, d.rewriteQuery(query), args...)
}

func (d *CompatDB) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return d.DB.QueryRowContext(ctx, d.rewriteQuery(query), args...)
}

func (d *CompatDB) Exec(query string, args ...any) (sql.Result, error) {
	return d.DB.Exec(d.rewriteQuery(query), args...)
}

func (d *CompatDB) Query(query string, args ...any) (*sql.Rows, error) {
	return d.DB.Query(d.rewriteQuery(query), args...)
}

func (d *CompatDB) QueryRow(query string, args ...any) *sql.Row {
	return d.DB.QueryRow(d.rewriteQuery(query), args...)
}

func (d *CompatDB) PrepareContext(ctx context.Context, query string) (*sql.Stmt, error) {
	return d.DB.PrepareContext(ctx, d.rewriteQuery(query))
}

func (d *CompatDB) Prepare(query string) (*sql.Stmt, error) {
	return d.DB.Prepare(d.rewriteQuery(query))
}

var _ interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
	Exec(string, ...any) (sql.Result, error)
	Query(string, ...any) (*sql.Rows, error)
	QueryRow(string, ...any) *sql.Row
} = (*CompatDB)(nil)
