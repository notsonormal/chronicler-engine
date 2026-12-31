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

func TestMigration17AddsPlayerChangesAndCardChangeUndone(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	dbPath := filepath.Join(t.TempDir(), "v16.db")
	raw, err := sql.Open("sqlite", dbPath)
	storetest.WantOK(t, "open raw v16", err)
	raw.SetMaxOpenConns(1)
	for _, m := range sqlite.Migrations() {
		if m.Version <= 16 {
			if _, err := raw.ExecContext(ctx, m.SQL); err != nil {
				t.Fatalf("migration %d: %v", m.Version, err)
			}
		}
	}
	if _, err := raw.ExecContext(ctx, "PRAGMA user_version = 16"); err != nil {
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
		`INSERT INTO messages(id,game_id,kind,timestamp,active_swipe_index) VALUES(1,1,'opening_narration','2026-01-01T00:00:00.000000000Z',0)`,
		`INSERT INTO swipes(message_id,idx,text,start_premise,authored,has_event,event_repeat,event_trigger_key,event_name,event_direction,guide_direction,impersonate_direction,state)
			VALUES(1,0,'Old opening.','',1,0,0,'','','','','','{"current_room_id":"start","added_rooms":{},"characters_present":[],"encounters":{},"fired_triggers":[],"loaded_entries":{"characters":{},"lore":{}},"objectives":{}}')`,
		`INSERT INTO card_changes(id,game_id,owning_message_id,owning_swipe_index,origin,source_message_id,target_kind,target_id,target_name,field,partner_kind,partner_id,partner_name,replaced_text,new_text,created_at)
			VALUES(7,1,1,0,'memory_writer',1,'character','aria','Aria','scenario','','','','old','new','2026-01-01T00:00:01.000000000Z')`,
		`INSERT INTO card_changes(id,game_id,owning_message_id,owning_swipe_index,origin,source_message_id,target_kind,target_id,target_name,field,partner_kind,partner_id,partner_name,replaced_text,new_text,created_at)
			VALUES(8,1,NULL,NULL,'player',0,'persona','','P','secrets','','','','','legacy','2026-01-01T00:00:02.000000000Z')`,
	)
	storetest.WantOK(t, "close raw v16", raw.Close())

	st, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: storetest.DefaultShipped()})
	storetest.WantOK(t, "OpenSQLite migrates v16 to v17", err)
	t.Cleanup(func() { _ = st.Close() })

	ccs, err := st.CardChanges(ctx, 1)
	storetest.WantOK(t, "CardChanges after migration", err)
	if len(ccs) != 1 || ccs[0].ID != 7 || ccs[0].Undone || ccs[0].NewText != "new" {
		t.Fatalf("migrated CardChanges = %+v, want [ID=7 Undone=false]", ccs)
	}

	pcs, err := st.PlayerChanges(ctx, 1)
	storetest.WantOK(t, "PlayerChanges after migration", err)
	if len(pcs) != 0 {
		t.Fatalf("migrated PlayerChanges = %+v, want empty", pcs)
	}

	storetest.WantOK(t, "write after migration 17", st.Update(ctx, 1, func(tx ports.GameTx) error {
		if e := tx.SetCardChangeUndone(7, true); e != nil {
			return e
		}
		return tx.SavePlayerChanges(story.NewPlayerChange{
			TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldDescription,
			NewText: "edited", WorldText: "base",
		})
	}))
	ccs, _ = st.CardChanges(ctx, 1)
	if len(ccs) != 1 || !ccs[0].Undone {
		t.Fatalf("updated CardChanges = %+v, want Undone=true", ccs)
	}
	pcs, _ = st.PlayerChanges(ctx, 1)
	if len(pcs) != 1 || pcs[0].NewText != "edited" {
		t.Fatalf("saved PlayerChanges = %+v", pcs)
	}
}
