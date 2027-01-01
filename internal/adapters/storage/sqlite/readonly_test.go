package sqlite_test

import (
	"bytes"
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/sqlite"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func TestOpenReadOnly(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("missing_db_fails_without_creating_files", func(t *testing.T) {
		dbPath := filepath.Join(t.TempDir(), "missing.db")
		st, err := sqlite.OpenReadOnly(ctx, dbPath, ports.Options{Shipped: storetest.DefaultShipped()})
		if st != nil {
			_ = st.Close()
			t.Fatal("expected OpenReadOnly to fail for missing file")
		}
		if err == nil {
			t.Fatal("expected error for missing file")
		}
		for _, suffix := range []string{"", ".lock", "-wal", "-shm"} {
			if _, statErr := os.Stat(dbPath + suffix); !os.IsNotExist(statErr) {
				t.Fatalf("expected %s not to exist, stat err=%v", dbPath+suffix, statErr)
			}
		}
	})

	t.Run("invalid_paths_rejected", func(t *testing.T) {
		for _, p := range []string{"", ":memory:", t.TempDir()} {
			st, err := sqlite.OpenReadOnly(ctx, p, ports.Options{Shipped: storetest.DefaultShipped()})
			if st != nil {
				_ = st.Close()
				t.Fatalf("expected OpenReadOnly(%q) to fail", p)
			}
			storetest.WantErr(t, "OpenReadOnly "+p, err, errtext.ErrInvalidInput)
		}
	})

	t.Run("schema_version_checks", func(t *testing.T) {
		known := 0
		for _, m := range sqlite.Migrations() {
			if m.Version > known {
				known = m.Version
			}
		}
		cases := []struct {
			name    string
			version int
			wantErr error
		}{
			{name: "uninitialized", version: 0},
			{name: "older", version: known - 1},
			{name: "newer", version: known + 1, wantErr: ports.ErrSchemaTooNew},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				dbPath := filepath.Join(t.TempDir(), "ver.db")
				raw, err := sql.Open("sqlite", dbPath)
				storetest.WantOK(t, "open raw sqlite", err)
				_, err = raw.ExecContext(ctx, "CREATE TABLE t(x INTEGER)")
				storetest.WantOK(t, "create table", err)
				_, err = raw.ExecContext(ctx, "PRAGMA user_version = "+itoa(tc.version))
				storetest.WantOK(t, "set user_version", err)
				storetest.WantOK(t, "close raw", raw.Close())

				before, err := os.ReadFile(dbPath)
				storetest.WantOK(t, "read before", err)

				st, err := sqlite.OpenReadOnly(ctx, dbPath, ports.Options{Shipped: storetest.DefaultShipped()})
				if st != nil {
					_ = st.Close()
					t.Fatalf("expected OpenReadOnly to fail for schema version %d", tc.version)
				}
				if tc.wantErr != nil {
					storetest.WantErr(t, tc.name, err, tc.wantErr)
				} else if err == nil {
					t.Fatalf("expected error for schema version %d", tc.version)
				}

				after, err := os.ReadFile(dbPath)
				storetest.WantOK(t, "read after", err)
				if !bytes.Equal(before, after) {
					t.Fatalf("OpenReadOnly modified %s", dbPath)
				}
			})
		}
	})

	t.Run("no_connection_database_writes_nothing", func(t *testing.T) {
		dir := t.TempDir()
		dbPath := filepath.Join(dir, "zero.db")
		rw, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: shippedWithoutConnections()})
		storetest.WantOK(t, "OpenSQLite", err)
		storetest.WantOK(t, "close rw", rw.Close())
		for _, suffix := range []string{".lock", "-wal", "-shm"} {
			_ = os.Remove(dbPath + suffix)
		}
		before, err := os.ReadFile(dbPath)
		storetest.WantOK(t, "read before", err)
		statBefore, err := os.Stat(dbPath)
		storetest.WantOK(t, "stat before", err)

		ro, err := sqlite.OpenReadOnly(ctx, dbPath, ports.Options{Shipped: shippedWithConnection("file", "File Connection")})
		storetest.WantOK(t, "OpenReadOnly", err)
		got, err := ro.Settings(ctx)
		storetest.WantOK(t, "Settings", err)
		if len(got.Connections) != 0 {
			t.Fatalf("read-only Settings = %+v, want no Connections", got.Connections)
		}
		storetest.WantOK(t, "Close ro", ro.Close())

		after, err := os.ReadFile(dbPath)
		storetest.WantOK(t, "read after", err)
		statAfter, err := os.Stat(dbPath)
		storetest.WantOK(t, "stat after", err)
		if !bytes.Equal(before, after) || !statAfter.ModTime().Equal(statBefore.ModTime()) {
			t.Fatal("read-only open with no Connection modified the database file")
		}
		for _, suffix := range []string{".lock", "-wal", "-shm"} {
			if _, statErr := os.Stat(dbPath + suffix); !os.IsNotExist(statErr) {
				t.Fatalf("read-only open created sidecar %s: %v", dbPath+suffix, statErr)
			}
		}
	})

	t.Run("chmod_0444_unchanged_and_no_sidecars", func(t *testing.T) {
		dir := t.TempDir()
		dbPath := filepath.Join(dir, "ro.db")
		rw, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: storetest.DefaultShipped()})
		storetest.WantOK(t, "OpenSQLite", err)
		gid, err := rw.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-ro", DisplayName: "Read Only", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame", err)
		storetest.WantOK(t, "close rw", rw.Close())
		_ = os.Remove(dbPath + ".lock")
		_ = os.Remove(dbPath + "-wal")
		_ = os.Remove(dbPath + "-shm")

		storetest.WantOK(t, "chmod 0444", os.Chmod(dbPath, 0o444))
		t.Cleanup(func() { _ = os.Chmod(dbPath, 0o644) })

		statBefore, err := os.Stat(dbPath)
		storetest.WantOK(t, "stat before", err)
		bytesBefore, err := os.ReadFile(dbPath)
		storetest.WantOK(t, "read before", err)

		ro, err := sqlite.OpenReadOnly(ctx, dbPath, ports.Options{Shipped: storetest.DefaultShipped()})
		storetest.WantOK(t, "OpenReadOnly", err)
		rec, err := ro.GameRecords(ctx, gid)
		storetest.WantOK(t, "GameRecords", err)
		if rec.Game.ID != gid {
			t.Fatalf("read Game ID = %d, want %d", rec.Game.ID, gid)
		}
		if err := ro.SetInitialGame(ctx, gid); err == nil {
			t.Fatal("expected write on read-only store to fail")
		}
		storetest.WantOK(t, "Close ro", ro.Close())
		storetest.WantOK(t, "Close ro idempotent", ro.Close())

		statAfter, err := os.Stat(dbPath)
		storetest.WantOK(t, "stat after", err)
		bytesAfter, err := os.ReadFile(dbPath)
		storetest.WantOK(t, "read after", err)
		if !statAfter.ModTime().Equal(statBefore.ModTime()) || !bytes.Equal(bytesBefore, bytesAfter) {
			t.Fatalf("read-only open modified DB file: before=%v after=%v", statBefore.ModTime(), statAfter.ModTime())
		}
		for _, suffix := range []string{".lock", "-wal", "-shm"} {
			if _, statErr := os.Stat(dbPath + suffix); !os.IsNotExist(statErr) {
				t.Fatalf("expected no sidecar %s, stat err=%v", dbPath+suffix, statErr)
			}
		}
	})

	t.Run("reads_alongside_live_wal_writer", func(t *testing.T) {
		dbPath := filepath.Join(t.TempDir(), "live.db")
		rw, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: storetest.DefaultShipped()})
		storetest.WantOK(t, "OpenSQLite", err)
		t.Cleanup(func() { _ = rw.Close() })

		gid, err := rw.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-live", DisplayName: "Live", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame", err)

		ro, err := sqlite.OpenReadOnly(ctx, dbPath, ports.Options{Shipped: storetest.DefaultShipped()})
		storetest.WantOK(t, "OpenReadOnly alongside writer", err)
		t.Cleanup(func() { _ = ro.Close() })

		storetest.WantOK(t, "SaveText", rw.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{
				Text: "live wal message", State: storetest.SampleSwipeState("yard"),
			}})
			return e
		}))

		rec, err := ro.GameRecords(ctx, gid)
		storetest.WantOK(t, "GameRecords live", err)
		if len(rec.Story) != 2 || rec.Story[1].Swipes[0].Text != "live wal message" {
			t.Fatalf("a live read missed committed write: %+v", rec.Story)
		}
	})

	t.Run("reads_in_readonly_directory", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root ignores directory read-only mode")
		}
		dir := filepath.Join(t.TempDir(), "rodir")
		storetest.WantOK(t, "mkdir", os.Mkdir(dir, 0o755))
		dbPath := filepath.Join(dir, "ro.db")
		rw, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: storetest.DefaultShipped()})
		storetest.WantOK(t, "OpenSQLite", err)
		gid, err := rw.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-dir", DisplayName: "Dir", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame", err)
		storetest.WantOK(t, "close rw", rw.Close())
		_ = os.Remove(dbPath + ".lock")
		_ = os.Remove(dbPath + "-wal")
		_ = os.Remove(dbPath + "-shm")

		storetest.WantOK(t, "chmod file 0444", os.Chmod(dbPath, 0o444))
		storetest.WantOK(t, "chmod dir 0555", os.Chmod(dir, 0o555))
		t.Cleanup(func() {
			_ = os.Chmod(dir, 0o755)
			_ = os.Chmod(dbPath, 0o644)
		})

		ro, err := sqlite.OpenReadOnly(ctx, dbPath, ports.Options{Shipped: storetest.DefaultShipped()})
		storetest.WantOK(t, "OpenReadOnly in 0555 dir", err)
		t.Cleanup(func() { _ = ro.Close() })
		rec, err := ro.GameRecords(ctx, gid)
		storetest.WantOK(t, "GameRecords in 0555 dir", err)
		if rec.Game.ID != gid {
			t.Fatalf("read Game ID = %d, want %d", rec.Game.ID, gid)
		}
	})
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
