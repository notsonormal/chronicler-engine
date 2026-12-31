package sqlite

import (
	"context"
	"database/sql"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
)

const sqliteHeader = "SQLite format 3\x00"

type store struct {
	*catalogStore
	*playStore
	*ledgerStore

	w, r *sql.DB
	lock *os.File
	once sync.Once
	err  error
}

var _ ports.Store = (*store)(nil)

func (s *store) Close() error {
	s.once.Do(func() {
		var errs []error
		if s.r != nil && s.r != s.w {
			errs = append(errs, s.r.Close())
		}
		if s.w != nil {
			errs = append(errs, s.w.Close())
		}
		if s.lock != nil {
			errs = append(errs, releaseLock(s.lock))
		}
		s.err = errors.Join(errs...)
	})
	return s.err
}

func fileDSN(abs string, writer bool) string {
	u := url.URL{Path: abs}
	params := []string{
		"_pragma=foreign_keys(1)",
		"_pragma=synchronous(NORMAL)",
		"_pragma=busy_timeout(5000)",
	}
	if writer {
		params = append(params, "_txlock=immediate")
	} else {
		params = append(params, "_pragma=query_only(1)")
	}
	return "file:" + u.EscapedPath() + "?" + strings.Join(params, "&")
}

// Reads the file header before SQLite can create sidecars or take a lock; ok=false means fall back to querying SQLite.
func peekUserVersion(path string) (version int, ok bool) {
	f, err := os.Open(path)
	if err != nil {
		return 0, errors.Is(err, fs.ErrNotExist)
	}
	defer func() { _ = f.Close() }()
	fi, err := f.Stat()
	if err != nil {
		return 0, false
	}
	if fi.Size() == 0 {
		return 0, true
	}
	if st, err := os.Stat(path + "-wal"); err == nil && st.Size() > 0 {
		return 0, false
	}
	hdr := make([]byte, 100)
	if _, err := io.ReadFull(f, hdr); err != nil {
		return 0, false
	}
	if string(hdr[:16]) != sqliteHeader {
		return 0, false
	}
	return int(binary.BigEndian.Uint32(hdr[60:64])), true
}

func tooNew(have, want int) error {
	return fmt.Errorf("%w: database is at version %d, this binary knows %d", ports.ErrSchemaTooNew, have, want)
}

func checkVersion(ver, known int, shipped ports.Shipped) error {
	if ver > known {
		return tooNew(ver, known)
	}
	if ver == 0 && !shipped.DefaultSettings.IsZero() {
		if err := shipped.DefaultSettings.Check(); err != nil {
			return bad("the default Settings: %v", err)
		}
		if err := shipped.DefaultSettings.CheckModeDefaults(settings.PresetLookup(shipped.Presets)); err != nil {
			return bad("the default Settings: %v", err)
		}
	}
	return nil
}

func readUserVersionReadOnly(ctx context.Context, abs string) (int, error) {
	ro, err := sql.Open("sqlite", fileDSN(abs, false))
	if err != nil {
		return 0, err
	}
	defer func() { _ = ro.Close() }()
	ro.SetMaxOpenConns(1)
	var ver int
	if err := ro.QueryRowContext(ctx, "PRAGMA user_version").Scan(&ver); err != nil {
		return 0, err
	}
	return ver, nil
}

// SQLite reports a WAL refusal as an answer, not an error, so the returned journal_mode is checked.
func enableWAL(ctx context.Context, db *sql.DB, folder string) error {
	var mode string
	if err := db.QueryRowContext(ctx, "PRAGMA journal_mode=wal").Scan(&mode); err != nil {
		return err
	}
	if mode != "wal" {
		return fmt.Errorf("SQLite did not enable WAL mode in %s: journal_mode answered %q", folder, mode)
	}
	return nil
}

type SecretSealer interface {
	SealString(plaintext string) (string, error)
	OpenString(ciphertext string) (string, error)
}

type openConfig struct {
	sealer      SecretSealer
	skipAPIKeys bool
}

type Option func(*openConfig)

func WithSealer(s SecretSealer) Option {
	return func(c *openConfig) {
		c.sealer = s
	}
}

func SkipAPIKeys() Option {
	return func(c *openConfig) {
		c.skipAPIKeys = true
	}
}

