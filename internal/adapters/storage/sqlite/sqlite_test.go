package sqlite_test

import (
	"context"
	"database/sql"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/sqlite"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/gate"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storesuite"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func reopenMemory(store ports.Store, opts ports.Options) (ports.Store, error) {
	st, ok := store.(*memstore.Store)
	if !ok {
		return nil, fmt.Errorf("not a memory store: %T", store)
	}
	snap, _ := st.Snapshot()
	return memstore.OpenFromSnapshot(memstore.Config{Options: opts}, snap)
}

func testDesign() storetest.Design {
	return storetest.Design{
		OpenSQLite: func(ctx context.Context, path string, opts ports.Options) (ports.Store, error) {
			return sqlite.OpenSQLite(ctx, path, opts)
		},
		OpenMemory:   memstore.Open,
		Migrations:   sqlite.Migrations,
		ReopenMemory: reopenMemory,
	}
}

func TestContract(t *testing.T) {
	t.Parallel()
	storesuite.Run(t, testDesign())
}

func TestRapid(t *testing.T) {
	t.Parallel()
	gate.FullRapid(t)
	storesuite.Rapid(t, testDesign())
}

func TestSQLiteTargetedFixes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("invalid_defaults_brand_new_leaves_no_files", func(t *testing.T) {
		dir := t.TempDir()
		dbPath := filepath.Join(dir, "fresh.db")
		badShipped := storetest.DefaultShipped()
		badShipped.DefaultSettings.Slots.Narration = "missing"
		st, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: badShipped})
		if st != nil {
			_ = st.Close()
			t.Fatal("expected OpenSQLite to fail with invalid DefaultSettings")
		}
		storetest.WantErr(t, "invalid DefaultSettings", err, errtext.ErrInvalidInput)
		for _, suffix := range []string{"", ".lock", "-wal", "-shm"} {
			if _, statErr := os.Stat(dbPath + suffix); !os.IsNotExist(statErr) {
				t.Fatalf("expected %s not to exist, stat err=%v", dbPath+suffix, statErr)
			}
		}
	})

	t.Run("first_match_default_scenario_id", func(t *testing.T) {
		shipped := storetest.DefaultShipped()
		w := shipped.Worlds[0]
		w.Key = "dup-scn"
		w.DefaultScenarioID = "same"
		w.Scenarios = []world.Scenario{
			{ID: "same", Name: "First", Text: "first"},
			{ID: "other", Name: "Middle", Text: "middle"},
			{ID: "same", Name: "Second", Text: "second"},
		}
		shipped.Worlds = append(shipped.Worlds, w)
		st, err := sqlite.OpenSQLite(ctx, filepath.Join(t.TempDir(), "dup.db"), ports.Options{Shipped: shipped})
		storetest.WantOK(t, "OpenSQLite", err)
		t.Cleanup(func() { _ = st.Close() })

		gid, err := st.CreateGame(ctx, story.NewGame{
			WorldKey: "dup-scn", PersonaKey: "traveler-free", Name: "g1", DisplayName: "G1", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame", err)
		story, err := st.Story(ctx, gid)
		storetest.WantOK(t, "Story", err)
		if story[0].ActiveSwipeIndex != 0 {
			t.Fatalf("ActiveSwipeIndex = %d, want 0 (first match)", story[0].ActiveSwipeIndex)
		}
	})

	t.Run("card_change_and_message_kind_constraints", func(t *testing.T) {
		dbPath := filepath.Join(t.TempDir(), "checks.db")
		st, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: storetest.DefaultShipped()})
		storetest.WantOK(t, "OpenSQLite", err)
		t.Cleanup(func() { _ = st.Close() })

		gid, err := st.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g1", DisplayName: "G1", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame", err)
		msgs, err := st.Story(ctx, gid)
		storetest.WantOK(t, "Story", err)
		msgID := msgs[0].ID

		badChanges := []story.NewCardChange{
			{Origin: "bogus", TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRole},
			{TargetKind: "bogus", Field: story.FieldRole},
			{TargetKind: story.CardCharacter, TargetID: "", Field: story.FieldRole},
			{TargetKind: story.CardCharacter, TargetID: "aria", Field: "bogus"},
			{TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRelationship, PartnerKind: "bogus"},
			{TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRelationship, PartnerKind: story.CardCharacter, PartnerID: ""},
			{TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRelationship, PartnerKind: story.CardCharacter, PartnerID: "aria"},
			{TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRole, PartnerKind: story.CardPersona},
		}
		for _, bc := range badChanges {
			storetest.WantErr(t, "bad SaveCardChanges", st.Update(ctx, gid, func(tx ports.GameTx) error {
				_, e := tx.SaveCardChanges(msgID, 0, []story.NewCardChange{bc})
				return e
			}), errtext.ErrInvalidInput)
		}
		badPlayers := []story.NewPlayerChange{
			{TargetKind: "bogus", Field: story.FieldDescription},
			{TargetKind: story.CardCharacter, TargetID: "", Field: story.FieldDescription},
			{TargetKind: story.CardCharacter, TargetID: "a", Field: story.FieldRole},
			{TargetKind: story.CardCharacter, TargetID: "a", Field: story.FieldRelationship, PartnerKind: "bogus"},
			{TargetKind: story.CardPersona, Field: story.FieldSecrets, UseWorld: true, NewText: "x"},
		}
		for _, bp := range badPlayers {
			storetest.WantErr(t, "bad SavePlayerChanges", st.Update(ctx, gid, func(tx ports.GameTx) error {
				return tx.SavePlayerChanges(bp)
			}), errtext.ErrInvalidInput)
		}

		raw, err := sql.Open("sqlite", dbPath)
		storetest.WantOK(t, "open raw sqlite", err)
		t.Cleanup(func() { _ = raw.Close() })

		if _, err := raw.ExecContext(ctx, `INSERT INTO card_changes(game_id,owning_message_id,owning_swipe_index,origin,source_message_id,target_kind,target_id,target_name,field,partner_kind,partner_id,partner_name,replaced_text,new_text,undone,created_at)
VALUES(?, ?, 0, 'bad', 0, 'character', 'a', '', 'role', '', '', '', '', '', 0, '2026-01-01T00:00:00.000000000Z')`, gid, msgID); err == nil {
			t.Fatal("expected SQLite CHECK to reject invalid card_changes.origin")
		}
		if _, err := raw.ExecContext(ctx, `INSERT INTO card_changes(game_id,owning_message_id,owning_swipe_index,origin,source_message_id,target_kind,target_id,target_name,field,partner_kind,partner_id,partner_name,replaced_text,new_text,undone,created_at)
VALUES(?, ?, 0, 'memory_writer', 0, 'character', '', '', 'role', '', '', '', '', '', 0, '2026-01-01T00:00:00.000000000Z')`, gid, msgID); err == nil {
			t.Fatal("expected SQLite CHECK to reject empty target_id on character card_change")
		}
		if _, err := raw.ExecContext(ctx, `INSERT INTO card_changes(game_id,owning_message_id,owning_swipe_index,origin,source_message_id,target_kind,target_id,target_name,field,partner_kind,partner_id,partner_name,replaced_text,new_text,undone,created_at)
VALUES(?, ?, 0, 'memory_writer', 0, 'character', 'a', '', 'relationship', 'character', 'a', '', '', '', 0, '2026-01-01T00:00:00.000000000Z')`, gid, msgID); err == nil {
			t.Fatal("expected SQLite CHECK to reject self-relationship card_change")
		}
		if _, err := raw.ExecContext(ctx, `INSERT INTO player_changes(game_id,target_kind,target_id,field,partner_kind,partner_id,use_world,new_text,world_text,created_at)
VALUES(?, 'character', 'a', 'role', '', '', 0, '', '', '2026-01-01T00:00:00.000000000Z')`, gid); err == nil {
			t.Fatal("expected SQLite CHECK to reject invalid player_changes.field")
		}
		if _, err := raw.ExecContext(ctx, `INSERT INTO messages(game_id,kind,timestamp,active_swipe_index) VALUES(?, 'bogus', '2026-01-01T00:00:00.000000000Z', 0)`, gid); err == nil {
			t.Fatal("expected SQLite CHECK to reject invalid messages.kind")
		}
	})

	t.Run("non_nil_collections_and_opening_dock_nil", func(t *testing.T) {
		dbPath := filepath.Join(t.TempDir(), "norm.db")
		st, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: storetest.DefaultShipped()})
		storetest.WantOK(t, "OpenSQLite", err)
		t.Cleanup(func() { _ = st.Close() })

		storetest.WantOK(t, "CreateWorld empty", storetest.CreateWorld(ctx, st, world.WorldMeta{Key: "empty", Name: "Empty"}))
		w, err := st.World(ctx, "empty")
		storetest.WantOK(t, "World empty", err)
		if w.Scenarios == nil || w.Map.Regions == nil ||
			w.Triggers == nil || w.Lorebook.CharacterModes == nil || w.Lorebook.Entries == nil || w.Objectives == nil {
			t.Fatalf("empty World has nil collection: %#v", w)
		}

		storetest.WantOK(t, "SaveCharacter empty", storetest.SaveCharacter(ctx, st, world.Character{WorldKey: "empty", ID: "c1"}))
		ch, err := st.Character(ctx, "empty", "c1")
		storetest.WantOK(t, "Character empty", err)
		if ch.Inventory == nil || ch.Relationships == nil {
			t.Fatalf("empty Character has nil collection: %#v", ch)
		}

		gid, err := st.CreateGame(ctx, story.NewGame{
			WorldKey: "empty", PersonaKey: "traveler-free", Name: "g-norm", DisplayName: "Norm", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame", err)
		d, err := st.Dock(ctx, gid)
		storetest.WantOK(t, "opening Dock", err)
		if d.Offered != nil {
			t.Fatalf("opening Dock.Offered = %#v, want nil", d.Offered)
		}
		storetest.WantOK(t, "SetDock empty slice", st.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.SetDock(story.Dock{Offered: []string{}})
		}))
		d, err = st.Dock(ctx, gid)
		storetest.WantOK(t, "saved empty Dock", err)
		if d.Offered == nil || len(d.Offered) != 0 {
			t.Fatalf("saved empty Dock.Offered = %#v, want non-nil empty slice", d.Offered)
		}

		raw, err := sql.Open("sqlite", dbPath)
		storetest.WantOK(t, "open raw sqlite", err)
		t.Cleanup(func() { _ = raw.Close() })
		_, err = raw.ExecContext(ctx, "DELETE FROM active_game")
		storetest.WantOK(t, "delete active_game", err)
		page, err := st.ListSavedGames(ctx, nil, 1, 10)
		storetest.WantOK(t, "ListSavedGames no active game", err)
		if page.Total != 1 || len(page.Items) != 1 || page.Items[0].ID != gid {
			t.Fatalf("ListSavedGames without active game = %+v, want [%d]", page, gid)
		}
	})

	t.Run("uncheckpointed_wal_too_new_refused_read_only", func(t *testing.T) {
		dbPath := filepath.Join(t.TempDir(), "wal-too-new.db")
		writer, err := sql.Open("sqlite", dbPath)
		storetest.WantOK(t, "open wal writer", err)
		writer.SetMaxOpenConns(1)
		t.Cleanup(func() { _ = writer.Close() })
		var mode string
		storetest.WantOK(t, "enable wal", writer.QueryRowContext(ctx, "PRAGMA journal_mode=wal").Scan(&mode))
		_, err = writer.ExecContext(ctx, "PRAGMA wal_autocheckpoint=0; CREATE TABLE t(x INTEGER); INSERT INTO t VALUES(1); PRAGMA user_version=1;")
		storetest.WantOK(t, "seed v1", err)
		storetest.WantOK(t, "checkpoint v1", func() error { _, e := writer.ExecContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE)"); return e }())

		reader, err := sql.Open("sqlite", dbPath)
		storetest.WantOK(t, "open wal reader", err)
		reader.SetMaxOpenConns(1)
		t.Cleanup(func() { _ = reader.Close() })
		rtx, err := reader.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
		storetest.WantOK(t, "begin reader tx", err)
		defer func() { _ = rtx.Rollback() }()
		var x int
		storetest.WantOK(t, "pin snapshot", rtx.QueryRowContext(ctx, "SELECT x FROM t").Scan(&x))

		_, err = writer.ExecContext(ctx, "PRAGMA user_version=999")
		storetest.WantOK(t, "bump user_version in wal", err)
		storetest.WantOK(t, "close writer", writer.Close())

		walInfo, err := os.Stat(dbPath + "-wal")
		storetest.WantOK(t, "stat wal", err)
		if walInfo.Size() == 0 {
			t.Fatal("expected non-empty -wal file")
		}
		hdr, err := os.ReadFile(dbPath)
		storetest.WantOK(t, "read db header", err)
		if got := binary.BigEndian.Uint32(hdr[60:64]); got != 1 {
			t.Fatalf("expected main db header user_version=1, got %d", got)
		}
		dbBefore, err := os.Stat(dbPath)
		storetest.WantOK(t, "stat db before", err)

		st, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: storetest.DefaultShipped()})
		if st != nil {
			_ = st.Close()
			t.Fatal("expected OpenSQLite to refuse too-new WAL database")
		}
		storetest.WantErr(t, "OpenSQLite too-new WAL", err, ports.ErrSchemaTooNew)

		dbAfter, err := os.Stat(dbPath)
		storetest.WantOK(t, "stat db after", err)
		walAfter, err := os.Stat(dbPath + "-wal")
		storetest.WantOK(t, "stat wal after", err)
		if dbAfter.Size() != dbBefore.Size() || !dbAfter.ModTime().Equal(dbBefore.ModTime()) {
			t.Fatalf("main db changed: before=(%d,%v) after=(%d,%v)", dbBefore.Size(), dbBefore.ModTime(), dbAfter.Size(), dbAfter.ModTime())
		}
		if walAfter.Size() != walInfo.Size() || !walAfter.ModTime().Equal(walInfo.ModTime()) {
			t.Fatalf("-wal changed: before=(%d,%v) after=(%d,%v)", walInfo.Size(), walInfo.ModTime(), walAfter.Size(), walAfter.ModTime())
		}
	})
}

