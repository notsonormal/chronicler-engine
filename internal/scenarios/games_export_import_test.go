package scenarios_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
	"github.com/notsonormal/chronicler-engine/internal/testkit/testimages"
)

func buildGameImportRequest(t *testing.T, filename string, content []byte, includeFile bool) *http.Request {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	if includeFile {
		part, err := mw.CreateFormFile("game_file", filename)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(content); err != nil {
			t.Fatal(err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/games/import", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	return req
}

func seedRichGameForExport(t *testing.T, a *harness.App, worldKey ident.WorldKey, personaKey ident.PersonaKey) ident.GameID {
	t.Helper()
	ctx := context.Background()

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for k, v := range map[string]string{
		"id":          "hero_ally",
		"name":        "Hero Ally",
		"colour":      "#ff9ecb",
		"description": "Role: Loyal companion. Appearance: Tall.",
	} {
		if err := mw.WriteField(k, v); err != nil {
			t.Fatal(err)
		}
	}
	fw, err := mw.CreateFormFile("headshot_upload", "ally.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write(testPNGBytes); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	charReq := httptest.NewRequest("POST", "/worlds/"+string(worldKey)+"/characters", &body)
	charReq.Header.Set("Content-Type", mw.FormDataContentType())
	if rec := a.Do(charReq); rec.Code != http.StatusOK {
		t.Fatalf("create character with upload: %d %s", rec.Code, rec.Body)
	}

	if err := a.Store.SavePreset(ctx, preset.Preset{
		ID:            "custom_sys_export",
		Name:          "Custom Export System",
		Type:          preset.System,
		Role:          "Custom narrator role for {{user}}.",
		Instructions:  "Follow {{story_frame}} carefully.",
		AllowedModes:  []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction},
		SpeakerMarkup: true,
	}); err != nil {
		t.Fatal(err)
	}

	gid, err := a.Games.Create(ctx, games.CreateRequest{
		WorldKey:    worldKey,
		PersonaKey:  personaKey,
		DisplayName: "Long Rich Game",
		Settings: &story.GameSettings{
			NarratorMode: world.ModeInteractiveFiction,
			Perspective:  world.PerspectiveSecond,
			Tense:        world.TensePresent,
			Presets: settings.ModePresetBundle{
				System:         "custom_sys_export",
				Quantifier:     "quantifier_default",
				ObjectiveCheck: "objective_check_default",
				Impersonate:    "impersonate_default",
				Options:        "options_default",
			},
			OptionsAlwaysOn: true,
			AllowRoomChange: true,
			AuthorsNote:     "Remember the brass lantern for {{user}}.",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	a.Game = gid

	a.Model.Queue("narration", mock.Reply{Text: "First scene by the gate."})
	a.Run("walk to gate")

	a.Model.Queue("narration", mock.Reply{Text: "Second scene in the courtyard."})
	a.Run("enter courtyard")

	rows := a.Rows()
	lastID := rows[len(rows)-1].ID

	if rec := a.Post("/swipe/new", url.Values{"message": {fmt.Sprint(lastID)}}); rec.Code != http.StatusOK {
		t.Fatalf("retry: %d %s", rec.Code, rec.Body)
	}
	a.Done()

	if rec := a.Post("/history/"+fmt.Sprint(rows[1].ID), url.Values{"text": {"walk slowly to the gate"}}); rec.Code != http.StatusOK {
		t.Fatalf("edit: %d %s", rec.Code, rec.Body)
	}

	if err := a.Store.Update(ctx, gid, func(tx ports.GameTx) error {
		curMsgs, err := tx.Story()
		if err != nil {
			return err
		}
		last := curMsgs[len(curMsgs)-1]
		st := last.Swipes[last.ActiveSwipeIndex].State
		if len(st.FiredTriggers) == 0 {
			st.FiredTriggers = append(st.FiredTriggers, "t_gate")
		}
		if err := tx.SaveSwipeState(last.ID, st); err != nil {
			return err
		}
		reqID, err := tx.AddChatRequest(last.ID, "make it tense")
		if err != nil {
			return err
		}
		if _, err := tx.StoreDraft(last.ID, reqID, "A tense draft.", nil); err != nil {
			return err
		}
		if _, err := tx.SaveMemoryEntries(last.ID, last.ActiveSwipeIndex, []story.NewMemoryEntry{{
			FirstMessageID: curMsgs[0].ID,
			LastMessageID:  curMsgs[1].ID,
			StoryTime:      "Dusk",
			Place:          "Start",
			TookPart:       []string{"Hero Ally"},
			Others:         []string{},
			WhatHappened:   "Arrived at the gate at dusk.",
			Position:       0,
		}}); err != nil {
			return err
		}
		ccIDs, err := tx.SaveCardChanges(last.ID, last.ActiveSwipeIndex, []story.NewCardChange{
			{
				Origin:          story.OriginMemoryWriter,
				SourceMessageID: curMsgs[1].ID,
				TargetKind:      story.CardCharacter,
				TargetID:        "hero_ally",
				TargetName:      "Hero Ally",
				Field:           story.FieldRole,
				ReplacedText:    "Loyal companion.",
				NewText:         "Sworn shield.",
			},
			{
				Origin:          story.OriginMemoryWriter,
				SourceMessageID: curMsgs[1].ID,
				TargetKind:      story.CardCharacter,
				TargetID:        "hero_ally",
				TargetName:      "Hero Ally",
				Field:           story.FieldSecrets,
				ReplacedText:    "",
				NewText:         "Undone secret.",
			},
		})
		if err != nil {
			return err
		}
		if err := tx.SetCardChangeUndone(ccIDs[1], true); err != nil {
			return err
		}
		if _, err := tx.SaveHistoryCuts(last.ID, last.ActiveSwipeIndex, []story.NewHistoryCutRecord{{
			FirstLeftMessageID:  curMsgs[0].ID,
			LastLeftMessageID:   curMsgs[1].ID,
			DroppedLoreIDs:      []ident.LoreKey{"l1"},
			DroppedCharacterIDs: []ident.CharacterID{"hero_ally"},
		}}); err != nil {
			return err
		}
		if err := tx.SavePlayerChanges(story.NewPlayerChange{
			TargetKind: story.CardPersona,
			Field:      story.FieldSecrets,
			NewText:    "Carries a hidden silver key.",
		}); err != nil {
			return err
		}
		return tx.SetDock(story.Dock{Offered: []string{"Inspect the lock", "Call out"}})
	}); err != nil {
		t.Fatal(err)
	}
	return gid
}

// [docs/specs/games.md] SCENARIO: 61
func TestGameExportReturnsZipWithNoSecretsOrLLMMessages(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	w := seedWorld("export_world", "Export World", world.ModeInteractiveFiction, world.PerspectiveSecond)
	w.Triggers = []world.Trigger{{
		Key:       "t_gate",
		RoomID:    "start",
		Narration: &world.TriggerNarration{Name: "Bell", Direction: "Bell rings."},
	}}
	w.Lorebook = world.Lorebook{
		Entries: []world.LoreEntry{{Key: "l1", Name: "Gate", Text: "Iron gate.", Mode: world.LoadAlwaysOn}},
	}
	w.Objectives = []world.Objective{{Key: "o1", Direction: "Open gate.", DoneWhen: "Gate opened."}}

	const secretAPIKey = "test-credential-sentinel-value"
	const secretPrompt = "SECRET_LLM_PROMPT_SENTINEL"
	const secretReply = "SECRET_LLM_REPLY_SENTINEL"

	a := appWithSingleWorld(t, w, func(s *ports.Shipped) {
		s.Personas = []world.Persona{
			{Key: "free_hero", WorldKey: "", CardSheet: world.CardSheet{Name: "Free Hero"}},
		}
		s.Presets[0].AllowedModes = append(s.Presets[0].AllowedModes, world.ModeInteractiveFiction)
		s.DefaultSettings.ModeDefaults[world.ModeInteractiveFiction] = s.DefaultSettings.ModeDefaults[world.ModeNovel]
		s.DefaultSettings.Connections[0].APIKey = secretAPIKey
	})

	gid := seedRichGameForExport(t, a, "export_world", "free_hero")
	if _, err := a.Store.RecordCall(ctx, story.LLMMessage{
		GameID:         &gid,
		Role:           failure.Narrator,
		Kind:           story.CallNarration,
		ConnectionName: "c1",
		Provider:       "Mock",
		Model:          "m",
		RawRequest:     []byte(`{"secret":"` + secretPrompt + `"}`),
		RawResponse:    []byte(`{"reply":"` + secretReply + `"}`),
		ParsedText:     secretReply,
		Error:          secretPrompt,
	}); err != nil {
		t.Fatal(err)
	}

	rec := a.Get(fmt.Sprintf("/games/%d/export", gid))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /games/%d/export = %d: %s", gid, rec.Code, rec.Body)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/zip" {
		t.Fatalf("Content-Type = %q, want application/zip", ct)
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, ".zip") {
		t.Fatalf("Content-Disposition = %q", cd)
	}

	rawZip := rec.Body.Bytes()
	for _, needle := range []string{secretAPIKey, secretPrompt, secretReply} {
		if bytes.Contains(rawZip, []byte(needle)) {
			t.Fatalf("raw exported zip bytes contain secret %q", needle)
		}
	}

	entries := zipEntriesMap(t, rawZip)
	for _, required := range []string{
		"format.json",
		"game.json",
		"presets.json",
		"worlds/export_world/world.json",
		"worlds/export_world/map.json",
		"worlds/export_world/triggers.json",
		"worlds/export_world/lorebook.json",
		"worlds/export_world/objectives.json",
		"characters/export_world/hero_ally.json",
		"personas/free_hero.json",
	} {
		if _, ok := entries[required]; !ok {
			t.Errorf("exported zip missing %q", required)
		}
	}
	for name, content := range entries {
		if name == "settings.json" || name == "llm_messages.json" {
			t.Errorf("exported zip must not contain %q", name)
		}
		for _, needle := range []string{secretAPIKey, secretPrompt, secretReply} {
			if bytes.Contains(content, []byte(needle)) {
				t.Errorf("unpacked zip entry %q contains secret %q", name, needle)
			}
		}
	}
}

// [docs/specs/games.md] SCENARIO: 62
func TestGameExportRefusesWith409WhileJobHoldsGame(t *testing.T) {
	t.Parallel()
	w := seedWorld("busy_world", "Busy World", world.ModeNovel, world.PerspectiveThird)
	a := appWithSingleWorld(t, w, func(s *ports.Shipped) {
		s.Personas = []world.Persona{{Key: "wp", WorldKey: "busy_world", CardSheet: world.CardSheet{Name: "Hero"}}}
	})
	gid, err := a.Games.Create(context.Background(), games.CreateRequest{WorldKey: "busy_world", PersonaKey: "wp"})
	if err != nil {
		t.Fatal(err)
	}
	a.Game = gid

	release := a.Held("look around", mock.Reply{Text: "Still writing."})
	defer release()

	rec := a.Get(fmt.Sprintf("/games/%d/export", gid))
	if rec.Code != http.StatusConflict {
		t.Fatalf("GET /games/%d/export while busy = %d, want 409: %s", gid, rec.Code, rec.Body)
	}
	if !strings.Contains(rec.Body.String(), "The Game is busy, so the Game was not exported.") ||
		!strings.Contains(rec.Body.String(), "Still thinking...") {
		t.Fatalf("409 body = %q", rec.Body.String())
	}
}

// [docs/specs/games.md] SCENARIO: 63
func TestGameExportUnknownGameAnswers404(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame())
	rec := a.Get("/games/999999/export")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /games/999999/export = %d, want 404: %s", rec.Code, rec.Body)
	}
}

// [docs/specs/games.md] SCENARIO: 64
func TestGameImportOnFreshInstallPreservesAllStateAndSendsIdenticalPrompt(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	w := seedWorld("rich_world", "Rich World", world.ModeInteractiveFiction, world.PerspectiveSecond)
	w.StoryFrame = "Mystery frame"
	w.WritingStyle = "Crisp prose"
	w.Triggers = []world.Trigger{{
		Key:       "t_gate",
		RoomID:    "start",
		Narration: &world.TriggerNarration{Name: "Bell", Direction: "Bell rings."},
	}}
	w.Lorebook = world.Lorebook{
		Entries: []world.LoreEntry{{Key: "l1", Name: "Bell", Text: "Old bronze bell.", Mode: world.LoadAlwaysOn}},
	}
	w.Objectives = []world.Objective{{Key: "o1", Direction: "Inspect the bell.", DoneWhen: "Bell inspected."}}

	src := appWithSingleWorld(t, w, func(s *ports.Shipped) {
		s.Personas = []world.Persona{
			{Key: "free_hero", WorldKey: "", CardSheet: world.CardSheet{Name: "Free Hero", Colour: "#8ee6a8"}},
		}
		s.Presets[0].AllowedModes = append(s.Presets[0].AllowedModes, world.ModeInteractiveFiction)
		s.DefaultSettings.ModeDefaults[world.ModeInteractiveFiction] = s.DefaultSettings.ModeDefaults[world.ModeNovel]
	})
	srcGID := seedRichGameForExport(t, src, "rich_world", "free_hero")

	expRec := src.Get(fmt.Sprintf("/games/%d/export", srcGID))
	if expRec.Code != http.StatusOK {
		t.Fatalf("export = %d: %s", expRec.Code, expRec.Body)
	}

	placeholderWorld := seedWorld("placeholder_dst", "Placeholder", world.ModeNovel, world.PerspectiveThird)
	dst := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = []world.World{placeholderWorld}
		s.Characters = nil
		s.Personas = []world.Persona{{Key: "placeholder_hero", CardSheet: world.CardSheet{Name: "Placeholder"}}}
	}))
	if _, err := dst.Games.Create(ctx, games.CreateRequest{WorldKey: "placeholder_dst", PersonaKey: "placeholder_hero"}); err != nil {
		t.Fatal(err)
	}
	impRec := dst.Do(buildGameImportRequest(t, "rich_game.zip", expRec.Body.Bytes(), true))
	if impRec.Code != http.StatusOK {
		t.Fatalf("POST /games/import = %d: %s", impRec.Code, impRec.Body)
	}
	xGame := impRec.Header().Get("X-Game")
	if xGame == "" {
		t.Fatal("missing X-Game header on POST /games/import")
	}
	dstGID := initialGame(t, dst)
	if fmt.Sprint(dstGID) != xGame {
		t.Fatalf("Initial Game = %d, want X-Game %s", dstGID, xGame)
	}
	dst.Game = dstGID

	srcGF := exportGameFile(t, src, srcGID)
	dstGF := exportGameFile(t, dst, dstGID)
	if len(dstGF.Messages) != len(srcGF.Messages) {
		t.Fatalf("story length = %d, want %d", len(dstGF.Messages), len(srcGF.Messages))
	}
	countSwipeArtifacts := func(gf games.GameFile) (chats, mems, ccs, cuts int, ccList []ports.ImportedCardChange) {
		for _, m := range gf.Messages {
			for _, sw := range m.Swipes {
				chats += len(sw.RewriteChat)
				mems += len(sw.MemoryEntries)
				ccs += len(sw.CardChanges)
				cuts += len(sw.HistoryCuts)
				ccList = append(ccList, sw.CardChanges...)
			}
		}
		return chats, mems, ccs, cuts, ccList
	}
	srcChats, srcMems, srcCCs, srcCuts, _ := countSwipeArtifacts(srcGF)
	dstChats, dstMems, dstCCs, dstCuts, dstCCList := countSwipeArtifacts(dstGF)
	if dstChats != srcChats || dstMems != srcMems || dstCCs != srcCCs || dstCuts != srcCuts ||
		len(dstGF.PlayerChanges) != len(srcGF.PlayerChanges) {
		t.Fatalf("counts differ: chats=%d/%d mem=%d/%d cc=%d/%d cuts=%d/%d pc=%d/%d",
			dstChats, srcChats, dstMems, srcMems, dstCCs, srcCCs, dstCuts, srcCuts,
			len(dstGF.PlayerChanges), len(srcGF.PlayerChanges))
	}
	if !dstGF.Messages[1].Swipes[0].Edited {
		t.Fatalf("expected edited swipe flag to survive import")
	}
	if len(dstCCList) != 2 || dstCCList[0].Undone || !dstCCList[1].Undone {
		t.Fatalf("card change undone flags = %+v, want [false, true]", dstCCList)
	}
	if !reflect.DeepEqual(dstGF.Dock, srcGF.Dock) {
		t.Fatalf("dock = %+v, want %+v", dstGF.Dock, srcGF.Dock)
	}
	if dstGF.Game.DisplayName != srcGF.Game.DisplayName || !reflect.DeepEqual(dstGF.Game.Settings, srcGF.Game.Settings) {
		t.Fatalf("game settings mismatch: got %+v, want %+v", dstGF.Game.Settings, srcGF.Game.Settings)
	}
	if dstGF.FreePersona == nil || dstGF.FreePersona.Colour != "#8ee6a8" {
		t.Fatalf("imported FreePersona = %+v, want Colour #8ee6a8", dstGF.FreePersona)
	}
	var foundAlly bool
	for _, ch := range dstGF.World.Characters {
		if ch.ID == "hero_ally" {
			foundAlly = true
			if ch.Colour != "#ff9ecb" {
				t.Fatalf("imported hero_ally Colour = %q, want #ff9ecb", ch.Colour)
			}
		}
	}
	if !foundAlly {
		t.Fatal("imported World missing hero_ally")
	}
	importedSys, err := dst.Presets.Get(ctx, dstGF.Game.Settings.Presets.System)
	if err != nil {
		t.Fatal(err)
	}
	if !importedSys.SpeakerMarkup {
		t.Fatalf("imported System preset lost SpeakerMarkup: %+v", importedSys)
	}
	srcLog, err := src.Reader.StoryLog(ctx, srcGID, 0)
	if err != nil {
		t.Fatal(err)
	}
	dstLog, err := dst.Reader.StoryLog(ctx, dstGID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(dstLog.Entries) != len(srcLog.Entries) {
		t.Fatalf("StoryLog entries = %d, want %d", len(dstLog.Entries), len(srcLog.Entries))
	}
	dstDock, err := dst.Reader.OptionsDock(ctx, dstGID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(dstDock.Options, srcGF.Dock.Offered) {
		t.Fatalf("OptionsDock = %v, want %v", dstDock.Options, srcGF.Dock.Offered)
	}

	if dstGID == srcGID {
		t.Fatalf("expected dstGID (%d) != srcGID (%d)", dstGID, srcGID)
	}
	srcBefore := len(src.Model.Requests())
	srcBeforePanel, err := src.Reader.LLMMessages(ctx, &srcGID, nil)
	if err != nil {
		t.Fatal(err)
	}
	src.Model.Queue("narration", mock.Reply{Text: "Next step."})
	src.Run("examine the brass lock")
	srcAfter := src.Model.Requests()[srcBefore:]
	srcAfterPanel, err := src.Reader.LLMMessages(ctx, &srcGID, nil)
	if err != nil {
		t.Fatal(err)
	}
	srcNewRows := srcAfterPanel.Messages[len(srcBeforePanel.Messages):]

	dstBefore := len(dst.Model.Requests())
	dstBeforePanel, err := dst.Reader.LLMMessages(ctx, &dstGID, nil)
	if err != nil {
		t.Fatal(err)
	}
	dst.Model.Queue("narration", mock.Reply{Text: "Next step."})
	dst.Run("examine the brass lock")
	dstAfter := dst.Model.Requests()[dstBefore:]
	dstAfterPanel, err := dst.Reader.LLMMessages(ctx, &dstGID, nil)
	if err != nil {
		t.Fatal(err)
	}
	dstNewRows := dstAfterPanel.Messages[len(dstBeforePanel.Messages):]

	if len(srcAfter) == 0 || len(srcAfter) != len(dstAfter) {
		t.Fatalf("model call count mismatch: src=%d dst=%d", len(srcAfter), len(dstAfter))
	}
	sortReqs := func(reqs []ports.ModelRequest) []ports.ModelRequest {
		out := slices.Clone(reqs)
		slices.SortStableFunc(out, func(a, b ports.ModelRequest) int { return strings.Compare(a.Purpose, b.Purpose) })
		return out
	}
	srcAfter = sortReqs(srcAfter)
	dstAfter = sortReqs(dstAfter)
	for i := range srcAfter {
		reqSrc := srcAfter[i]
		reqDst := dstAfter[i]
		reqSrc.GameID = 0
		reqDst.GameID = 0
		bSrc, _ := json.Marshal(reqSrc)
		bDst, _ := json.Marshal(reqDst)
		if !bytes.Equal(bSrc, bDst) {
			t.Fatalf("prompt %d (%s) differs between original and imported Game:\nsrc: %s\ndst: %s", i, reqSrc.Purpose, bSrc, bDst)
		}
	}
	if len(srcNewRows) == 0 || len(srcNewRows) != len(dstNewRows) {
		t.Fatalf("LLM call count mismatch: src=%d dst=%d", len(srcNewRows), len(dstNewRows))
	}
	loadCallRecords := func(app *harness.App, rows []views.LLMMessageRow) []views.LLMMessageRecord {
		recs := make([]views.LLMMessageRecord, len(rows))
		for i, row := range rows {
			rec, err := app.Reader.LLMMessageRecord(ctx, row.ID)
			if err != nil {
				t.Fatal(err)
			}
			recs[i] = rec
		}
		slices.SortStableFunc(recs, func(a, b views.LLMMessageRecord) int { return strings.Compare(a.CallKind, b.CallKind) })
		return recs
	}
	srcAfterCalls := loadCallRecords(src, srcNewRows)
	dstAfterCalls := loadCallRecords(dst, dstNewRows)
	for i := range srcAfterCalls {
		if srcAfterCalls[i].RawRequestJSON != dstAfterCalls[i].RawRequestJSON {
			t.Fatalf("LLMMessage %d (%s) RawRequestJSON differs:\nsrc: %s\ndst: %s",
				i, srcAfterCalls[i].CallKind, srcAfterCalls[i].RawRequestJSON, dstAfterCalls[i].RawRequestJSON)
		}
	}
}

// [docs/specs/games.md] SCENARIO: 65
func TestGameImportDeduplicatesIdenticalAndCopiesDifferingWithoutOverwrite(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	w := seedWorld("dedup_world", "Dedup World", world.ModeNovel, world.PerspectiveThird)
	w.DefaultRoomImage = "data/images/room_banner.png"
	extraDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(extraDir, "images"), 0o755); err != nil {
		t.Fatal(err)
	}
	dirtyBanner := append(padPNGToSize(testPNGBytes, len(testPNGBytes)+128), []byte("TRAILING-ROOM-BANNER")...)
	if err := os.WriteFile(filepath.Join(extraDir, "images", "room_banner.png"), dirtyBanner, 0o644); err != nil {
		t.Fatal(err)
	}
	a := harness.New(t, harness.NoGame(), harness.WithDataDir(extraDir), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = []world.World{w}
		s.Characters = nil
		s.Personas = []world.Persona{
			{Key: "wp_dedup", WorldKey: "dedup_world", CardSheet: world.CardSheet{Name: "World Hero", Description: "Original"}},
		}
	}))
	if err := a.Store.SavePreset(ctx, preset.Preset{
		ID:           "custom_dedup",
		Name:         "Custom Dedup",
		Type:         preset.System,
		Role:         "Original role.",
		AllowedModes: []world.NarratorMode{world.ModeNovel},
	}); err != nil {
		t.Fatal(err)
	}
	srcGID, err := a.Games.Create(ctx, games.CreateRequest{
		WorldKey:   "dedup_world",
		PersonaKey: "wp_dedup",
		Settings: &story.GameSettings{
			NarratorMode: world.ModeNovel,
			Perspective:  world.PerspectiveThird,
			Tense:        world.TensePast,
			Presets: settings.ModePresetBundle{
				System:         "custom_dedup",
				Quantifier:     "quantifier_default",
				ObjectiveCheck: "objective_check_default",
				Impersonate:    "impersonate_default",
				Options:        "options_default",
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	expRec := a.Get(fmt.Sprintf("/games/%d/export", srcGID))
	if expRec.Code != http.StatusOK {
		t.Fatalf("export = %d: %s", expRec.Code, expRec.Body)
	}

	impSame := a.Do(buildGameImportRequest(t, "same.zip", expRec.Body.Bytes(), true))
	if impSame.Code != http.StatusOK {
		t.Fatalf("import same = %d: %s", impSame.Code, impSame.Body)
	}
	sameID := initialGame(t, a)
	sameGF := exportGameFile(t, a, sameID)
	if sameGF.Game.WorldKey != "dedup_world" || sameGF.Game.PersonaKey != "wp_dedup" || sameGF.Game.Settings.Presets.System != "custom_dedup" {
		t.Fatalf("identical records were not reused: %+v", sameGF.Game)
	}
	if sameGF.World.World.DefaultRoomImage != "data/images/room_banner.png" {
		t.Fatalf("reused World room image = %q, want data/images/room_banner.png", sameGF.World.World.DefaultRoomImage)
	}
	if wp, err := a.Reader.WorldsPanel(ctx, nil); err != nil || len(wp.Worlds) != 1 {
		t.Fatalf("expected 1 World after identical import, got (%d, %v)", len(wp.Worlds), err)
	}

	editedW := w.WorldMeta
	editedW.Description = "Modified in target"
	if err := a.Store.UpdateWorld(ctx, "dedup_world", storetest.OnWorld(func(stored *world.World) error {
		stored.WorldMeta = editedW
		return nil
	})); err != nil {
		t.Fatal(err)
	}
	if err := a.Store.SavePreset(ctx, preset.Preset{
		ID:           "custom_dedup",
		Name:         "Custom Dedup",
		Type:         preset.System,
		Role:         "Modified role in target.",
		AllowedModes: []world.NarratorMode{world.ModeNovel},
	}); err != nil {
		t.Fatal(err)
	}

	impDiff := a.Do(buildGameImportRequest(t, "diff.zip", expRec.Body.Bytes(), true))
	if impDiff.Code != http.StatusOK {
		t.Fatalf("import diff = %d: %s", impDiff.Code, impDiff.Body)
	}
	diffID := initialGame(t, a)
	diffGF := exportGameFile(t, a, diffID)
	if diffGF.Game.WorldKey == "dedup_world" || diffGF.Game.PersonaKey == "wp_dedup" || diffGF.Game.Settings.Presets.System == "custom_dedup" {
		t.Fatalf("differing records were overwritten/reused instead of copied: %+v", diffGF.Game)
	}

	if rec := a.Get("/worlds/dedup_world/edit"); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Modified in target") {
		t.Fatalf("existing World edit = %d %s", rec.Code, rec.Body)
	}
	if rec := a.Get("/fragment/prompt-presets/custom_dedup/edit"); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Modified role in target.") {
		t.Fatalf("existing Preset edit = %d %s", rec.Code, rec.Body)
	}
	if rec := a.Get("/worlds/" + string(diffGF.Game.WorldKey) + "/edit"); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Seeded description of Dedup World") {
		t.Fatalf("copied World edit = %d %s", rec.Code, rec.Body)
	}
	if rec := a.Get("/fragment/prompt-presets/" + string(diffGF.Game.Settings.Presets.System) + "/edit"); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Original role.") {
		t.Fatalf("copied Preset edit = %d %s", rec.Code, rec.Body)
	}
}

