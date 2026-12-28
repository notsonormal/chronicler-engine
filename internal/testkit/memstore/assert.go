package memstore

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
)

// Design exports the constructors and migration list of one storage implementation.
type Design struct {
	OpenSQLite func(ctx context.Context, path string, opts ports.Options) (ports.Store, error)
	OpenMemory func(opts ports.Options) (ports.Store, error)
	Migrations func() []ports.Migration
}

// Env bundles a Store with its Clock, Commit counter, and path (empty for Memory).
type Env struct {
	Store   ports.Store
	Clock   *Clock
	Commits *Commits
	Path    string
	Design  Design
	Opts    ports.Options
}

// Backend selects SQLite or Memory for parameterized scenario runs.
type Backend struct {
	Name   string
	SQLite bool
}

// BothBackends returns Memory and SQLite backends in deterministic order.
func BothBackends() []Backend {
	return []Backend{
		{Name: "memory", SQLite: false},
		{Name: "sqlite", SQLite: true},
	}
}

// OpenEnv opens a fresh Store for backend with DefaultShipped (unless opts is customized) and
// registers t.Cleanup to close it.
func OpenEnv(ctx context.Context, t *testing.T, design Design, b Backend, shipped ports.Shipped) *Env {
	t.Helper()
	if design.OpenSQLite == nil || design.OpenMemory == nil {
		t.Fatal("design constructors must not be nil")
	}
	clock := NewClock(BaseTime())
	commits := NewCommits()
	opts := ports.Options{
		Shipped:  shipped,
		OnCommit: commits.Inc,
		Clock:    clock.Now,
	}
	var (
		store ports.Store
		path  string
		err   error
	)
	if b.SQLite {
		path = filepath.Join(t.TempDir(), "store.db")
		store, err = design.OpenSQLite(ctx, path, opts)
	} else {
		store, err = design.OpenMemory(opts)
	}
	if err != nil {
		t.Fatalf("open %s store: %v", b.Name, err)
	}
	if store == nil {
		t.Fatalf("open %s store returned nil Store and nil error", b.Name)
	}
	env := &Env{
		Store:   store,
		Clock:   clock,
		Commits: commits,
		Path:    path,
		Design:  design,
		Opts:    opts,
	}
	t.Cleanup(func() {
		_ = env.Store.Close()
	})
	return env
}

// Reopen closes the SQLite store in env and opens a new handle at the same path using env.Opts.
func (e *Env) Reopen(ctx context.Context, t *testing.T) {
	t.Helper()
	if e.Path == "" {
		t.Fatal("Reopen called on in-memory Env")
	}
	if err := e.Store.Close(); err != nil {
		t.Fatalf("close before reopen: %v", err)
	}
	store, err := e.Design.OpenSQLite(ctx, e.Path, e.Opts)
	if err != nil {
		t.Fatalf("reopen sqlite store: %v", err)
	}
	if store == nil {
		t.Fatal("reopen sqlite store returned nil")
	}
	e.Store = store
}

// WantOK fails the test immediately if err is non-nil.
func WantOK(t *testing.T, msg string, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: unexpected error: %v", msg, err)
	}
}

// WantErr fails the test if err does not match target via errors.Is.
func WantErr(t *testing.T, msg string, err, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("%s: got error %v, want %v", msg, err, target)
	}
}

// WantReadErr fails the test unless err is a *ports.ReadError with the expected Record and
// wraps target via errors.Is.
func WantReadErr(t *testing.T, msg string, err error, record failure.Record, target error) {
	t.Helper()
	var re *ports.ReadError
	if !errors.As(err, &re) {
		t.Fatalf("%s: got %T (%v), want *ports.ReadError{Record:%q, Err:%v}", msg, err, err, record, target)
	}
	if re.Record != record {
		t.Fatalf("%s: ReadError.Record = %q, want %q (err=%v)", msg, re.Record, record, err)
	}
	if !errors.Is(err, target) {
		t.Fatalf("%s: ReadError wrapped %v, want %v", msg, re.Err, target)
	}
}

// AssertCommits checks that exactly want commits fired since the last Reset and resets the count.
func AssertCommits(t *testing.T, msg string, c *Commits, want int) {
	t.Helper()
	got := c.Reset()
	if got != want {
		t.Errorf("%s: OnCommit fired %d times, want %d", msg, got, want)
	}
}