func TestLoadShippedOpensBothStores(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	shipped, err := datafiles.LoadShipped(os.DirFS("../../../../data"))
	storetest.WantOK(t, "LoadShipped", err)

	sqlStore, err := sqlite.OpenSQLite(ctx, filepath.Join(t.TempDir(), "shipped.db"), ports.Options{Shipped: shipped})
	storetest.WantOK(t, "OpenSQLite", err)
	t.Cleanup(func() { _ = sqlStore.Close() })

	memStore, err := memstore.Open(ports.Options{Shipped: shipped})
	storetest.WantOK(t, "memstore.Open", err)
	t.Cleanup(func() { _ = memStore.Close() })

	for name, st := range map[string]ports.Store{"sqlite": sqlStore, "memstore": memStore} {
		worlds, err := st.Worlds(ctx)
		storetest.WantOK(t, name+" Worlds", err)
		if len(worlds) != len(shipped.Worlds) {
			t.Fatalf("%s Worlds = %d, want %d", name, len(worlds), len(shipped.Worlds))
		}
		presets, err := st.Presets(ctx)
		storetest.WantOK(t, name+" Presets", err)
		if len(presets) != len(shipped.Presets) {
			t.Fatalf("%s Presets = %d, want %d", name, len(presets), len(shipped.Presets))
		}
		personas, err := st.Personas(ctx)
		storetest.WantOK(t, name+" Personas", err)
		if len(personas) != len(shipped.Personas) {
			t.Fatalf("%s Personas = %d, want %d", name, len(personas), len(shipped.Personas))
		}
	}
}