func OpenSQLite(ctx context.Context, path string, opts ports.Options, extra ...Option) (ports.Store, error) {
	var cfg openConfig
	for _, opt := range extra {
		if opt != nil {
			opt(&cfg)
		}
	}
	if path == "" || path == ":memory:" {
		return nil, fmt.Errorf("%w: database path %q", errtext.ErrInvalidInput, path)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	known := len(Migrations())
	ver, ok := peekUserVersion(abs)
	if ok {
		if err := checkVersion(ver, known, opts.Shipped); err != nil {
			return nil, err
		}
	}
	folder := filepath.Dir(abs)
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return nil, fmt.Errorf("create the database folder %s: %w", folder, err)
	}
	lock, err := acquireLock(abs + ".lock")
	if err != nil {
		return nil, err
	}
	var w, r *sql.DB
	fail := func(err error) (ports.Store, error) {
		if r != nil {
			_ = r.Close()
		}
		if w != nil {
			_ = w.Close()
		}
		_ = releaseLock(lock)
		return nil, err
	}
	// Re-peek under the lock in case another process initialized or migrated the file.
	ver, ok = peekUserVersion(abs)
	if ok {
		if err := checkVersion(ver, known, opts.Shipped); err != nil {
			return fail(err)
		}
	} else if _, statErr := os.Stat(abs + "-wal"); statErr == nil {
		// Check user_version read-only so a too-new DB with an uncheckpointed WAL is refused without opening writable.
		roVer, roErr := readUserVersionReadOnly(ctx, abs)
		if roErr != nil {
			return fail(roErr)
		}
		if err := checkVersion(roVer, known, opts.Shipped); err != nil {
			return fail(err)
		}
		ver, ok = roVer, true
	}
	if w, err = sql.Open("sqlite", fileDSN(abs, true)); err != nil {
		return fail(err)
	}
	w.SetMaxOpenConns(1)
	if !ok {
		if err := w.QueryRowContext(ctx, "PRAGMA user_version").Scan(&ver); err != nil {
			return fail(err)
		}
		if err := checkVersion(ver, known, opts.Shipped); err != nil {
			return fail(err)
		}
	}
	if err := enableWAL(ctx, w, folder); err != nil {
		return fail(err)
	}
	log := opts.Log
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	to, err := applyMigrations(ctx, w, ver, opts.Shipped, log)
	if err != nil {
		return fail(err)
	}
	if to > ver {
		log.Info("migrated database", "from_version", ver, "to_version", to)
	}
	if r, err = sql.Open("sqlite", fileDSN(abs, false)); err != nil {
		return fail(err)
	}
	r.SetMaxOpenConns(4)
	st, err := assemble(ctx, w, r, lock, opts, cfg, ver == 0)
	if err != nil {
		return fail(err)
	}
	log.Debug("opened database", "path", abs, "schema_version", to)
	return st, nil
}

func readOnlyDSN(abs string, immutable bool) string {
	u := url.URL{Path: abs}
	params := []string{
		"mode=ro",
		"_pragma=foreign_keys(1)",
		"_pragma=busy_timeout(5000)",
		"_pragma=query_only(1)",
	}
	if immutable {
		params = append(params, "immutable=1")
	}
	return "file:" + u.EscapedPath() + "?" + strings.Join(params, "&")
}

