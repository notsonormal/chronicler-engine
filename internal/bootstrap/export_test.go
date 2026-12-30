package bootstrap_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/sqlite"
	"github.com/notsonormal/chronicler-engine/internal/application/export"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/bootstrap"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const testSecretKey = "sk-secret-test-key"

func TestExportCreatesNoFolderOrDatabase(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	dbPath := filepath.Join(root, "missing", "nested", "nope.db")
	if _, err := bootstrap.Export(context.Background(), bootstrap.ExportConfig{DataDirs: []string{"../../data"}, DBPath: dbPath, List: true}); err == nil {
		t.Fatal("want an error for a missing database")
	}
	if _, err := os.Stat(filepath.Join(root, "missing")); !os.IsNotExist(err) {
		t.Fatalf("export created the database folder: %v", err)
	}
}

func seedExportDB(t *testing.T, dbPath, dataDir string) (ident.GameID, ident.GameID) {
	t.Helper()
	ctx := context.Background()
	shipped, err := datafiles.LoadShipped(os.DirFS(dataDir))
	if err != nil {
		t.Fatalf("LoadShipped: %v", err)
	}
	st, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: shipped})
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer func() {
		if err := st.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
	}()

	set, err := st.Settings(ctx)
	if err != nil {
		t.Fatalf("Settings: %v", err)
	}
	set.Connections[0].APIKey = testSecretKey
	if err := st.SaveSettings(ctx, set); err != nil {
		t.Fatalf("SaveSettings: %v", err)
	}

	w := shipped.Worlds[0]
	personaKey := ident.PersonaKey("")
	for _, p := range shipped.Personas {
		if p.FitsWorld(w.Key) {
			personaKey = p.Key
			break
		}
	}
	if personaKey == "" {
		t.Fatalf("no persona fits world %q", w.Key)
	}
	bundle, _ := set.PresetsOf(world.ModeNovel)
	gs := story.GameSettings{
		NarratorMode:    world.ModeNovel,
		Perspective:     world.PerspectiveThird,
		Tense:           world.TensePast,
		Presets:         bundle,
		OptionsAlwaysOn: true,
		AllowRoomChange: true,
		AuthorsNote:     "Keep it crisp.",
	}

	g1, err := st.CreateGame(ctx, story.NewGame{
		WorldKey: w.Key, PersonaKey: personaKey, Name: "export-one", DisplayName: "Export One", Settings: gs,
	})
	if err != nil {
		t.Fatalf("CreateGame g1: %v", err)
	}
	g2, err := st.CreateGame(ctx, story.NewGame{
		WorldKey: w.Key, PersonaKey: personaKey, Name: "export-two", DisplayName: "Export Two", Settings: gs,
	})
	if err != nil {
		t.Fatalf("CreateGame g2: %v", err)
	}

	if err := st.Update(ctx, g1, func(tx ports.GameTx) error {
		state := story.SwipeState{
			CurrentRoomID:     "start",
			AddedRooms:        map[ident.RoomID]story.AddedRoom{"added_loft": {ID: "added_loft", Name: "Loft", Joins: "start", Direction: "up"}},
			CharactersPresent: []ident.CharacterID{},
			Encounters:        map[ident.CharacterID]story.Encounter{},
			FiredTriggers:     []ident.TriggerKey{},
			LoadedEntries: story.LoadedEntries{
				Characters: map[ident.CharacterID]ident.MessageID{},
				Lore:       map[ident.LoreKey]ident.MessageID{},
			},
		}
		ids, e := tx.SaveText(
			story.NewMessage{Kind: story.MessageTypedInput, Swipe: story.NewSwipe{Text: "open door", State: state}},
			story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "draft 1", State: state}},
		)
		if e != nil {
			return e
		}
		if _, e = tx.AddSwipe(ids[1], story.NewSwipe{Text: "draft 2", State: state}); e != nil {
			return e
		}
		if _, e = tx.SaveMemoryEntries(ids[1], 1, []story.NewMemoryEntry{{
			FirstMessageID: ids[0], LastMessageID: ids[1], StoryTime: "Dusk", Place: "Door",
			TookPart: []string{"Hero"}, Others: []string{}, WhatHappened: "Opened the door.", Position: 0,
		}}); e != nil {
			return e
		}
		ccIDs, e := tx.SaveCardChanges(ids[1], 1, []story.NewCardChange{{
			TargetKind: story.CardPersona, TargetID: string(personaKey), Field: story.FieldSecrets, NewText: "saw the key",
		}})
		if e != nil {
			return e
		}
		if e = tx.SetCardChangeUndone(ccIDs[0], true); e != nil {
			return e
		}
		return tx.SavePlayerChanges(story.NewPlayerChange{
			TargetKind: story.CardPersona, Field: story.FieldDescription, NewText: "door opener", WorldText: "orig",
		})
	}); err != nil {
		t.Fatalf("Update g1: %v", err)
	}

	reqJSON := []byte(`{"messages":[{"role":"user","content":"<LatestMessage>open door</LatestMessage>"}]}`)
	respJSON := []byte(`{"choices":[{"finish_reason":"stop"}],"usage":{"prompt_tokens":10,"completion_tokens":5}}`)
	if _, err := st.RecordCall(ctx, story.LLMMessage{
		GameID: &g1, Role: failure.Narrator, Kind: story.CallNarration,
		ConnectionName: set.Connections[0].Name, Provider: set.Connections[0].Provider, Model: set.Connections[0].Model,
		RawRequest: reqJSON, RawResponse: respJSON, ParsedText: "draft 2",
	}); err != nil {
		t.Fatalf("RecordCall: %v", err)
	}
	return g1, g2
}

