package sqlite_test

import (
	"database/sql"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/sqlite"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func TestMigration21NormalizesCardOverlayIDsAndLegacySwipeStateDecodesCleanly(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	dbPath := filepath.Join(t.TempDir(), "v20.db")
	raw, err := sql.Open("sqlite", dbPath)
	storetest.WantOK(t, "open raw v20", err)
	raw.SetMaxOpenConns(1)
	for _, m := range sqlite.Migrations() {
		if m.Version <= 20 {
			if _, err := raw.ExecContext(ctx, m.SQL); err != nil {
				t.Fatalf("migration %d: %v", m.Version, err)
			}
		}
	}
	if _, err := raw.ExecContext(ctx, "PRAGMA user_version = 20"); err != nil {
		t.Fatal(err)
	}
	execAll(t, raw,
		`INSERT INTO worlds(world_key,name,description,default_room_image,default_scenario_id,
			narrator_mode,perspective,tense,options_always_on,map_json,scenarios,triggers,lorebook,objectives,story_frame,writing_style)
			VALUES('old_world','Old','','','','novel','third','past',0,'{"id":"m","name":"M","regions":[]}','[{"id":"s1","name":"S1","starting_room_id":"start","text":"Old opening.","characters":[]}]','[]','{"character_modes":[],"entries":[]}','[]','','')`,
		`INSERT INTO characters(world_key,id,name,description,personality,scenario,secrets,example_dialogue,inventory,relationships,profile_image,headshot_image)
			VALUES('old_world','aria','Aria Vale','','','','','','[]','[{"with":"Bram Stone","static":"Old friend"},{"with":"Leon Hart","static":"Knows Leon"}]','','')`,
		`INSERT INTO characters(world_key,id,name,description,personality,scenario,secrets,example_dialogue,inventory,relationships,profile_image,headshot_image)
			VALUES('old_world','bram','Bram Stone','','','','','','[]','[]','','')`,
		`INSERT INTO personas(persona_key,world_key,name,description,personality,scenario,secrets,example_dialogue,inventory,relationships,profile_image,headshot_image)
			VALUES('p1','old_world','Leon Hart','','','','','','[]','[{"with":"Aria Vale","static":"Trusts Aria"}]','','')`,
		`INSERT INTO games(id,world_key,persona_key,name,display_name,created_at,updated_at,
			narrator_mode,perspective,tense,preset_system,preset_quantifier,preset_objective_check,preset_impersonate,preset_options,options_always_on,allow_room_change,authors_note)
			VALUES(1,'old_world','p1','g1','Old Game','2026-01-01T00:00:00.000000000Z','2026-01-01T00:00:00.000000000Z','novel','third','past','sys','quant','obj','imp','opt',0,0,'')`,
		`INSERT INTO messages(id,game_id,kind,timestamp,active_swipe_index) VALUES(1,1,'opening_narration','2026-01-01T00:00:00.000000000Z',0)`,
		`INSERT INTO swipes(message_id,idx,text,start_premise,authored,has_event,event_repeat,event_trigger_key,event_name,event_direction,guide_direction,impersonate_direction,state)
			VALUES(1,0,'Old opening.','',1,0,0,'','','','','','{"current_room_id":"start","added_rooms":{},"characters_present":["aria"],"encounters":{"aria":{"times_met":2,"currently_meeting":true},"bram":{"times_met":1,"currently_meeting":false}},"fired_triggers":[],"loaded_entries":{"characters":{},"lore":{}},"objectives":{}}')`,
		// Display-name target_id on character card_change, plus display-name character partner.
		`INSERT INTO card_changes(id,game_id,owning_message_id,owning_swipe_index,origin,source_message_id,target_kind,target_id,target_name,field,partner_kind,partner_id,partner_name,replaced_text,new_text,undone,created_at)
			VALUES(1,1,1,0,'memory_writer',1,'character','Aria Vale','Aria Vale','relationship','character','Bram Stone','Bram Stone','old','new',0,'2026-01-01T00:00:01.000000000Z')`,
		// Non-empty persona target_id and character partner naming the persona display name.
		`INSERT INTO card_changes(id,game_id,owning_message_id,owning_swipe_index,origin,source_message_id,target_kind,target_id,target_name,field,partner_kind,partner_id,partner_name,replaced_text,new_text,undone,created_at)
			VALUES(2,1,1,0,'memory_writer',1,'persona','p1','Leon Hart','relationship','character','Leon Hart','Leon Hart','','self-skip',0,'2026-01-01T00:00:02.000000000Z')`,
		// Character card_change targeting persona by display name in character partner_id.
		`INSERT INTO card_changes(id,game_id,owning_message_id,owning_swipe_index,origin,source_message_id,target_kind,target_id,target_name,field,partner_kind,partner_id,partner_name,replaced_text,new_text,undone,created_at)
			VALUES(3,1,1,0,'memory_writer',1,'character','bram','Bram Stone','relationship','character','Leon Hart','Leon Hart','','trusts leon',0,'2026-01-01T00:00:03.000000000Z')`,
		// Relationship card_change missing partner_kind and partner_id, with partner_name only.
		`INSERT INTO card_changes(id,game_id,owning_message_id,owning_swipe_index,origin,source_message_id,target_kind,target_id,target_name,field,partner_kind,partner_id,partner_name,replaced_text,new_text,undone,created_at)
			VALUES(4,1,1,0,'memory_writer',1,'persona','p1','Leon Hart','relationship','','','Aria Vale','','met aria',0,'2026-01-01T00:00:04.000000000Z')`,
		// Relationship card_change targeting a deleted partner preserves a non-empty character ID without losing the Game.
		`INSERT INTO card_changes(id,game_id,owning_message_id,owning_swipe_index,origin,source_message_id,target_kind,target_id,target_name,field,partner_kind,partner_id,partner_name,replaced_text,new_text,undone,created_at)
			VALUES(5,1,1,0,'memory_writer',1,'character','aria','Aria Vale','relationship','character','Deleted NPC','Deleted NPC','','vanished',0,'2026-01-01T00:00:05.000000000Z')`,
		// PlayerChange rows with display names and one that collides with a newer normalized row.
		`INSERT INTO player_changes(id,game_id,target_kind,target_id,field,partner_kind,partner_id,use_world,new_text,world_text,created_at)
			VALUES(10,1,'character','Aria Vale','relationship','character','Bram Stone',0,'older display edit','Old friend','2026-01-01T00:00:01.000000000Z')`,
		`INSERT INTO player_changes(id,game_id,target_kind,target_id,field,partner_kind,partner_id,use_world,new_text,world_text,created_at)
			VALUES(11,1,'character','aria','relationship','character','bram',0,'newer typed edit','Old friend','2026-01-01T00:00:06.000000000Z')`,
		`INSERT INTO player_changes(id,game_id,target_kind,target_id,field,partner_kind,partner_id,use_world,new_text,world_text,created_at)
			VALUES(12,1,'character','Bram Stone','relationship','character','Leon Hart',0,'player leon edit','','2026-01-01T00:00:07.000000000Z')`,
	)
	storetest.WantOK(t, "close raw v20", raw.Close())

	st, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: storetest.DefaultShipped()})
	storetest.WantOK(t, "OpenSQLite migrates v20 to v21", err)
	t.Cleanup(func() { _ = st.Close() })

	// Legacy swipe JSON with "currently_meeting" decoded cleanly and kept TimesMet.
	msgs, err := st.Story(ctx, 1)
	storetest.WantOK(t, "Story after migration 21", err)
	if len(msgs) != 1 || !reflect.DeepEqual(msgs[0].Swipes[0].State.Encounters, map[ident.CharacterID]story.Encounter{
		"aria": {TimesMet: 2},
		"bram": {TimesMet: 1},
	}) {
		t.Fatalf("migrated Encounters = %+v", msgs[0].Swipes[0].State.Encounters)
	}

	// Stored Character and Persona relationships resolved display names to IDs / WithPersona.
	aria, err := st.Character(ctx, "old_world", "aria")
	storetest.WantOK(t, "Character aria", err)
	wantAriaRels := []world.Relationship{
		{With: "bram", Static: "Old friend"},
		{WithPersona: true, Static: "Knows Leon"},
	}
	if !reflect.DeepEqual(aria.Relationships, wantAriaRels) {
		t.Fatalf("aria.Relationships = %+v, want %+v", aria.Relationships, wantAriaRels)
	}
	p1, err := st.Persona(ctx, "p1")
	storetest.WantOK(t, "Persona p1", err)
	wantP1Rels := []world.Relationship{{With: "aria", Static: "Trusts Aria"}}
	if !reflect.DeepEqual(p1.Relationships, wantP1Rels) {
		t.Fatalf("p1.Relationships = %+v, want %+v", p1.Relationships, wantP1Rels)
	}

	// CardChanges normalized display-name IDs and dropped unrecoverable self-relationship row 2.
	ccs, err := st.CardChanges(ctx, 1)
	storetest.WantOK(t, "CardChanges after migration 21", err)
	if len(ccs) != 4 {
		t.Fatalf("migrated CardChanges len = %d, got %+v", len(ccs), ccs)
	}
	if ccs[0].ID != 1 || ccs[0].TargetID != "aria" || ccs[0].PartnerKind != story.CardCharacter || ccs[0].PartnerID != "bram" {
		t.Fatalf("ccs[0] = %+v", ccs[0])
	}
	if ccs[1].ID != 3 || ccs[1].TargetID != "bram" || ccs[1].PartnerKind != story.CardPersona || ccs[1].PartnerID != "" {
		t.Fatalf("ccs[1] = %+v", ccs[1])
	}
	if ccs[2].ID != 4 || ccs[2].TargetKind != story.CardPersona || ccs[2].TargetID != "" || ccs[2].PartnerKind != story.CardCharacter || ccs[2].PartnerID != "aria" {
		t.Fatalf("ccs[2] = %+v", ccs[2])
	}
	if ccs[3].ID != 5 || ccs[3].TargetID != "aria" || ccs[3].PartnerKind != story.CardCharacter || ccs[3].PartnerID != "Deleted NPC" {
		t.Fatalf("ccs[3] = %+v", ccs[3])
	}

	// PlayerChanges deduplicated against newer normalized row 11 and normalized row 12.
	pcs, err := st.PlayerChanges(ctx, 1)
	storetest.WantOK(t, "PlayerChanges after migration 21", err)
	if len(pcs) != 2 {
		t.Fatalf("migrated PlayerChanges = %+v", pcs)
	}
	if pcs[0].ID != 11 || pcs[0].TargetID != "aria" || pcs[0].PartnerID != "bram" || pcs[0].NewText != "newer typed edit" {
		t.Fatalf("pcs[0] = %+v", pcs[0])
	}
	if pcs[1].ID != 12 || pcs[1].TargetID != "bram" || pcs[1].PartnerKind != story.CardPersona || pcs[1].PartnerID != "" {
		t.Fatalf("pcs[1] = %+v", pcs[1])
	}
}