func TestAGameThatNamesDeletedPresetsIsReadAndReset(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "legacy.db")
	st, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: storetest.DefaultShipped()})
	storetest.WantOK(t, "OpenSQLite", err)
	t.Cleanup(func() { _ = st.Close() })

	gs := storetest.SampleGameSettings()
	gid, err := st.CreateGame(ctx, story.NewGame{
		WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-legacy", DisplayName: "Legacy Run", Settings: gs,
	})
	storetest.WantOK(t, "CreateGame", err)

	raw, err := sql.Open("sqlite", dbPath)
	storetest.WantOK(t, "open raw sqlite", err)
	t.Cleanup(func() { _ = raw.Close() })
	_, err = raw.ExecContext(ctx, "UPDATE games SET preset_system='deleted_preset', preset_impersonate='deleted_imp' WHERE id=?", gid)
	storetest.WantOK(t, "inject dangling preset ids", err)

	rec, err := st.GameRecords(ctx, gid)
	storetest.WantOK(t, "GameRecords", err)
	if len(rec.Presets) != 3 || rec.Presets[0].Type != preset.Quantifier || rec.Presets[1].Type != preset.ObjectiveCheck ||
		rec.Presets[2].Type != preset.Options {
		t.Fatalf("Presets = %+v, want the three that still exist", rec.Presets)
	}

	newID, err := st.ResetGame(ctx, gid, "g-legacy-reset")
	storetest.WantOK(t, "ResetGame", err)
	resetGame, err := st.Game(ctx, newID)
	storetest.WantOK(t, "Game after Reset", err)
	if resetGame.Settings.Presets.System != "deleted_preset" || resetGame.Settings.Presets.Impersonate != "deleted_imp" {
		t.Fatalf("reset lost legacy presets: %+v", resetGame.Settings.Presets)
	}
}

