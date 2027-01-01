package sqlite_test

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/sqlite"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func TestMigration24GivesEditedShippedWorldItsSystemPresetAndPersists(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	dbPath := filepath.Join(t.TempDir(), "v23.db")
	raw, err := sql.Open("sqlite", dbPath)
	storetest.WantOK(t, "open raw v23", err)
	raw.SetMaxOpenConns(1)
	for _, m := range sqlite.Migrations() {
		if m.Version <= 23 {
			if _, err := raw.ExecContext(ctx, m.SQL); err != nil {
				t.Fatalf("migration %d: %v", m.Version, err)
			}
		}
	}
	if _, err := raw.ExecContext(ctx, "PRAGMA user_version = 23"); err != nil {
		t.Fatal(err)
	}
	shippedWorld := func(key ident.WorldKey, mode world.NarratorMode, systemPreset ident.PresetID) world.World {
		return world.World{WorldMeta: world.WorldMeta{
			Key: key, Name: string(key), NarratorMode: mode, SystemPreset: systemPreset,
			Map: world.Map{ID: "m", Name: "M"},
		}}
	}
	shipped := ports.Shipped{
		Worlds: []world.World{
			shippedWorld("edited_shipped", world.ModeNovel, "system_if_plain"),
			shippedWorld("mode_changed_shipped", world.ModeNovel, "system_if_plain"),
		},
	}
	execAll(t, raw,
		`INSERT INTO worlds(world_key,name,description,default_room_image,default_scenario_id,
			narrator_mode,perspective,tense,options_always_on,map_json,scenarios,triggers,lorebook,objectives,story_frame,writing_style)
			VALUES('edited_shipped','Edited','','','','novel','third','past',0,'{"id":"m","name":"M","regions":[]}','[]','[]','{"character_modes":[],"entries":[]}','[]','','')`,
		`INSERT INTO worlds(world_key,name,description,default_room_image,default_scenario_id,
			narrator_mode,perspective,tense,options_always_on,map_json,scenarios,triggers,lorebook,objectives,story_frame,writing_style)
			VALUES('mode_changed_shipped','Mode Changed','','','','interactive_fiction','second','present',0,'{"id":"m","name":"M","regions":[]}','[]','[]','{"character_modes":[],"entries":[]}','[]','','')`,
		`INSERT INTO worlds(world_key,name,description,default_room_image,default_scenario_id,
			narrator_mode,perspective,tense,options_always_on,map_json,scenarios,triggers,lorebook,objectives,story_frame,writing_style)
			VALUES('custom_world','Custom','','','','novel','third','past',0,'{"id":"m","name":"M","regions":[]}','[]','[]','{"character_modes":[],"entries":[]}','[]','','')`,
		`INSERT INTO world_history(world_key,list,id,at,patch,images) VALUES
			('edited_shipped','undo',1,'','{"details":{"name":"Before","narrator_mode":"novel"}}',''),
			('edited_shipped','undo',2,'','{"details":{"name":"Before","narrator_mode":"interactive_fiction"}}',''),
			('edited_shipped','undo',3,'','{"map":{"id":"m"}}','')`,
	)
	storetest.WantOK(t, "close raw v23", raw.Close())

	st, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: shipped})
	storetest.WantOK(t, "OpenSQLite migrates v23 to v24", err)
	t.Cleanup(func() { _ = st.Close() })

	rawCheck, err := sql.Open("sqlite", dbPath)
	storetest.WantOK(t, "open migrated raw", err)
	defer func() { _ = rawCheck.Close() }()
	for key, want := range map[string]string{
		"edited_shipped":       "system_if_plain",
		"mode_changed_shipped": "",
		"custom_world":         "",
	} {
		var got string
		if err := rawCheck.QueryRowContext(ctx, "SELECT system_preset FROM worlds WHERE world_key = ?", key).Scan(&got); err != nil {
			t.Fatalf("read migrated system_preset for %s: %v", key, err)
		}
		if got != want {
			t.Errorf("migrated system_preset for %s = %q, want %q", key, got, want)
		}
	}
	for id, want := range map[int]string{
		1: `{"details":{"name":"Before","narrator_mode":"novel","system_preset":"system_if_plain"}}`,
		2: `{"details":{"name":"Before","narrator_mode":"interactive_fiction"}}`,
		3: `{"map":{"id":"m"}}`,
	} {
		var got string
		if err := rawCheck.QueryRowContext(ctx, "SELECT patch FROM world_history WHERE id = ?", id).Scan(&got); err != nil {
			t.Fatalf("read migrated history step %d: %v", id, err)
		}
		if got != want {
			t.Errorf("migrated history step %d = %s, want %s", id, got, want)
		}
	}
	storetest.WantOK(t, "UpdateWorld SystemPreset", st.UpdateWorld(ctx, "custom_world", func(c *world.Contents) error {
		c.World.SystemPreset = "sys-default"
		return nil
	}))
	var systemPreset string
	if err := rawCheck.QueryRowContext(ctx, "SELECT system_preset FROM worlds WHERE world_key = 'custom_world'").Scan(&systemPreset); err != nil {
		t.Fatal(err)
	}
	if systemPreset != "sys-default" {
		t.Fatalf("saved system_preset = %q, want sys-default", systemPreset)
	}
	w, err := st.World(ctx, "custom_world")
	storetest.WantOK(t, "World after save", err)
	if w.SystemPreset != "sys-default" {
		t.Fatalf("saved World SystemPreset = %q, want sys-default", w.SystemPreset)
	}
}