func TestExportAndListGames(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dataDir := "../../data"
	dbPath := filepath.Join(t.TempDir(), "export.db")
	g1, g2 := seedExportDB(t, dbPath, dataDir)

	_ = os.Remove(dbPath + ".lock")
	_ = os.Remove(dbPath + "-wal")
	_ = os.Remove(dbPath + "-shm")
	if err := os.Chmod(dbPath, 0o444); err != nil {
		t.Fatalf("chmod 0444: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(dbPath, 0o644) })
	beforeStat, err := os.Stat(dbPath)
	if err != nil {
		t.Fatalf("stat before: %v", err)
	}
	beforeBytes, err := os.ReadFile(dbPath)
	if err != nil {
		t.Fatalf("read before: %v", err)
	}

	listRaw, err := bootstrap.Export(ctx, bootstrap.ExportConfig{DataDirs: []string{dataDir}, DBPath: dbPath, List: true})
	if err != nil {
		t.Fatalf("Export list: %v", err)
	}
	var list bootstrap.GameList
	if err := json.Unmarshal(listRaw, &list); err != nil {
		t.Fatalf("unmarshal GameList: %v", err)
	}
	if list.ActiveGameID == nil || *list.ActiveGameID != g2 {
		t.Fatalf("ActiveGameID = %v, want %d", list.ActiveGameID, g2)
	}
	if len(list.GameIDs) != 2 || list.GameIDs[0] != g1 || list.GameIDs[1] != g2 {
		t.Fatalf("GameIDs = %v, want [%d %d]", list.GameIDs, g1, g2)
	}

	raw, err := bootstrap.Export(ctx, bootstrap.ExportConfig{DataDirs: []string{dataDir}, DBPath: dbPath, Game: g1.String()})
	if err != nil {
		t.Fatalf("Export g1: %v", err)
	}
	if bytes.Contains(raw, []byte(testSecretKey)) || bytes.Contains(raw, []byte(`"api_key"`)) {
		t.Fatalf("export leaked API key: %s", raw)
	}
	if !bytes.Contains(raw, []byte("<LatestMessage>open door</LatestMessage>")) {
		t.Fatalf("expected unescaped HTML angle brackets in export JSON: %s", raw)
	}
	var exp export.GameExport
	if err := json.Unmarshal(raw, &exp); err != nil {
		t.Fatalf("unmarshal GameExport: %v", err)
	}
	if exp.SchemaVersion != export.SchemaVersion {
		t.Fatalf("SchemaVersion = %d, want %d", exp.SchemaVersion, export.SchemaVersion)
	}
	if !exp.Game.Settings.AllowRoomChange {
		t.Fatalf("exported AllowRoomChange = false, want true")
	}
	if exp.Game.ID != g1 || exp.World.WorldKey == "" || exp.World.Persona.Name == "" || len(exp.Settings.Connections) == 0 {
		t.Fatalf("incomplete export header: game=%+v world=%q persona=%q conns=%d", exp.Game.ID, exp.World.WorldKey, exp.World.Persona.Name, len(exp.Settings.Connections))
	}
	if len(exp.Story) != 3 || len(exp.Story[2].Swipes) != 2 || !exp.Story[2].Swipes[1].Active {
		t.Fatalf("unexpected story/swipes: %+v", exp.Story)
	}
	if room := exp.Story[2].Swipes[1].SwipeState.AddedRooms["added_loft"]; room.Joins != "start" || room.Direction != "up" {
		t.Fatalf("exported added Room = %+v, want it to join start in the direction up", room)
	}
	if len(exp.Story[2].Swipes[1].MemoryEntries) != 1 || len(exp.Story[2].Swipes[1].CardChanges) != 1 {
		t.Fatalf("missing swipe memory/cards: %+v", exp.Story[2].Swipes[1])
	}
	if len(exp.CardChanges) != 1 || !exp.CardChanges[0].Undone || len(exp.PlayerChanges) != 1 || len(exp.LLMMessages) != 1 {
		t.Fatalf("card_changes=%+v player_changes=%+v llm_messages=%d, want 1 undone, 1 player, and 1 llm", exp.CardChanges, exp.PlayerChanges, len(exp.LLMMessages))
	}

	activeRaw, err := bootstrap.Export(ctx, bootstrap.ExportConfig{DataDirs: []string{dataDir}, DBPath: dbPath, Game: "active"})
	if err != nil {
		t.Fatalf("Export active: %v", err)
	}
	var activeExp export.GameExport
	if err := json.Unmarshal(activeRaw, &activeExp); err != nil {
		t.Fatalf("unmarshal active GameExport: %v", err)
	}
	if activeExp.Game.ID != g2 {
		t.Fatalf("active export Game.ID = %d, want %d", activeExp.Game.ID, g2)
	}

	if _, err := bootstrap.Export(ctx, bootstrap.ExportConfig{DataDirs: []string{dataDir}, DBPath: dbPath, Game: "999"}); err == nil {
		t.Fatal("expected error for unknown Game ID")
	}
	missingDB := filepath.Join(t.TempDir(), "nope.db")
	if _, err := bootstrap.Export(ctx, bootstrap.ExportConfig{DataDirs: []string{dataDir}, DBPath: missingDB, Game: "1"}); err == nil {
		t.Fatal("expected error for missing DB")
	}
	if _, err := os.Stat(missingDB); !os.IsNotExist(err) {
		t.Fatalf("missing DB file was created: err=%v", err)
	}

	afterStat, err := os.Stat(dbPath)
	if err != nil {
		t.Fatalf("stat after: %v", err)
	}
	afterBytes, err := os.ReadFile(dbPath)
	if err != nil {
		t.Fatalf("read after: %v", err)
	}
	if !afterStat.ModTime().Equal(beforeStat.ModTime()) || !bytes.Equal(beforeBytes, afterBytes) {
		t.Fatalf("DB modified by export: before=%v after=%v", beforeStat.ModTime(), afterStat.ModTime())
	}
}
