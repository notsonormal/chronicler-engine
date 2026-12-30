package bootstrap_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/sqlite"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/bootstrap"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

func TestSQLiteGameExportImportPreservesShippedWorldAndNextActionPromptsByteForByte(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// Prepare source data dir with Mock connections + a secret API key to verify byte-scan exclusion.
	srcDataDir := t.TempDir()
	for _, sub := range []string{"worlds", "characters", "personas", "prompt_presets", "images"} {
		abs, err := filepath.Abs(filepath.Join("../../data", sub))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(abs, filepath.Join(srcDataDir, sub)); err != nil {
			t.Fatal(err)
		}
	}
	rawSettings, err := os.ReadFile("../../data/settings.json")
	if err != nil {
		t.Fatal(err)
	}
	var cfgJSON map[string]any
	if err := json.Unmarshal(rawSettings, &cfgJSON); err != nil {
		t.Fatal(err)
	}
	const secretAPIKey = "sk-sqlite-secret-key-xyz"
	cfgJSON["connections"] = []any{map[string]any{
		"id": "mock", "name": "Mock", "provider": "Mock", "model": "mock-1",
		"api_key": secretAPIKey, "max_context_tokens": 32768,
	}}
	cfgJSON["narration_connection_id"] = "mock"
	cfgJSON["quantifier_connection_id"] = "mock"
	cfgJSON["objective_check_connection_id"] = "mock"
	encodedSettings, _ := json.Marshal(cfgJSON)
	writeDataFile(t, srcDataDir, "settings.json", string(encodedSettings))

	srcDB := filepath.Join(t.TempDir(), "src.sqlite")
	srcSig := newStepSignal()
	srcCfg := bootstrap.Config{
		Addr:     "127.0.0.1:0",
		DataDirs: []string{srcDataDir},
		DBPath:   srcDB,
		World:    "the_pk_girl",
		Persona:  "jake_calloway",
		Observer: srcSig,
	}
	srcApp, err := bootstrap.Build(ctx, srcCfg)
	if err != nil {
		t.Fatal(err)
	}
	srcClosed := false
	defer func() {
		if !srcClosed {
			_ = srcApp.Close()
		}
	}()

	// Upload a custom character portrait in the_pk_girl so an uploaded image is bundled.
	pngBytes := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x02\x00\x00\x00\x90wS\xde")
	var charBody bytes.Buffer
	mw := multipart.NewWriter(&charBody)
	for k, v := range map[string]string{"id": "extra_witness", "name": "Extra Witness", "description": "Witness at the mall."} {
		if err := mw.WriteField(k, v); err != nil {
			t.Fatal(err)
		}
	}
	fw, err := mw.CreateFormFile("headshot_upload", "witness.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write(pngBytes); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	charReq := httptest.NewRequest("POST", "/worlds/the_pk_girl/characters", &charBody)
	charReq.Header.Set("Content-Type", mw.FormDataContentType())
	if rec := httptest.NewRecorder(); func() int { srcApp.Handler.ServeHTTP(rec, charReq); return rec.Code }() != http.StatusOK {
		t.Fatal("failed to add character with uploaded image")
	}

	// Play multiple Actions, Retry, Edit, Rewrite chat, and Game settings update.
	for _, cmd := range []string{"look around the mall", "check the shop window"} {
		req := httptest.NewRequest("POST", "/action", strings.NewReader(url.Values{"command": {cmd}}.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		srcApp.Handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("POST /action (%s) = %d: %s", cmd, rec.Code, rec.Body)
		}
		waitIdle(ctx, t, srcApp, srcSig, srcApp.Game)
	}

	preRec := readGameFileRecords(ctx, t, srcDataDir, srcDB, srcApp.Game)
	if len(preRec.Story) < 3 {
		t.Fatalf("expected >= 3 story messages, got %d", len(preRec.Story))
	}
	lastMsgID := preRec.Story[len(preRec.Story)-1].ID
	editMsgID := preRec.Story[1].ID

	// Retry (creates a second Swipe on the last Message).
	retryReq := httptest.NewRequest("POST", "/swipe/new", strings.NewReader(url.Values{"message": {fmt.Sprint(lastMsgID)}}.Encode()))
	retryReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if rec := httptest.NewRecorder(); func() int { srcApp.Handler.ServeHTTP(rec, retryReq); return rec.Code }() != http.StatusOK {
		t.Fatalf("POST /swipe/new failed: %s", rec.Body)
	}
	waitIdle(ctx, t, srcApp, srcSig, srcApp.Game)

	// Edit an earlier Message.
	editReq := httptest.NewRequest("POST", "/history/"+fmt.Sprint(editMsgID), strings.NewReader(url.Values{"text": {"look slowly around the mall"}}.Encode()))
	editReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if rec := httptest.NewRecorder(); func() int { srcApp.Handler.ServeHTTP(rec, editReq); return rec.Code }() != http.StatusOK {
		t.Fatalf("POST /history/%d failed: %s", editMsgID, rec.Body)
	}

	// Add a Rewrite chat request and generated Draft.
	rwReq := httptest.NewRequest("POST", "/rewrite", strings.NewReader(url.Values{"message": {fmt.Sprint(lastMsgID)}, "request": {"make it sharper"}}.Encode()))
	rwReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if rec := httptest.NewRecorder(); func() int { srcApp.Handler.ServeHTTP(rec, rwReq); return rec.Code }() != http.StatusOK {
		t.Fatalf("POST /rewrite failed: %s", rec.Body)
	}
	waitIdle(ctx, t, srcApp, srcSig, srcApp.Game)

	// Update Game settings (Display name, Author's Note, Allow Room change).
	setForm := url.Values{
		"display_name":              {"Mall Investigation"},
		"narrator_mode":             {string(preRec.Game.Settings.NarratorMode)},
		"narrative_perspective":     {string(preRec.Game.Settings.Perspective)},
		"narrative_tense":           {string(preRec.Game.Settings.Tense)},
		"system_preset_id":          {string(preRec.Game.Settings.Presets.System)},
		"quantifier_preset_id":      {string(preRec.Game.Settings.Presets.Quantifier)},
		"objective_check_preset_id": {string(preRec.Game.Settings.Presets.ObjectiveCheck)},
		"impersonate_preset_id":     {string(preRec.Game.Settings.Presets.Impersonate)},
		"options_preset_id":         {string(preRec.Game.Settings.Presets.Options)},
		"authors_note":              {"Keep neon reflections vivid."},
		"allow_room_change":         {"true"},
	}
	if preRec.Game.Settings.OptionsAlwaysOn {
		setForm.Set("options_always_on", "true")
	}
	setReq := httptest.NewRequest("POST", fmt.Sprintf("/games/%d/settings", srcApp.Game), strings.NewReader(setForm.Encode()))
	setReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if rec := httptest.NewRecorder(); func() int { srcApp.Handler.ServeHTTP(rec, setReq); return rec.Code }() != http.StatusOK {
		t.Fatalf("POST /games/%d/settings failed: %s", srcApp.Game, rec.Body)
	}

	// Ensure fired Triggers, Memory entries, and Card changes are also populated in SQLite before export.
	_ = srcApp.Close()
	srcClosed = true
	seedRichSQLiteSubRecords(ctx, t, srcDataDir, srcDB, srcApp.Game)
	srcSig = newStepSignal()
	srcCfg.Observer = srcSig
	srcApp, err = bootstrap.Build(ctx, srcCfg)
	if err != nil {
		t.Fatal(err)
	}
	srcClosed = false

	// Export the Game from SQLite.
	expRec := httptest.NewRecorder()
	srcApp.Handler.ServeHTTP(expRec, httptest.NewRequest("GET", fmt.Sprintf("/games/%d/export", srcApp.Game), nil))
	if expRec.Code != http.StatusOK {
		t.Fatalf("GET /games/%d/export = %d: %s", srcApp.Game, expRec.Code, expRec.Body)
	}
	rawZip := expRec.Body.Bytes()

	// Byte-scan raw zip and every unpacked entry for the secret API key and Mock prompts.
	if bytes.Contains(rawZip, []byte(secretAPIKey)) || bytes.Contains(rawZip, []byte("MockNarration")) {
		t.Fatal("exported zip raw bytes leaked API key or LLM messages")
	}
	zr, err := zip.NewReader(bytes.NewReader(rawZip), int64(len(rawZip)))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		var b bytes.Buffer
		_, _ = b.ReadFrom(rc)
		_ = rc.Close()
		if bytes.Contains(b.Bytes(), []byte(secretAPIKey)) {
			t.Fatalf("entry %q leaked API key", f.Name)
		}
		if f.Name == "settings.json" || f.Name == "llm_messages.json" {
			t.Fatalf("unexpected entry %q in Game file", f.Name)
		}
	}

	// Import onto a fresh SQLite install with no shipped the_pk_girl World.
	dstDB := filepath.Join(t.TempDir(), "fresh.sqlite")
	dstDataDir := minimalEmptyDataDir(t)
	dstSig := newStepSignal()
	dstCfg := bootstrap.Config{
		Addr:     "127.0.0.1:0",
		DataDirs: []string{dstDataDir},
		DBPath:   dstDB,
		World:    "placeholder",
		Persona:  "traveler",
		Observer: dstSig,
	}
	dstApp, err := bootstrap.Build(ctx, dstCfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = dstApp.Close() }()

	var impBody bytes.Buffer
	impMW := multipart.NewWriter(&impBody)
	impFW, err := impMW.CreateFormFile("game_file", "pk_girl_save.zip")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := impFW.Write(rawZip); err != nil {
		t.Fatal(err)
	}
	if err := impMW.Close(); err != nil {
		t.Fatal(err)
	}
	impReq := httptest.NewRequest("POST", "/games/import", &impBody)
	impReq.Header.Set("Content-Type", impMW.FormDataContentType())
	impRec := httptest.NewRecorder()
	dstApp.Handler.ServeHTTP(impRec, impReq)
	if impRec.Code != http.StatusOK {
		t.Fatalf("POST /games/import = %d: %s", impRec.Code, impRec.Body)
	}
	var dstGameID ident.GameID
	for _, id := range []ident.GameID{1, 2, 3} {
		if id.String() == impRec.Header().Get("X-Game") {
			dstGameID = id
		}
	}
	if dstGameID == 0 {
		t.Fatalf("unexpected X-Game header %q", impRec.Header().Get("X-Game"))
	}

	// Send the exact same next Action in both apps and compare the recorded RawRequest bytes!
	const nextAction = "open the glass door"
	sendNext := func(app *bootstrap.App, sig *stepSignal, gid ident.GameID) {
		req := httptest.NewRequest("POST", "/action", strings.NewReader(url.Values{"command": {nextAction}}.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("X-Chronicler-Game", gid.String())
		rec := httptest.NewRecorder()
		app.Handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("POST /action on game %d = %d: %s", gid, rec.Code, rec.Body)
		}
		waitIdle(ctx, t, app, sig, gid)
	}

	srcBeforeCalls := readLLMCallsForGame(ctx, t, srcDataDir, srcDB, srcApp.Game)
	sendNext(srcApp, srcSig, srcApp.Game)
	srcAfterCalls := readLLMCallsForGame(ctx, t, srcDataDir, srcDB, srcApp.Game)[len(srcBeforeCalls):]

	dstBeforeCalls := readLLMCallsForGame(ctx, t, dstDataDir, dstDB, dstGameID)
	sendNext(dstApp, dstSig, dstGameID)
	dstAfterCalls := readLLMCallsForGame(ctx, t, dstDataDir, dstDB, dstGameID)[len(dstBeforeCalls):]

	if dstGameID == srcApp.Game {
		t.Fatalf("expected dstGameID (%d) != srcGameID (%d)", dstGameID, srcApp.Game)
	}
	if len(srcAfterCalls) == 0 || len(srcAfterCalls) != len(dstAfterCalls) {
		t.Fatalf("LLM call count mismatch: src=%d dst=%d", len(srcAfterCalls), len(dstAfterCalls))
	}
	sortCalls := func(calls []story.LLMMessage) []story.LLMMessage {
		out := slices.Clone(calls)
		slices.SortStableFunc(out, func(a, b story.LLMMessage) int { return strings.Compare(string(a.Kind), string(b.Kind)) })
		return out
	}
	srcAfterCalls = sortCalls(srcAfterCalls)
	dstAfterCalls = sortCalls(dstAfterCalls)
	for i := range srcAfterCalls {
		if !bytes.Equal(srcAfterCalls[i].RawRequest, dstAfterCalls[i].RawRequest) {
			t.Fatalf("next Action call %d (%s) RawRequest differs:\nsrc: %s\ndst: %s",
				i, srcAfterCalls[i].Kind, srcAfterCalls[i].RawRequest, dstAfterCalls[i].RawRequest)
		}
	}
}

func readGameFileRecords(ctx context.Context, t *testing.T, dataDir, dbPath string, gid ident.GameID) ports.GameFileRecords {
	t.Helper()
	shipped, err := datafiles.LoadShippedDirs([]string{dataDir})
	if err != nil {
		t.Fatal(err)
	}
	ro, err := sqlite.OpenReadOnly(ctx, dbPath, ports.Options{Shipped: shipped})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ro.Close() }()
	rec, err := ro.GameFileRecords(ctx, gid)
	if err != nil {
		t.Fatal(err)
	}
	return rec
}

func seedRichSQLiteSubRecords(ctx context.Context, t *testing.T, dataDir, dbPath string, gid ident.GameID) {
	t.Helper()
	shipped, err := datafiles.LoadShippedDirs([]string{dataDir})
	if err != nil {
		t.Fatal(err)
	}
	st, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: shipped})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()

	beforeSeed, err := st.GameFileRecords(ctx, gid)
	if err != nil {
		t.Fatal(err)
	}
	var triggerKey ident.TriggerKey = "mall_bell"
	if len(beforeSeed.World.Triggers) > 0 {
		triggerKey = beforeSeed.World.Triggers[0].Key
	}

	if err := st.Update(ctx, gid, func(tx ports.GameTx) error {
		msgs, err := tx.Story()
		if err != nil {
			return err
		}
		last := msgs[len(msgs)-1]
		swState := story.CloneSwipeState(last.Swipes[last.ActiveSwipeIndex].State)
		if len(swState.FiredTriggers) == 0 {
			swState.FiredTriggers = append(swState.FiredTriggers, triggerKey)
			if err := tx.SaveSwipeState(last.ID, swState); err != nil {
				return err
			}
		}
		if _, err := tx.SaveMemoryEntries(last.ID, last.ActiveSwipeIndex, []story.NewMemoryEntry{{
			FirstMessageID: msgs[0].ID,
			LastMessageID:  last.ID,
			StoryTime:      "Evening",
			Place:          "Shopping Mall",
			TookPart:       []string{"Jake Calloway"},
			WhatHappened:   "Checked the shop window after dark.",
			Position:       1,
		}}); err != nil {
			return err
		}
		if _, err := tx.SaveCardChanges(last.ID, last.ActiveSwipeIndex, []story.NewCardChange{{
			Origin:          story.OriginMemoryWriter,
			SourceMessageID: last.ID,
			TargetKind:      story.CardCharacter,
			TargetID:        "extra_witness",
			TargetName:      "Extra Witness",
			Field:           story.FieldSecrets,
			NewText:         "Saw a shadow near the service corridor.",
		}}); err != nil {
			return err
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	rec, err := st.GameFileRecords(ctx, gid)
	if err != nil {
		t.Fatal(err)
	}
	last := rec.Story[len(rec.Story)-1]
	if len(last.Swipes) < 2 {
		t.Fatalf("expected >= 2 swipes after Retry, got %d", len(last.Swipes))
	}
	if len(rec.RewriteChats) == 0 || len(rec.MemoryEntries) == 0 || len(rec.CardChanges) == 0 {
		t.Fatalf("missing rich sub-records: chats=%d mem=%d cc=%d", len(rec.RewriteChats), len(rec.MemoryEntries), len(rec.CardChanges))
	}
	if len(last.Swipes[last.ActiveSwipeIndex].State.FiredTriggers) == 0 {
		t.Fatal("expected fired trigger on last active swipe")
	}
}

func readLLMCallsForGame(ctx context.Context, t *testing.T, dataDir, dbPath string, gid ident.GameID) []story.LLMMessage {
	t.Helper()
	shipped, err := datafiles.LoadShippedDirs([]string{dataDir})
	if err != nil {
		t.Fatal(err)
	}
	ro, err := sqlite.OpenReadOnly(ctx, dbPath, ports.Options{Shipped: shipped})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ro.Close() }()
	rec, err := ro.GameRecords(ctx, gid)
	if err != nil {
		t.Fatal(err)
	}
	return rec.LLMMessages
}
