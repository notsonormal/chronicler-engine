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

type queryer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type rowScanner interface {
	Scan(dest ...any) error
}

type database struct {
	w, r          *sql.DB
	clock         func() time.Time
	onCommit      func()
	onStoryCommit func()
	sealer        SecretSealer
	skipAPIKeys   bool
}

func (d *database) now() time.Time { return d.clock().UTC() }

func (d *database) run(ctx context.Context, fn func(queryer) error) (bool, error) {
	if d.w == nil {
		return false, errors.New("database is opened read-only")
	}
	tx, err := d.w.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	done := false
	defer func() {
		if !done {
			_ = tx.Rollback()
		}
	}()
	before, err := totalChanges(ctx, tx)
	if err != nil {
		return false, err
	}
	if err := fn(tx); err != nil {
		return false, err
	}
	after, err := totalChanges(ctx, tx)
	if err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	done = true
	return after != before, nil
}

// totalChanges counts the rows that the connection changed since it opened, cascades included.
func totalChanges(ctx context.Context, q queryer) (int64, error) {
	var n int64
	err := q.QueryRowContext(ctx, "SELECT total_changes()").Scan(&n)
	return n, err
}

func (d *database) notify(changed, storyChanged bool) {
	if storyChanged && d.onStoryCommit != nil {
		d.onStoryCommit()
	}
	if changed && d.onCommit != nil {
		d.onCommit()
	}
}

func (d *database) write(ctx context.Context, fn func(queryer) error) error {
	changed, err := d.run(ctx, fn)
	if err != nil {
		return err
	}
	d.notify(changed, false)
	return nil
}

func (d *database) writeStory(ctx context.Context, fn func(queryer) error) error {
	changed, err := d.run(ctx, fn)
	if err != nil {
		return err
	}
	d.notify(changed, changed)
	return nil
}

// writeShown is write for an fn that itself says whether the story log can show its change.
func (d *database) writeShown(ctx context.Context, fn func(queryer) (story bool, err error)) error {
	var story bool
	changed, err := d.run(ctx, func(q queryer) error {
		var err error
		story, err = fn(q)
		return err
	})
	if err != nil {
		return err
	}
	d.notify(changed, changed && story)
	return nil
}

func (d *database) writeSilent(ctx context.Context, fn func(queryer) error) error {
	_, err := d.run(ctx, fn)
	return err
}

func (d *database) read(ctx context.Context, fn func(queryer) error) error {
	tx, err := d.r.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	return fn(tx)
}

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

func exists(ctx context.Context, q queryer, query string, args ...any) (bool, error) {
	var one int
	err := q.QueryRowContext(ctx, query, args...).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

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

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

const tsLayout = "2006-01-02T15:04:05.000000000Z07:00"

// Fixed-width UTC with nanoseconds, so the text sorts lexicographically.
func formatTime(t time.Time) string { return t.UTC().Format(tsLayout) }

func parseTime(s string) (time.Time, error) {
	t, err := time.Parse(tsLayout, s)
	if err != nil {
		return time.Time{}, err
	}
	return t.UTC(), nil
}

func encodeJSON(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func decodeJSON(s string, v any) error { return json.Unmarshal([]byte(s), v) }

func isUnique(err error, column string) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed: "+column)
}

func toStrings[T ~string](in []T) []string {
	out := make([]string, len(in))
	for i, v := range in {
		out[i] = string(v)
	}
	return out
}

func fromStrings[T ~string](in []string) []T {
	out := make([]T, len(in))
	for i, v := range in {
		out[i] = T(v)
	}
	return out
}

func mapToStrings[K ~string, V ~string](in map[K]V) map[string]string {
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[string(k)] = string(v)
	}
	return out
}

func mapFromStrings[K ~string, V ~string](in map[string]string) map[K]V {
	out := make(map[K]V, len(in))
	for k, v := range in {
		out[K(k)] = V(v)
	}
	return out
}

func nonNilStrings(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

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
