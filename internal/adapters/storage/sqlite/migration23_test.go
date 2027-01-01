package sqlite_test

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/sqlite"
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func TestMigration23GivesAStoredWorldAnEmptyHistory(t *testing.T) {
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
	execAll(t, raw,
		"PRAGMA user_version = 22",
		`INSERT INTO worlds(world_key,name,description,default_room_image,default_scenario_id,
			narrator_mode,perspective,tense,options_always_on,map_json,scenarios,triggers,lorebook,objectives,story_frame,writing_style)
			VALUES('old_world','Old','Before','','','novel','third','past',0,'{"id":"m","name":"M","regions":[]}','[]','[]','{"character_modes":[],"entries":[]}','[]','','')`,
	)
	storetest.WantOK(t, "close raw v22", raw.Close())

	st, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: storetest.DefaultShipped()})
	storetest.WantOK(t, "OpenSQLite migrates v22", err)
	t.Cleanup(func() { _ = st.Close() })
	worlds := catalogue.NewWorlds(st, storetest.NewClock(storetest.BaseTime()))

	marks, err := worlds.Versions(ctx, "old_world")
	storetest.WantOK(t, "Versions", err)
	if len(marks) != 0 {
		t.Fatalf("versions after migration = %v", marks)
	}
	_, _, err = worlds.Undo(ctx, "old_world")
	storetest.WantErr(t, "Undo before the first edit", err, errtext.ErrInvalidInput)

	meta, err := st.World(ctx, "old_world")
	storetest.WantOK(t, "World", err)
	changed := meta.WorldMeta.Clone()
	changed.Description = "After"
	storetest.WantOK(t, "Update", worlds.Update(ctx, "old_world", changed))
	first, err := worlds.Version(ctx, "old_world", 1)
	storetest.WantOK(t, "Version 1", err)
	if first.World.Description != "Before" {
		t.Fatalf("version 1 description = %q", first.World.Description)
	}
	_, _, err = worlds.Undo(ctx, "old_world")
	storetest.WantOK(t, "Undo", err)
}
