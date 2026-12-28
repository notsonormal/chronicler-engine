package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
)

// queryer is the query surface shared by *sql.Tx and *sql.DB.
type queryer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// rowScanner is satisfied by *sql.Row and *sql.Rows.
type rowScanner interface {
	Scan(dest ...any) error
}

// database bundles the writer and reader pools, the clock and the commit callback.
type database struct {
	w, r     *sql.DB
	clock    func() time.Time
	onCommit func()
}

// now returns the UTC time from the configured clock.
func (d *database) now() time.Time { return d.clock().UTC() }

func (d *database) run(ctx context.Context, fn func(queryer) (bool, error)) (bool, error) {
	if d.w == nil {
		return false, errors.New("database is opened read-only")
	}
	tx, err := d.w.BeginTx(ctx, nil) // BEGIN IMMEDIATE via _txlock=immediate
	if err != nil {
		return false, err
	}
	done := false
	defer func() {
		if !done { // error or panic: roll back; a panic keeps propagating
			_ = tx.Rollback()
		}
	}()
	changed, err := fn(tx)
	if err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	done = true
	return changed, nil
}

// write runs fn in one write transaction and calls onCommit after commit if fn reported a change.
func (d *database) write(ctx context.Context, fn func(queryer) (bool, error)) error {
	changed, err := d.run(ctx, fn)
	if err != nil {
		return err
	}
	if changed && d.onCommit != nil {
		d.onCommit()
	}
	return nil
}

// writeSilent runs fn in one write transaction without ever calling onCommit (boot seeding).
func (d *database) writeSilent(ctx context.Context, fn func(queryer) error) error {
	_, err := d.run(ctx, func(q queryer) (bool, error) { return false, fn(q) })
	return err
}

// read runs fn inside one read snapshot transaction.
func (d *database) read(ctx context.Context, fn func(queryer) error) error {
	tx, err := d.r.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	return fn(tx)
}

// view runs fn in a read snapshot and returns its value.
func view[T any](ctx context.Context, d *database, fn func(queryer) (T, error)) (T, error) {
	var out T
	err := d.read(ctx, func(q queryer) error {
		var e error
		out, e = fn(q)
		return e
	})
	if err != nil {
		var zero T
		return zero, err
	}
	return out, nil
}

// eachRow runs a query and calls scan for every row; rows are closed before returning.
func eachRow(ctx context.Context, q queryer, query string, args []any, scan func(*sql.Rows) error) error {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		if err := scan(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}

// exists reports whether the query (selecting one column) returns at least one row.
func exists(ctx context.Context, q queryer, query string, args ...any) (bool, error) {
	var one int
	err := q.QueryRowContext(ctx, query, args...).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// affected checks that an Exec result updated at least one row, returning notFound otherwise.
func affected(res sql.Result, err error, notFound error) error {
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return notFound
	}
	return nil
}

// boolInt converts a bool to the 0/1 stored form.
func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

const tsLayout = "2006-01-02T15:04:05.000000000Z07:00"

// formatTime stores a time as fixed-width UTC text with nanoseconds (sorts lexicographically).
func formatTime(t time.Time) string { return t.UTC().Format(tsLayout) }

// parseTime reverses formatTime.
func parseTime(s string) (time.Time, error) {
	t, err := time.Parse(tsLayout, s)
	if err != nil {
		return time.Time{}, err
	}
	return t.UTC(), nil
}

// encodeJSON encodes v as a JSON document, returning any marshal error.
func encodeJSON(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// decodeJSON decodes a JSON document.
func decodeJSON(s string, v any) error { return json.Unmarshal([]byte(s), v) }

// isUnique reports whether err is a SQLite UNIQUE violation on the given table.column.
func isUnique(err error, column string) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed: "+column)
}

// toStrings converts a slice of string-based values to []string, never returning nil.
func toStrings[T ~string](in []T) []string {
	out := make([]string, len(in))
	for i, v := range in {
		out[i] = string(v)
	}
	return out
}

// fromStrings converts a []string to a slice of string-based values, never returning nil.
func fromStrings[T ~string](in []string) []T {
	out := make([]T, len(in))
	for i, v := range in {
		out[i] = T(v)
	}
	return out
}

// mapToStrings converts a map of string-based keys and values to map[string]string.
func mapToStrings[K ~string, V ~string](in map[K]V) map[string]string {
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[string(k)] = string(v)
	}
	return out
}

// mapFromStrings converts a map[string]string to a map of string-based keys and values.
func mapFromStrings[K ~string, V ~string](in map[string]string) map[K]V {
	out := make(map[K]V, len(in))
	for k, v := range in {
		out[K(k)] = V(v)
	}
	return out
}

// nonNilStrings returns a non-nil slice, converting nil to an empty slice.
func nonNilStrings(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

// cloneIntPtr copies an optional *int.
func cloneIntPtr(p *int) *int {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func bad(format string, a ...any) error {
	return fmt.Errorf("%w: %s", errtext.ErrInvalidInput, fmt.Sprintf(format, a...))
}
