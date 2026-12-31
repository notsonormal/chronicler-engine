package sqlite_test

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/sqlite"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func TestMigration22AddsNudgesAndEventsDefaultingNormal(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	dbPath := filepath.Join(t.TempDir(), "v21.db")
	raw, err := sql.Open("sqlite", dbPath)
	storetest.WantOK(t, "open raw v21", err)
	raw.SetMaxOpenConns(1)
	for _, m := range sqlite.Migrations() {
		if m.Version <= 21 {
			if _, err := raw.ExecContext(ctx, m.SQL); err != nil {
				t.Fatalf("migration %d: %v", m.Version, err)
			}
		}
	}
	if _, err := raw.ExecContext(ctx, "PRAGMA user_version = 21"); err != nil {
		t.Fatal(err)
	}
	execAll(t, raw,
		`INSERT INTO worlds(world_key,name,description,default_room_image,default_scenario_id,
			narrator_mode,perspective,tense,options_always_on,map_json,scenarios,triggers,lorebook,objectives,story_frame,writing_style)
			VALUES('old_world','Old','','','','novel','third','past',0,'{"id":"m","name":"M","regions":[]}','[{"id":"s1","name":"S1","starting_room_id":"start","text":"Old opening.","characters":[]}]','[]','{"character_modes":[],"entries":[]}','[]','','')`,
		`INSERT INTO personas(persona_key,world_key,name,description,personality,scenario,secrets,example_dialogue,inventory,relationships,profile_image,headshot_image)
			VALUES('p1','old_world','P','','','','','','[]','[]','','')`,
		`INSERT INTO games(id,world_key,persona_key,name,display_name,created_at,updated_at,
			narrator_mode,perspective,tense,preset_system,preset_quantifier,preset_objective_check,preset_impersonate,preset_options,options_always_on,allow_room_change,authors_note)
			VALUES(1,'old_world','p1','g1','Old Game','2026-01-01T00:00:00.000000000Z','2026-01-01T00:00:00.000000000Z','novel','third','past','sys','quant','obj','imp','opt',0,0,'')`,
	)
	storetest.WantOK(t, "close raw v21", raw.Close())

	st, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: storetest.DefaultShipped()})
	storetest.WantOK(t, "OpenSQLite migrates v21 to v22", err)
	t.Cleanup(func() { _ = st.Close() })

	rawCheck, err := sql.Open("sqlite", dbPath)
	storetest.WantOK(t, "open migrated raw", err)
	defer func() { _ = rawCheck.Close() }()
	var nudgesCol, eventsCol string
	if err := rawCheck.QueryRowContext(ctx, "SELECT nudges, events FROM games WHERE id = 1").Scan(&nudgesCol, &eventsCol); err != nil {
		t.Fatalf("read migrated nudges/events: %v", err)
	}
	if nudgesCol != "normal" || eventsCol != "normal" {
		t.Fatalf("migrated (nudges, events) = (%q, %q), want (normal, normal)", nudgesCol, eventsCol)
	}

	g, err := st.Game(ctx, 1)
	storetest.WantOK(t, "Game after migration", err)
	if g.Settings.Nudges != story.NudgesNormal || g.Settings.Events != story.EventsNormal {
		t.Fatalf("migrated Game settings = %+v, want normal/normal", g.Settings)
	}
	g.Settings.Nudges = story.NudgesOff
	g.Settings.Events = story.EventsManual
	storetest.WantOK(t, "UpdateGameSettings off/manual", st.Update(ctx, 1, func(tx ports.GameTx) error {
		return tx.UpdateGameSettings(g.DisplayName, g.Settings)
	}))
	if err := rawCheck.QueryRowContext(ctx, "SELECT nudges, events FROM games WHERE id = 1").Scan(&nudgesCol, &eventsCol); err != nil {
		t.Fatal(err)
	}
	if nudgesCol != "off" || eventsCol != "manual" {
		t.Fatalf("saved (nudges, events) = (%q, %q), want (off, manual)", nudgesCol, eventsCol)
	}
	g, err = st.Game(ctx, 1)
	storetest.WantOK(t, "Game after save", err)
	if g.Settings.Nudges != story.NudgesOff || g.Settings.Events != story.EventsManual {
		t.Fatalf("saved Game lost Nudges/Events: %+v", g.Settings)
	}
}