// [docs/specs/games.md] SCENARIO: 66
func TestGameImportHostileFilesAnswer400Or413AndChangeNothing(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := seedWorld("safe_world", "Safe World", world.ModeNovel, world.PerspectiveThird)
	a := appWithSingleWorld(t, w, func(s *ports.Shipped) {
		s.Personas = []world.Persona{{Key: "wp", WorldKey: "safe_world", CardSheet: world.CardSheet{Name: "Hero"}}}
	})

	worldZipRec := a.Get("/worlds/safe_world/export")
	if worldZipRec.Code != http.StatusOK {
		t.Fatalf("world export = %d", worldZipRec.Code)
	}

	makeZip := func(entries map[string]string) []byte {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		for name, content := range entries {
			f, err := zw.Create(name)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := f.Write([]byte(content)); err != nil {
				t.Fatal(err)
			}
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}

	validFmt := `{"format_version":1,"format_kind":"game"}`
	validW := `{"id":"x","name":"X","description":"D","narrator_mode":"novel","narrative_perspective":"third","narrative_tense":"past","default_room_image":"data/images/evil.png"}`
	validG := `{"world_key":"x","persona_key":"p","name":"g","display_name":"G","settings":{"narrator_mode":"novel","perspective":"third","tense":"past","presets":{}},"dock":{"offered":[]},"messages":[{"source_id":1,"kind":"opening_narration","active_swipe_index":0,"swipes":[{"index":0,"text":"Hi","state":{"current_room_id":"start","added_rooms":{},"characters_present":[],"encounters":{},"fired_triggers":[],"loaded_entries":{"characters":{},"lore":{}},"objectives":{}}}]}],"player_changes":[]}`

	var bombBuf bytes.Buffer
	zwBomb := zip.NewWriter(&bombBuf)
	for i := range 15 {
		if _, err := zwBomb.CreateRaw(&zip.FileHeader{
			Name:               fmt.Sprintf("images/b%d.png", i),
			UncompressedSize64: 9 * 1024 * 1024,
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err := zwBomb.Close(); err != nil {
		t.Fatal(err)
	}
	bombZip := bombBuf.Bytes()

	buildOversizedUnknownLen := func() *http.Request {
		var head bytes.Buffer
		mw := multipart.NewWriter(&head)
		if _, err := mw.CreateFormField("other"); err != nil {
			t.Fatal(err)
		}
		chunk := make([]byte, 1024*1024)
		body := []io.Reader{&head}
		for range games.MaxGameFileBytes/len(chunk) + 1 {
			body = append(body, bytes.NewReader(chunk))
		}
		req := httptest.NewRequest("POST", "/games/import", io.MultiReader(body...))
		req.ContentLength = -1
		req.Header.Set("Content-Type", mw.FormDataContentType())
		return req
	}

	cases := []struct {
		name        string
		req         *http.Request
		wantStatus  int
		wantMessage string
	}{
		{"missing file", buildGameImportRequest(t, "", nil, false), http.StatusBadRequest, "Choose a Game file"},
		{"non-zip", buildGameImportRequest(t, "bad.zip", []byte("not a zip"), true), http.StatusBadRequest, "not a valid zip"},
		{"damaged zip", buildGameImportRequest(t, "bad.zip", append([]byte("PK\x03\x04"), bytes.Repeat([]byte{0xff}, 32)...), true), http.StatusBadRequest, "not a valid zip"},
		{"world file zip", buildGameImportRequest(t, "world.zip", worldZipRec.Body.Bytes(), true), http.StatusBadRequest, "not a Game file"},
		{"missing format.json", buildGameImportRequest(t, "no_fmt.zip", makeZip(map[string]string{"worlds/x/world.json": validW, "game.json": validG}), true), http.StatusBadRequest, "missing format.json"},
		{"newer format version", buildGameImportRequest(t, "v99.zip", makeZip(map[string]string{"format.json": `{"format_version":99,"format_kind":"game"}`, "worlds/x/world.json": validW, "game.json": validG}), true), http.StatusBadRequest, "format version 99"},
		{"missing game.json", buildGameImportRequest(t, "no_game.zip", makeZip(map[string]string{"format.json": validFmt, "worlds/x/world.json": validW}), true), http.StatusBadRequest, "missing game.json"},
		{"path traversal", buildGameImportRequest(t, "trav.zip", makeZip(map[string]string{"format.json": validFmt, "worlds/x/world.json": validW, "game.json": validG, "../escape.txt": "bad"}), true), http.StatusBadRequest, "unsafe path"},
		{"settings.json forbidden", buildGameImportRequest(t, "settings.zip", makeZip(map[string]string{"format.json": validFmt, "worlds/x/world.json": validW, "game.json": validG, "settings.json": "{}"}), true), http.StatusBadRequest, "settings"},
		{"llm_messages.json forbidden", buildGameImportRequest(t, "llm.zip", makeZip(map[string]string{"format.json": validFmt, "worlds/x/world.json": validW, "game.json": validG, "llm_messages.json": "[]"}), true), http.StatusBadRequest, "LLM messages"},
		{"invalid image bytes", buildGameImportRequest(t, "bad_img.zip", makeZip(map[string]string{"format.json": validFmt, "worlds/x/world.json": validW, "game.json": validG, "images/evil.png": "not-png"}), true), http.StatusBadRequest, "PNG, JPEG or WebP"},
		{"damaged image", buildGameImportRequest(t, "damaged_img.zip", makeZip(map[string]string{"format.json": validFmt, "worlds/x/world.json": validW, "game.json": validG, "images/evil.png": string(testPNGBytes[:len(testPNGBytes)-8])}), true), http.StatusBadRequest, "damaged or not a valid image"},
		{"animated image", buildGameImportRequest(t, "anim_img.zip", makeZip(map[string]string{"format.json": validFmt, "worlds/x/world.json": validW, "game.json": validG, "images/evil.png": string(scenarioAnimatedPNG(t))}), true), http.StatusBadRequest, "animated images are not supported yet"},
		{"image over pixel limit", buildGameImportRequest(t, "huge_img.zip", makeZip(map[string]string{"format.json": validFmt, "worlds/x/world.json": validW, "game.json": validG, "images/evil.png": string(testimages.FakePNGHeader(100000, 100000))}), true), http.StatusBadRequest, "more than 40 million pixels"},
		{"oversized unpacked zip bomb", buildGameImportRequest(t, "bomb.zip", bombZip, true), http.StatusBadRequest, "unpacked Game file exceeds"},
		{
			name: "upload that states an oversized length",
			req: func() *http.Request {
				req := buildGameImportRequest(t, "huge.zip", []byte("a"), true)
				req.ContentLength = games.MaxGameFileBytes + 128*1024
				return req
			}(),
			wantStatus:  http.StatusRequestEntityTooLarge,
			wantMessage: "larger than",
		},
		{"oversized upload of unknown length", buildOversizedUnknownLen(), http.StatusRequestEntityTooLarge, "larger than"},
	}

	beforeCommits := a.Commits.Load()
	beforeGames, err := a.Reader.GamesPanel(ctx, nil, 1, false)
	if err != nil {
		t.Fatal(err)
	}
	beforeWorlds, err := a.Reader.WorldsPanel(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	beforePresets, err := a.Reader.PromptPresets(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range cases {
		rec := a.Do(tc.req)
		if rec.Code != tc.wantStatus {
			t.Errorf("%s: status = %d, want %d; body=%s", tc.name, rec.Code, tc.wantStatus, rec.Body)
		}
		if !strings.Contains(rec.Body.String(), tc.wantMessage) {
			t.Errorf("%s: body %q missing %q", tc.name, rec.Body.String(), tc.wantMessage)
		}
	}

	afterCommits := a.Commits.Load()
	afterGames, err := a.Reader.GamesPanel(ctx, nil, 1, false)
	if err != nil {
		t.Fatal(err)
	}
	afterWorlds, err := a.Reader.WorldsPanel(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	afterPresets, err := a.Reader.PromptPresets(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if afterCommits != beforeCommits || !reflect.DeepEqual(afterGames, beforeGames) ||
		!reflect.DeepEqual(afterWorlds, beforeWorlds) || !reflect.DeepEqual(afterPresets, beforePresets) {
		t.Fatalf("hostile game imports mutated state (commits %d->%d)", beforeCommits, afterCommits)
	}
}

// [docs/specs/games.md] SCENARIO: 67
func TestGameImportDialogFormRenders(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame())
	rec := a.Get("/fragment/games/import")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /fragment/games/import = %d: %s", rec.Code, rec.Body)
	}
	body := rec.Body.String()
	contains(t, body, `data-dialog-form`, `Import Game`, `hx-post="/games/import"`, `name="game_file"`)
}

// [docs/specs/games.md] SCENARIO: 70
func TestGameImportRemapsTheWorldSystemPresetAndReusesTheWorldOnReimport(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := seedWorld("remap_world", "Remap World", world.ModeNovel, world.PerspectiveThird)
	w.SystemPreset = "custom_shared_sys"
	src := appWithSingleWorld(t, w, func(s *ports.Shipped) {
		s.Personas = []world.Persona{{Key: "wp", WorldKey: "remap_world", CardSheet: world.CardSheet{Name: "Hero"}}}
		s.Presets = append(s.Presets, preset.Preset{
			ID: "custom_shared_sys", Name: "Shared World System", Type: preset.System,
			Role: "Original shared role.", AllowedModes: []world.NarratorMode{world.ModeNovel},
		})
	})
	srcGID, err := src.Games.Create(ctx, games.CreateRequest{
		WorldKey: "remap_world", PersonaKey: "wp",
		Settings: &story.GameSettings{
			NarratorMode: world.ModeNovel, Perspective: world.PerspectiveThird, Tense: world.TensePast,
			Presets: settings.ModePresetBundle{
				System: "custom_shared_sys", Quantifier: "quantifier_default", ObjectiveCheck: "objective_check_default",
				Impersonate: "impersonate_default", Options: "options_default",
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	expRec := src.Get(fmt.Sprintf("/games/%d/export", srcGID))
	if expRec.Code != http.StatusOK {
		t.Fatalf("export = %d: %s", expRec.Code, expRec.Body)
	}

	placeholder := seedWorld("placeholder_dst", "Placeholder", world.ModeNovel, world.PerspectiveThird)
	dst := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = []world.World{placeholder}
		s.Characters = nil
		s.Personas = []world.Persona{{Key: "placeholder_hero", CardSheet: world.CardSheet{Name: "Placeholder"}}}
	}))
	if err := dst.Store.SavePreset(ctx, preset.Preset{
		ID: "custom_shared_sys", Name: "Destination System", Type: preset.System,
		Role: "Different role in destination.", AllowedModes: []world.NarratorMode{world.ModeNovel},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := dst.Games.Create(ctx, games.CreateRequest{WorldKey: "placeholder_dst", PersonaKey: "placeholder_hero"}); err != nil {
		t.Fatal(err)
	}

	exportedGame := func(gameID string) (ident.WorldKey, string, map[string][]byte) {
		t.Helper()
		rec := dst.Get("/games/" + gameID + "/export")
		if rec.Code != http.StatusOK {
			t.Fatalf("export of Game %s = %d: %s", gameID, rec.Code, rec.Body)
		}
		entries := zipEntriesMap(t, rec.Body.Bytes())
		var gameInfo struct {
			WorldKey ident.WorldKey `json:"world_key"`
			Settings struct {
				Presets struct {
					System string `json:"system"`
				} `json:"presets"`
			} `json:"settings"`
		}
		if err := json.Unmarshal(entries["game.json"], &gameInfo); err != nil {
			t.Fatalf("game.json: %v", err)
		}
		return gameInfo.WorldKey, gameInfo.Settings.Presets.System, entries
	}
	worldsInForm := func() []string {
		t.Helper()
		var keys []string
		for _, o := range optionsOf(t, openForm(t, dst), "world_key") {
			keys = append(keys, o.Value)
		}
		return keys
	}

	imp1 := dst.Do(buildGameImportRequest(t, "remap.zip", expRec.Body.Bytes(), true))
	if imp1.Code != http.StatusOK {
		t.Fatalf("first import = %d: %s", imp1.Code, imp1.Body)
	}
	firstID := imp1.Header().Get("X-Game")
	if firstID == "" {
		t.Fatal("first import lacks the X-Game header")
	}
	firstWorldKey, copiedSystem, firstEntries := exportedGame(firstID)
	if firstWorldKey == "placeholder_dst" {
		t.Fatalf("first import reused the placeholder World")
	}
	var firstWorld struct {
		SystemPreset string `json:"system_preset"`
	}
	if err := json.Unmarshal(firstEntries["worlds/"+string(firstWorldKey)+"/world.json"], &firstWorld); err != nil {
		t.Fatalf("world.json: %v", err)
	}
	if copiedSystem == "custom_shared_sys" || firstWorld.SystemPreset != copiedSystem {
		t.Fatalf("imported World SystemPreset = %q, Game System = %q, want the same remapped preset", firstWorld.SystemPreset, copiedSystem)
	}
	var exportedPresets []struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(firstEntries["presets.json"], &exportedPresets); err != nil {
		t.Fatalf("presets.json: %v", err)
	}
	if !slices.ContainsFunc(exportedPresets, func(p struct {
		ID string `json:"id"`
	}) bool {
		return p.ID == copiedSystem
	}) {
		t.Fatalf("export of imported Game lacks remapped World System preset %q", copiedSystem)
	}
	beforeSecond := worldsInForm()
	if !slices.Contains(beforeSecond, string(firstWorldKey)) {
		t.Fatalf("Worlds in New Game form = %v, want %q", beforeSecond, firstWorldKey)
	}

	imp2 := dst.Do(buildGameImportRequest(t, "remap.zip", expRec.Body.Bytes(), true))
	if imp2.Code != http.StatusOK {
		t.Fatalf("second import = %d: %s", imp2.Code, imp2.Body)
	}
	secondID := imp2.Header().Get("X-Game")
	if secondID == "" {
		t.Fatal("second import lacks the X-Game header")
	}
	secondWorldKey, _, _ := exportedGame(secondID)
	if secondWorldKey != firstWorldKey {
		t.Fatalf("second import WorldKey = %q, want reused %q", secondWorldKey, firstWorldKey)
	}
	afterSecond := worldsInForm()
	if !slices.Equal(afterSecond, beforeSecond) {
		t.Fatalf("second import changed the Worlds in the New Game form: %v -> %v", beforeSecond, afterSecond)
	}
}