func TestMigration21PlayerChangesReplacesOlderTypedRowWithNewerDisplayNameRowWithoutUniqueConflict(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	dbPath := filepath.Join(t.TempDir(), "v20-unique.db")
	raw, err := sql.Open("sqlite", dbPath)
	storetest.WantOK(t, "open raw v20", err)
	raw.SetMaxOpenConns(1)
	for _, m := range sqlite.Migrations() {
		if m.Version <= 20 {
			if _, err := raw.ExecContext(ctx, m.SQL); err != nil {
				t.Fatalf("migration %d: %v", m.Version, err)
			}
		}
	}
	if _, err := raw.ExecContext(ctx, "PRAGMA user_version = 20"); err != nil {
		t.Fatal(err)
	}
	execAll(t, raw,
		`INSERT INTO worlds(world_key,name,description,default_room_image,default_scenario_id,
			narrator_mode,perspective,tense,options_always_on,map_json,scenarios,triggers,lorebook,objectives,story_frame,writing_style)
			VALUES('w','W','','','','novel','third','past',0,'{"id":"m","name":"M","regions":[]}','[{"id":"s1","name":"S1","starting_room_id":"start","text":"Opening.","characters":[]}]','[]','{"character_modes":[],"entries":[]}','[]','','')`,
		`INSERT INTO characters(world_key,id,name,description,personality,scenario,secrets,example_dialogue,inventory,relationships,profile_image,headshot_image)
			VALUES('w','aria','Aria Vale','','','','','','[]','[{"with":"  leon hart ","static":"Unique persona whitespace/case"},{"with":"Dup Persona","static":"Ambiguous persona"}]','','')`,
		`INSERT INTO characters(world_key,id,name,description,personality,scenario,secrets,example_dialogue,inventory,relationships,profile_image,headshot_image)
			VALUES('w','bram','Bram Stone','','','','','','[]','[]','','')`,
		`INSERT INTO personas(persona_key,world_key,name,description,personality,scenario,secrets,example_dialogue,inventory,relationships,profile_image,headshot_image)
			VALUES('p_unique','w','Leon Hart','','','','','','[]','[]','','')`,
		`INSERT INTO personas(persona_key,world_key,name,description,personality,scenario,secrets,example_dialogue,inventory,relationships,profile_image,headshot_image)
			VALUES('p_dup_1','w','Dup Persona','','','','','','[]','[]','','')`,
		`INSERT INTO personas(persona_key,world_key,name,description,personality,scenario,secrets,example_dialogue,inventory,relationships,profile_image,headshot_image)
			VALUES('p_dup_2','w',' dup persona ','','','','','','[]','[]','','')`,
		`INSERT INTO games(id,world_key,persona_key,name,display_name,created_at,updated_at,
			narrator_mode,perspective,tense,preset_system,preset_quantifier,preset_objective_check,preset_impersonate,preset_options,options_always_on,allow_room_change,authors_note)
			VALUES(1,'w','p_unique','g1','Game','2026-01-01T00:00:00.000000000Z','2026-01-01T00:00:00.000000000Z','novel','third','past','sys','quant','obj','imp','opt',0,0,'')`,
		// Older row already holds typed IDs; newer row holds display names for the exact same normalized slot.
		`INSERT INTO player_changes(id,game_id,target_kind,target_id,field,partner_kind,partner_id,use_world,new_text,world_text,created_at)
			VALUES(1,1,'character','aria','relationship','character','bram',0,'older typed edit','Static','2026-01-01T00:00:01.000000000Z')`,
		`INSERT INTO player_changes(id,game_id,target_kind,target_id,field,partner_kind,partner_id,use_world,new_text,world_text,created_at)
			VALUES(2,1,'character','Aria Vale','relationship','character','Bram Stone',0,'newer display edit','Static','2026-01-01T00:00:05.000000000Z')`,
	)
	storetest.WantOK(t, "close raw v20", raw.Close())

	st, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: storetest.DefaultShipped()})
	storetest.WantOK(t, "OpenSQLite migrates v20 to v21", err)
	t.Cleanup(func() { _ = st.Close() })

	pcs, err := st.PlayerChanges(ctx, 1)
	storetest.WantOK(t, "PlayerChanges after migration 21", err)
	if len(pcs) != 1 || pcs[0].ID != 2 || pcs[0].TargetID != "aria" || pcs[0].PartnerID != "bram" || pcs[0].NewText != "newer display edit" {
		t.Fatalf("migrated PlayerChanges = %+v", pcs)
	}

	aria, err := st.Character(ctx, "w", "aria")
	storetest.WantOK(t, "Character aria", err)
	wantAriaRels := []world.Relationship{
		{WithPersona: true, Static: "Unique persona whitespace/case"},
		{With: "Dup Persona", Static: "Ambiguous persona"},
	}
	if !reflect.DeepEqual(aria.Relationships, wantAriaRels) {
		t.Fatalf("aria.Relationships = %+v, want %+v", aria.Relationships, wantAriaRels)
	}
}

