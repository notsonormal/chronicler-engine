package sqlite_test

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/sqlite"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func TestMigration18AddsHistoryCutsAndKeepsExistingGamesReadable(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	dbPath := filepath.Join(t.TempDir(), "v17.db")
	raw, err := sql.Open("sqlite", dbPath)
	storetest.WantOK(t, "open raw v17", err)
	raw.SetMaxOpenConns(1)
	for _, m := range sqlite.Migrations() {
		if m.Version <= 17 {
			if _, err := raw.ExecContext(ctx, m.SQL); err != nil {
				t.Fatalf("migration %d: %v", m.Version, err)
			}
		}
	}
	if _, err := raw.ExecContext(ctx, "PRAGMA user_version = 17"); err != nil {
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
		`INSERT INTO memory_entries(id,game_id,owning_message_id,owning_swipe_index,first_message_id,last_message_id,story_time,place,took_part,others,what_happened,position)
			VALUES(5,1,1,0,1,1,'Morning','Start','[]','[]','Opened.',0)`,
	)
	storetest.WantOK(t, "close raw v17", raw.Close())

	st, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: storetest.DefaultShipped()})
	storetest.WantOK(t, "OpenSQLite migrates v17 to v18", err)
	t.Cleanup(func() { _ = st.Close() })

	cuts, err := st.HistoryCuts(ctx, 1)
	storetest.WantOK(t, "HistoryCuts after migration", err)
	if len(cuts) != 0 {
		t.Fatalf("migrated HistoryCuts = %+v, want empty", cuts)
	}
	outline, err := st.StoryOutline(ctx, 1)
	storetest.WantOK(t, "StoryOutline after migration", err)
	if len(outline) != 1 || outline[0].ID != 1 || outline[0].State.CurrentRoomID != "start" {
		t.Fatalf("migrated StoryOutline = %+v", outline)
	}

	var msg2 ident.MessageID
	storetest.WantOK(t, "write history cut after migration 18", st.Update(ctx, 1, func(tx ports.GameTx) error {
		ids, e := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{
			Text:  "Next",
			State: storetest.SampleSwipeState("start"),
		}})
		if e != nil {
			return e
		}
		msg2 = ids[0]
		_, e = tx.SaveHistoryCuts(msg2, 0, []story.NewHistoryCutRecord{{
			FirstLeftMessageID:  1,
			LastLeftMessageID:   1,
			DroppedLoreIDs:      []ident.LoreKey{"vault"},
			DroppedCharacterIDs: []ident.CharacterID{"aria"},
		}})
		return e
	}))

	cuts, err = st.HistoryCuts(ctx, 1)
	storetest.WantOK(t, "HistoryCuts after save", err)
	if len(cuts) != 1 || cuts[0].OwningMessageID != msg2 || cuts[0].FirstLeftMessageID != 1 ||
		len(cuts[0].DroppedLoreIDs) != 1 || cuts[0].DroppedLoreIDs[0] != "vault" ||
		len(cuts[0].DroppedCharacterIDs) != 1 || cuts[0].DroppedCharacterIDs[0] != "aria" {
		t.Fatalf("saved HistoryCuts = %+v", cuts)
	}

	storetest.WantOK(t, "DeleteLast cascades history cut", st.Update(ctx, 1, func(tx ports.GameTx) error {
		return tx.DeleteLast()
	}))
	cuts, err = st.HistoryCuts(ctx, 1)
	storetest.WantOK(t, "HistoryCuts after DeleteLast", err)
	if len(cuts) != 0 {
		t.Fatalf("HistoryCuts after DeleteLast = %+v, want empty", cuts)
	}
}