func hasSidecar(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// Uses immutable=1 when no WAL/journal sidecars exist so read-only files never gain -wal/-shm.
// Callers reading alongside a live writer must open after the writer has opened the DB.
func OpenReadOnly(ctx context.Context, path string, opts ports.Options, extra ...Option) (ports.Store, error) {
	var cfg openConfig
	for _, opt := range extra {
		if opt != nil {
			opt(&cfg)
		}
	}
	if path == "" || path == ":memory:" {
		return nil, fmt.Errorf("%w: database path %q", errtext.ErrInvalidInput, path)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	fi, err := os.Stat(abs)
	if err != nil {
		return nil, fmt.Errorf("open database read-only: %w", err)
	}
	if fi.IsDir() {
		return nil, fmt.Errorf("%w: database path %q is a directory", errtext.ErrInvalidInput, path)
	}
	immutable := !hasSidecar(abs+"-wal") && !hasSidecar(abs+"-shm") && !hasSidecar(abs+"-journal")
	r, ver, err := probeReadOnly(ctx, readOnlyDSN(abs, immutable))
	if err != nil {
		return nil, err
	}
	known := len(Migrations())
	if ver > known {
		_ = r.Close()
		return nil, tooNew(ver, known)
	}
	if ver == 0 {
		_ = r.Close()
		return nil, fmt.Errorf("database is not initialized (schema version 0, expected %d); start the server first", known)
	}
	if ver < known {
		_ = r.Close()
		return nil, fmt.Errorf("database schema version %d is older than expected %d; start the server to migrate it", ver, known)
	}
	st, err := assemble(ctx, nil, r, nil, opts, cfg, false)
	if err != nil {
		_ = r.Close()
		return nil, err
	}
	return st, nil
}

func probeReadOnly(ctx context.Context, dsn string) (*sql.DB, int, error) {
	r, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, 0, err
	}
	r.SetMaxOpenConns(4)
	var ver int
	if err := r.QueryRowContext(ctx, "PRAGMA user_version").Scan(&ver); err != nil {
		_ = r.Close()
		return nil, 0, fmt.Errorf("read schema version: %w", err)
	}
	return r, ver, nil
}

func storedSlotsCheck(ctx context.Context, r *sql.DB) (bool, error) {
	var slots settings.ConnectionSlots
	err := r.QueryRowContext(ctx, `SELECT slot_narration,slot_quantifier,slot_objective_check,slot_impersonate,slot_options FROM settings WHERE id=1`).
		Scan(&slots.Narration, &slots.Quantifier, &slots.ObjectiveCheck, &slots.Impersonate, &slots.Options)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	rows, err := r.QueryContext(ctx, `SELECT id FROM connections ORDER BY position`)
	if err != nil {
		return true, err
	}
	defer func() { _ = rows.Close() }()
	s := settings.Settings{Slots: slots}
	for rows.Next() {
		var id ident.ConnectionID
		if err := rows.Scan(&id); err != nil {
			return true, err
		}
		s.Connections = append(s.Connections, settings.Connection{ID: id})
	}
	if err := rows.Err(); err != nil {
		return true, err
	}
	if err := s.CheckSlots(); err != nil {
		return true, bad("the stored Settings: %v", err)
	}
	return true, nil
}

func applyInitialSettings(ctx context.Context, cat *catalogStore, r *sql.DB, cfg openConfig, fresh bool, defaults settings.Settings) error {
	seedDefaults := func() error {
		if defaults.IsZero() {
			return nil
		}
		if err := defaults.Check(); err != nil {
			return bad("the default Settings: %v", err)
		}
		return cat.seed(ctx, defaults)
	}
	hasStored, err := storedSettingsExists(ctx, r)
	if err != nil {
		return err
	}
	if cat.db.w == nil {
		if !hasStored {
			if defaults.IsZero() {
				return nil
			}
			if err := defaults.Check(); err != nil {
				return bad("the default Settings: %v", err)
			}
			cp := defaults
			cat.readOnlyInitial = &cp
			return nil
		}
		if _, err := storedSlotsCheck(ctx, r); err != nil {
			return err
		}
		connCount, err := storedConnectionsCount(ctx, r)
		if err != nil {
			return err
		}
		if connCount > 0 || len(defaults.Connections) == 0 {
			return nil
		}
		stored, err := loadSettings(ctx, r, cfg.sealer, cfg.skipAPIKeys)
		if err != nil {
			return err
		}
		if err := stored.CheckSlots(); err != nil {
			return bad("the stored Settings: %v", err)
		}
		next := stored.WithInitialConnections(defaults)
		if err := next.Check(); err != nil {
			return bad("the stored Settings: %v", err)
		}
		cat.readOnlyInitial = &next
		return nil
	}
	if fresh || !hasStored {
		if err := seedDefaults(); err != nil {
			return err
		}
	} else {
		connCount, err := storedConnectionsCount(ctx, r)
		if err != nil {
			return err
		}
		if connCount == 0 && len(defaults.Connections) > 0 {
			stored, err := loadSettings(ctx, r, cfg.sealer, cfg.skipAPIKeys)
			if err != nil {
				return err
			}
			if err := stored.CheckSlots(); err != nil {
				return bad("the stored Settings: %v", err)
			}
			next := stored.WithInitialConnections(defaults)
			if err := next.Check(); err != nil {
				return bad("the stored Settings: %v", err)
			}
			if err := cat.seed(ctx, next); err != nil {
				return err
			}
		}
	}
	_, err = storedSlotsCheck(ctx, r)
	return err
}

func storedSettingsExists(ctx context.Context, r *sql.DB) (bool, error) {
	var one int
	err := r.QueryRowContext(ctx, `SELECT 1 FROM settings WHERE id=1`).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func storedConnectionsCount(ctx context.Context, r *sql.DB) (int, error) {
	var n int
	if err := r.QueryRowContext(ctx, `SELECT COUNT(*) FROM connections`).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

func assemble(ctx context.Context, w, r *sql.DB, lock *os.File, opts ports.Options, cfg openConfig, fresh bool) (*store, error) {
	clock := opts.Clock
	if clock == nil {
		clock = func() time.Time { return time.Now().UTC() }
	}
	db := &database{
		w:             w,
		r:             r,
		clock:         clock,
		onCommit:      opts.OnCommit,
		onStoryCommit: opts.OnStoryCommit,
		sealer:        cfg.sealer,
		skipAPIKeys:   cfg.skipAPIKeys,
	}
	cat := newCatalogStore(db, opts.Shipped)
	if err := applyInitialSettings(ctx, cat, r, cfg, fresh, opts.Shipped.DefaultSettings); err != nil {
		return nil, err
	}
	if !fresh && !cfg.skipAPIKeys {
		if err := verifyStoredAPIKeys(ctx, r, cfg.sealer); err != nil {
			return nil, err
		}
	}
	return &store{
		catalogStore: cat,
		playStore:    newPlayStore(db, cat),
		ledgerStore:  newLedgerStore(db, cat),
		w:            w,
		r:            r,
		lock:         lock,
	}, nil
}