func TestMigration21AmbiguousCharacterNameMatchingPersonaIsNotCoercedToPersona(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	dbPath := filepath.Join(t.TempDir(), "v20-ambig-char-persona.db")
	raw, err := sql.Open("sqlite", dbPath)
	storetest.WantOK(t, "open raw v20", err)
	raw.SetMaxOpenConns(1)
	for _, m := range sqlite.Migrations() {
		if m.Version <= 20 {
			if _, err := raw.ExecContext(ctx, m.SQL); err != nil {
				t.Fatalf("migration %d: %v", m.Version, err)
			}
		}
	}
	if _, err := raw.ExecContext(ctx, "PRAGMA user_version = 20"); err != nil {
		t.Fatal(err)
	}
	execAll(t, raw,
		`INSERT INTO worlds(world_key,name,description,default_room_image,default_scenario_id,
			narrator_mode,perspective,tense,options_always_on,map_json,scenarios,triggers,lorebook,objectives,story_frame,writing_style)
			VALUES('w','W','','','','novel','third','past',0,'{"id":"m","name":"M","regions":[]}','[{"id":"s1","name":"S1","starting_room_id":"start","text":"Opening.","characters":[]}]','[]','{"character_modes":[],"entries":[]}','[]','','')`,
		`INSERT INTO characters(world_key,id,name,description,personality,scenario,secrets,example_dialogue,inventory,relationships,profile_image,headshot_image)
			VALUES('w','aria','Aria Vale','','','','','','[]','[{"with":"Morgan","static":"Knows one Morgan"},{"with":" morgan ","static":"Also ambiguous"}]','','')`,
		`INSERT INTO characters(world_key,id,name,description,personality,scenario,secrets,example_dialogue,inventory,relationships,profile_image,headshot_image)
			VALUES('w','morgan_a','Morgan','','','','','','[]','[]','','')`,
		`INSERT INTO characters(world_key,id,name,description,personality,scenario,secrets,example_dialogue,inventory,relationships,profile_image,headshot_image)
			VALUES('w','morgan_b',' morgan ','','','','','','[]','[]','','')`,
		`INSERT INTO personas(persona_key,world_key,name,description,personality,scenario,secrets,example_dialogue,inventory,relationships,profile_image,headshot_image)
			VALUES('p_morgan','w','Morgan','','','','','','[]','[]','','')`,
		`INSERT INTO games(id,world_key,persona_key,name,display_name,created_at,updated_at,
			narrator_mode,perspective,tense,preset_system,preset_quantifier,preset_objective_check,preset_impersonate,preset_options,options_always_on,allow_room_change,authors_note)
			VALUES(1,'w','p_morgan','g1','Game','2026-01-01T00:00:00.000000000Z','2026-01-01T00:00:00.000000000Z','novel','third','past','sys','quant','obj','imp','opt',0,0,'')`,
		`INSERT INTO messages(id,game_id,kind,timestamp,active_swipe_index) VALUES(1,1,'opening_narration','2026-01-01T00:00:00.000000000Z',0)`,
		`INSERT INTO swipes(message_id,idx,text,start_premise,authored,has_event,event_repeat,event_trigger_key,event_name,event_direction,guide_direction,impersonate_direction,state)
			VALUES(1,0,'Opening.','',1,0,0,'','','','','','{"current_room_id":"start","added_rooms":{},"characters_present":[],"encounters":{},"fired_triggers":[],"loaded_entries":{"characters":{},"lore":{}},"objectives":{}}')`,
		`INSERT INTO card_changes(id,game_id,owning_message_id,owning_swipe_index,origin,source_message_id,target_kind,target_id,target_name,field,partner_kind,partner_id,partner_name,replaced_text,new_text,undone,created_at)
			VALUES(1,1,1,0,'memory_writer',1,'character','aria','Aria Vale','relationship','character','Morgan','Morgan','','char partner',0,'2026-01-01T00:00:01.000000000Z')`,
		`INSERT INTO card_changes(id,game_id,owning_message_id,owning_swipe_index,origin,source_message_id,target_kind,target_id,target_name,field,partner_kind,partner_id,partner_name,replaced_text,new_text,undone,created_at)
			VALUES(2,1,1,0,'memory_writer',1,'character','aria','Aria Vale','relationship','','','Morgan','','empty partner kind',0,'2026-01-01T00:00:02.000000000Z')`,
		`INSERT INTO player_changes(id,game_id,target_kind,target_id,field,partner_kind,partner_id,use_world,new_text,world_text,created_at)
			VALUES(1,1,'character','aria','relationship','character','Morgan',0,'player ambiguous edit','','2026-01-01T00:00:03.000000000Z')`,
	)
	storetest.WantOK(t, "close raw v20", raw.Close())

	st, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: storetest.DefaultShipped()})
	storetest.WantOK(t, "OpenSQLite migrates v20 to v21", err)
	t.Cleanup(func() { _ = st.Close() })

	aria, err := st.Character(ctx, "w", "aria")
	storetest.WantOK(t, "Character aria", err)
	wantAriaRels := []world.Relationship{
		{With: "Morgan", WithPersona: false, Static: "Knows one Morgan"},
		{With: " morgan ", WithPersona: false, Static: "Also ambiguous"},
	}
	if !reflect.DeepEqual(aria.Relationships, wantAriaRels) {
		t.Fatalf("aria.Relationships = %+v, want %+v", aria.Relationships, wantAriaRels)
	}

	ccs, err := st.CardChanges(ctx, 1)
	storetest.WantOK(t, "CardChanges", err)
	if len(ccs) != 2 {
		t.Fatalf("CardChanges len = %d, got %+v", len(ccs), ccs)
	}
	for i, cc := range ccs {
		if cc.PartnerKind != story.CardCharacter || cc.PartnerID != "Morgan" {
			t.Fatalf("ccs[%d] = %+v, want PartnerKind=character PartnerID=Morgan", i, cc)
		}
	}

	pcs, err := st.PlayerChanges(ctx, 1)
	storetest.WantOK(t, "PlayerChanges", err)
	if len(pcs) != 1 || pcs[0].PartnerKind != story.CardCharacter || pcs[0].PartnerID != "Morgan" {
		t.Fatalf("PlayerChanges = %+v, want PartnerKind=character PartnerID=Morgan", pcs)
	}
}
