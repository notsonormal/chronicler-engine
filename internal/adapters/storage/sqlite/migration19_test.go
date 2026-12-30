package sqlite_test

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/sqlite"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
)

func TestMigration19AddsPromptPartsSwipeLinksAndEditedFlag(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	dbPath := filepath.Join(t.TempDir(), "v18.db")
	raw, err := sql.Open("sqlite", dbPath)
	memstore.WantOK(t, "open raw v18", err)
	raw.SetMaxOpenConns(1)
	for _, m := range sqlite.Migrations() {
		if m.Version <= 18 {
			if _, err := raw.ExecContext(ctx, m.SQL); err != nil {
				t.Fatalf("migration %d: %v", m.Version, err)
			}
		}
	}
	if _, err := raw.ExecContext(ctx, "PRAGMA user_version = 18"); err != nil {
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
		`INSERT INTO llm_messages(id,game_id,role,kind,connection_name,provider,model,called_at,duration_ms,raw_request,raw_response,parsed_text,error_text,unprompted_entries)
			VALUES(7,1,'narrator','narration','Main','Mock','m1','2026-01-01T00:00:00.000000000Z',10,CAST('{"messages":[]}' AS BLOB),CAST('{}' AS BLOB),'Old reply.','',NULL)`,
	)
	memstore.WantOK(t, "close raw v18", raw.Close())

	st, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: memstore.DefaultShipped()})
	memstore.WantOK(t, "OpenSQLite migrates v18 to v19", err)
	t.Cleanup(func() { _ = st.Close() })

	oldCall, err := st.LLMMessage(ctx, 7)
	memstore.WantOK(t, "read pre-migration LLMMessage", err)
	if oldCall.PromptParts != nil || oldCall.SingleUserMessage {
		t.Fatalf("pre-migration LLMMessage = %+v, want nil PromptParts and false SingleUserMessage", oldCall)
	}

	msgs, err := st.Story(ctx, 1)
	memstore.WantOK(t, "read pre-migration Story", err)
	if len(msgs) != 1 || msgs[0].Swipes[0].LLMMessageID != nil || msgs[0].Swipes[0].Edited {
		t.Fatalf("pre-migration Swipe = %+v, want nil LLMMessageID and Edited=false", msgs[0].Swipes[0])
	}

	gid := ident.GameID(1)
	call1ID, err := st.RecordCall(ctx, story.LLMMessage{
		GameID:            &gid,
		Role:              failure.Narrator,
		Kind:              story.CallNarration,
		Provider:          "Mock",
		Model:             "m1",
		RawRequest:        []byte(`{"messages":[{"role":"user","content":"hi"}]}`),
		PromptParts:       []story.PromptPartSpan{{Kind: "player_input", Name: "Player Input", MessageIndex: 0, Length: 2, Tokens: 1}},
		SingleUserMessage: true,
	})
	memstore.WantOK(t, "RecordCall after migration 19", err)

	draftCallID, err := st.RecordCall(ctx, story.LLMMessage{
		GameID:   &gid,
		Role:     failure.Narrator,
		Kind:     story.CallRewrite,
		Provider: "Mock",
		Model:    "m1",
	})
	memstore.WantOK(t, "RecordCall draft", err)

	var narrID ident.MessageID
	var draftID ident.DraftID
	memstore.WantOK(t, "save linked swipe and draft", st.Update(ctx, 1, func(tx ports.GameTx) error {
		ids, e := tx.SaveText(story.NewMessage{
			Kind: story.MessageNarration,
			Swipe: story.NewSwipe{
				Text:         "Generated.",
				LLMMessageID: &call1ID,
				State:        memstore.SampleSwipeState("start"),
			},
		})
		if e != nil {
			return e
		}
		narrID = ids[0]
		if e := tx.EditMessage(narrID, "Edited."); e != nil {
			return e
		}
		reqID, e := tx.AddChatRequest(narrID, "Shorter")
		if e != nil {
			return e
		}
		draftID, e = tx.StoreDraft(narrID, reqID, "Drafted.", &draftCallID)
		if e != nil {
			return e
		}
		_, e = tx.UseDraft(narrID, draftID)
		return e
	}))

	// Pruning call1ID must NOT cascade-delete or null swipes.llm_message_id.
	_, err = st.RecordCall(ctx, story.LLMMessage{GameID: &gid, Role: failure.Quantifier, Kind: story.CallQuantifier})
	memstore.WantOK(t, "RecordCall extra", err)
	pruned, err := st.PruneLLMMessages(ctx, 0)
	memstore.WantOK(t, "PruneLLMMessages(0)", err)
	if pruned == 0 {
		t.Fatal("expected PruneLLMMessages(0) to delete older calls")
	}

	msgs, err = st.Story(ctx, 1)
	memstore.WantOK(t, "Story after prune", err)
	sw0 := msgs[1].Swipes[0]
	sw1 := msgs[1].Swipes[1]
	if sw0.LLMMessageID == nil || *sw0.LLMMessageID != call1ID || !sw0.Edited {
		t.Fatalf("swipe 0 = %+v, want LLMMessageID=%d Edited=true", sw0, call1ID)
	}
	if sw1.LLMMessageID == nil || *sw1.LLMMessageID != draftCallID || sw1.Edited {
		t.Fatalf("swipe 1 (used draft) = %+v, want LLMMessageID=%d Edited=false", sw1, draftCallID)
	}
}