func TestMigration12AddsSwipeStartPremiseAndPersistsWorldAndSwipe(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "v11.db")
	raw, err := sql.Open("sqlite", dbPath)
	storetest.WantOK(t, "open raw v11", err)
	raw.SetMaxOpenConns(1)
	for _, m := range sqlite.Migrations() {
		if m.Version <= 11 {
			if _, err := raw.ExecContext(ctx, m.SQL); err != nil {
				t.Fatalf("migration %d: %v", m.Version, err)
			}
		}
	}
	if _, err := raw.ExecContext(ctx, "PRAGMA user_version = 11"); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.ExecContext(ctx, `INSERT INTO worlds(world_key,name,description,global_rules,default_room_image,default_scenario_id,
		narrator_mode,perspective,tense,options_always_on,map_json,scenarios,triggers,lorebook,objectives,story_frame,writing_style)
		VALUES('old_world','Old','','[]','','','novel','third','past',0,'{"id":"m","name":"M","regions":[]}','[{"id":"s1","name":"S1","starting_room_id":"start","text":"Old opening.","characters":[]}]','[]','{"character_modes":[],"entries":[]}','[]','','')`); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.ExecContext(ctx, `INSERT INTO personas(persona_key,world_key,name,description,personality,scenario,secrets,example_dialogue,inventory,relationships,profile_image,headshot_image)
		VALUES('p1','old_world','P','','','','','','[]','[]','','')`); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.ExecContext(ctx, `INSERT INTO games(id,world_key,persona_key,name,display_name,created_at,updated_at,
		narrator_mode,perspective,tense,preset_system,preset_quantifier,preset_objective_check,preset_impersonate,preset_options,options_always_on,authors_note)
		VALUES(1,'old_world','p1','g1','Old Game','2026-01-01T00:00:00.000000000Z','2026-01-01T00:00:00.000000000Z','novel','third','past','sys','quant','obj','imp','opt',0,'')`); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.ExecContext(ctx, `INSERT INTO messages(id,game_id,kind,timestamp,active_swipe_index) VALUES(1,1,'opening_narration','2026-01-01T00:00:00.000000000Z',0)`); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.ExecContext(ctx, `INSERT INTO swipes(message_id,idx,text,authored,has_event,event_repeat,event_trigger_key,event_name,event_direction,guide_direction,impersonate_direction,state)
		VALUES(1,0,'Old opening.',1,0,0,'','','','','','{"current_room_id":"start","added_rooms":{},"characters_present":[],"encounters":{},"fired_triggers":[],"loaded_entries":{"characters":{},"lore":{}},"objectives":{}}')`); err != nil {
		t.Fatal(err)
	}
	storetest.WantOK(t, "close raw v11", raw.Close())

	st, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: storetest.DefaultShipped()})
	storetest.WantOK(t, "OpenSQLite migrates v11 to v12", err)
	t.Cleanup(func() { _ = st.Close() })

	oldMsgs, err := st.Story(ctx, 1)
	storetest.WantOK(t, "Story old migrated game", err)
	if oldMsgs[0].Swipes[0].StartPremise != "" {
		t.Fatalf("migrated swipe StartPremise = %q, want empty", oldMsgs[0].Swipes[0].StartPremise)
	}

	wMeta := world.WorldMeta{
		Key: "prem_world", Name: "Premise World",
		NarratorMode: world.ModeNovel, Perspective: world.PerspectiveSecond, Tense: world.TensePast,
		Map: world.Map{ID: "m", Name: "M", Regions: []world.Region{{ID: "r", Name: "R", Rooms: []world.Room{{ID: "start", Name: "Start"}}}}},
		Scenarios: []world.Scenario{{
			ID: "s1", Name: "S1", StartingRoomID: "start", Text: "Opening for {{user}}.",
			StartPremise: "{{user}} arrived alone.", Characters: []ident.CharacterID{},
		}},
	}
	storetest.WantOK(t, "CreateWorld", storetest.CreateWorld(ctx, st, wMeta))
	storetest.WantOK(t, "SavePersona", storetest.SavePersona(ctx, st, world.Persona{Key: "p_prem", WorldKey: "prem_world", CardSheet: world.CardSheet{Name: "Julian"}}))

	gid, err := st.CreateGame(ctx, story.NewGame{
		WorldKey: "prem_world", PersonaKey: "p_prem", Name: "g-prem", DisplayName: "Prem", Settings: storetest.SampleGameSettings(),
	})
	storetest.WantOK(t, "CreateGame", err)

	gotW, err := st.World(ctx, "prem_world")
	storetest.WantOK(t, "World", err)
	if gotW.Scenarios[0].StartPremise != "{{user}} arrived alone." {
		t.Fatalf("World Scenario StartPremise = %q", gotW.Scenarios[0].StartPremise)
	}
	gotMsgs, err := st.Story(ctx, gid)
	storetest.WantOK(t, "Story new game", err)
	if gotMsgs[0].Swipes[0].StartPremise != "Julian arrived alone." {
		t.Fatalf("Swipe StartPremise = %q, want rendered premise", gotMsgs[0].Swipes[0].StartPremise)
	}
}

