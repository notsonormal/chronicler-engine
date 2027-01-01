// Package storetest holds store-agnostic clocks, shipped fixtures, and assertions for store tests.
package storetest

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
)

type Design struct {
	OpenSQLite func(ctx context.Context, path string, opts ports.Options) (ports.Store, error)
	OpenMemory func(opts ports.Options) (ports.Store, error)
	Migrations func() []ports.Migration
	// ReopenMemory opens a new in-memory store on what store holds, as the restore of a visitor does.
	ReopenMemory func(store ports.Store, opts ports.Options) (ports.Store, error)
}

type Env struct {
	Store        ports.Store
	Clock        *Clock
	Commits      *Commits
	StoryCommits *Commits
	Path         string
	Design       Design
	Opts         ports.Options
}

type Backend struct {
	Name   string
	SQLite bool
}

func BothBackends() []Backend {
	return []Backend{
		{Name: "memory", SQLite: false},
		{Name: "sqlite", SQLite: true},
	}
}

func OpenEnv(ctx context.Context, t *testing.T, design Design, b Backend, shipped ports.Shipped) *Env {
	t.Helper()
	if design.OpenSQLite == nil || design.OpenMemory == nil {
		t.Fatal("design constructors must not be nil")
	}
	clock := NewClock(BaseTime())
	commits := NewCommits()
	storyCommits := NewCommits()
	opts := ports.Options{
		Shipped:       shipped,
		OnCommit:      commits.Inc,
		OnStoryCommit: storyCommits.Inc,
		Clock:         clock.Now,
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
		Store:        store,
		Clock:        clock,
		Commits:      commits,
		StoryCommits: storyCommits,
		Path:         path,
		Design:       design,
		Opts:         opts,
	}
	t.Cleanup(func() {
		_ = env.Store.Close()
	})
	return env
}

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

func WantOK(t *testing.T, msg string, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: unexpected error: %v", msg, err)
	}
}

func WantErr(t *testing.T, msg string, err, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("%s: got error %v, want %v", msg, err, target)
	}
}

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

func AssertCommits(t *testing.T, msg string, c *Commits, want int) {
	t.Helper()
	got := c.Reset()
	if got != want {
		t.Errorf("%s: OnCommit fired %d times, want %d", msg, got, want)
	}
}
