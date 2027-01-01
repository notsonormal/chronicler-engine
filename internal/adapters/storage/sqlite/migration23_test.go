package sqlite_test

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/sqlite"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func TestMigration23AddsWorldSystemPresetDefaultingEmptyAndPersists(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	dbPath := filepath.Join(t.TempDir(), "v22.db")
	raw, err := sql.Open("sqlite", dbPath)
	storetest.WantOK(t, "open raw v22", err)
	raw.SetMaxOpenConns(1)
	for _, m := range sqlite.Migrations() {
		if m.Version <= 22 {
			if _, err := raw.ExecContext(ctx, m.SQL); err != nil {
				t.Fatalf("migration %d: %v", m.Version, err)
			}
		}
	}
	if _, err := raw.ExecContext(ctx, "PRAGMA user_version = 22"); err != nil {
		t.Fatal(err)
	}
	execAll(t, raw,
		`INSERT INTO worlds(world_key,name,description,default_room_image,default_scenario_id,
			narrator_mode,perspective,tense,options_always_on,map_json,scenarios,triggers,lorebook,objectives,story_frame,writing_style)
			VALUES('old_world','Old','','','','novel','third','past',0,'{"id":"m","name":"M","regions":[]}','[{"id":"s1","name":"S1","starting_room_id":"start","text":"Old opening.","characters":[]}]','[]','{"character_modes":[],"entries":[]}','[]','','')`,
	)
	storetest.WantOK(t, "close raw v22", raw.Close())

	st, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: storetest.DefaultShipped()})
	storetest.WantOK(t, "OpenSQLite migrates v22 to v23", err)
	t.Cleanup(func() { _ = st.Close() })

	rawCheck, err := sql.Open("sqlite", dbPath)
	storetest.WantOK(t, "open migrated raw", err)
	defer func() { _ = rawCheck.Close() }()
	var systemPreset string
	if err := rawCheck.QueryRowContext(ctx, "SELECT system_preset FROM worlds WHERE world_key = 'old_world'").Scan(&systemPreset); err != nil {
		t.Fatalf("read migrated system_preset: %v", err)
	}
	if systemPreset != "" {
		t.Fatalf("migrated system_preset = %q, want empty", systemPreset)
	}
	w, err := st.World(ctx, "old_world")
	storetest.WantOK(t, "World after migration", err)
	if w.SystemPreset != "" {
		t.Fatalf("migrated World SystemPreset = %q, want empty", w.SystemPreset)
	}
	storetest.WantOK(t, "UpdateWorld SystemPreset", st.UpdateWorld(ctx, "old_world", func(w *world.World) error {
		w.SystemPreset = "sys-default"
		return nil
	}))
	if err := rawCheck.QueryRowContext(ctx, "SELECT system_preset FROM worlds WHERE world_key = 'old_world'").Scan(&systemPreset); err != nil {
		t.Fatal(err)
	}
	if systemPreset != "sys-default" {
		t.Fatalf("saved system_preset = %q, want sys-default", systemPreset)
	}
	w, err = st.World(ctx, "old_world")
	storetest.WantOK(t, "World after save", err)
	if w.SystemPreset != "sys-default" {
		t.Fatalf("saved World SystemPreset = %q, want sys-default", w.SystemPreset)
	}
}