func TestMigration14AddsAllowRoomChangeDefaultingOff(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "v13.db")
	raw, err := sql.Open("sqlite", dbPath)
	storetest.WantOK(t, "open raw v13", err)
	raw.SetMaxOpenConns(1)
	for _, m := range sqlite.Migrations() {
		if m.Version <= 13 {
			if _, err := raw.ExecContext(ctx, m.SQL); err != nil {
				t.Fatalf("migration %d: %v", m.Version, err)
			}
		}
	}
	if _, err := raw.ExecContext(ctx, "PRAGMA user_version = 13"); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.ExecContext(ctx, `INSERT INTO worlds(world_key,name,description,default_room_image,default_scenario_id,
		narrator_mode,perspective,tense,options_always_on,map_json,scenarios,triggers,lorebook,objectives,story_frame,writing_style)
		VALUES('old_world','Old','','','','novel','third','past',0,'{"id":"m","name":"M","regions":[]}','[{"id":"s1","name":"S1","starting_room_id":"start","text":"Old opening.","characters":[]}]','[]','{"character_modes":[],"entries":[]}','[]','','')`); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.ExecContext(ctx, `INSERT INTO personas(persona_key,world_key,name,description,personality,scenario,secrets,example_dialogue,inventory,relationships,profile_image,headshot_image)
		VALUES('p1','old_world','P','','','','','','[]','[]','','')`); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.ExecContext(ctx, `INSERT INTO games(id,world_key,persona_key,name,display_name,created_at,updated_at,
		narrator_mode,perspective,tense,preset_system,preset_quantifier,preset_objective_check,preset_impersonate,preset_options,options_always_on,authors_note)
		VALUES(1,'old_world','p1','g1','Old Game','2026-01-01T00:00:00.000000000Z','2026-01-01T00:00:00.000000000Z','novel','third','past','sys','quant','obj','imp','opt',0,'')`); err != nil {
		t.Fatal(err)
	}
	storetest.WantOK(t, "close raw v13", raw.Close())

	st, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: storetest.DefaultShipped()})
	storetest.WantOK(t, "OpenSQLite migrates v13 to v14", err)
	t.Cleanup(func() { _ = st.Close() })

	rawCheck, err := sql.Open("sqlite", dbPath)
	storetest.WantOK(t, "open migrated raw", err)
	defer func() { _ = rawCheck.Close() }()
	var stored int
	if err := rawCheck.QueryRowContext(ctx, "SELECT allow_room_change FROM games WHERE id = 1").Scan(&stored); err != nil {
		t.Fatalf("read migrated allow_room_change: %v", err)
	}
	if stored != 0 {
		t.Fatalf("migrated allow_room_change = %d, want 0", stored)
	}

	g, err := st.Game(ctx, 1)
	storetest.WantOK(t, "Game after migration", err)
	if g.Settings.AllowRoomChange {
		t.Fatal("migrated Game has AllowRoomChange on")
	}
	g.Settings.AllowRoomChange = true
	storetest.WantOK(t, "UpdateGameSettings on", st.Update(ctx, 1, func(tx ports.GameTx) error {
		return tx.UpdateGameSettings(g.DisplayName, g.Settings)
	}))
	if err := rawCheck.QueryRowContext(ctx, "SELECT allow_room_change FROM games WHERE id = 1").Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored != 1 {
		t.Fatalf("saved allow_room_change = %d, want 1", stored)
	}
	g, err = st.Game(ctx, 1)
	storetest.WantOK(t, "Game after save", err)
	if !g.Settings.AllowRoomChange {
		t.Fatal("saved Game lost AllowRoomChange")
	}
}
