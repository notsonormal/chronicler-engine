package export_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/export"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const apiKey = "sk-never-export-this"

func ptr[T any](v T) *T { return &v }

func aGame() ports.GameRecords {
	at := time.Date(2026, 3, 1, 14, 0, 0, 5, time.FixedZone("UTC+2", 2*60*60))
	return ports.GameRecords{
		Game: story.Game{
			ID: 7, WorldKey: "w", PersonaKey: "p", Name: "g", CreatedAt: at, UpdatedAt: at,
			Failure: &failure.Failure{Line: "warn", Raw: "details"},
			Settings: story.GameSettings{Presets: settings.ModePresetBundle{
				System: "sys", Quantifier: "deleted", Options: "opt",
			}},
		},
		World:      world.World{WorldMeta: world.WorldMeta{Key: "w"}},
		Characters: []world.Character{{ID: "aria"}},
		Settings: settings.Settings{
			Connections: []settings.Connection{{ID: "c", Name: "C", APIKey: apiKey}},
			Slots:       settings.ConnectionSlots{Narration: "c", Quantifier: "c"},
		},
		Presets: []preset.Preset{
			{ID: "sys", Type: preset.System},
			{ID: "opt", Type: preset.Options, OptionCount: ptr(3), Parameters: preset.GenerationParameters{TopP: ptr(0.5)}},
		},
		Story: []story.Message{{
			ID: 20, Kind: story.MessageNarration, Timestamp: at, ActiveSwipeIndex: 1,
			Swipes: []story.Swipe{
				{Index: 0, Text: "a"},
				{Index: 1, Text: "b"},
			},
		}},
		MemoryEntries: []story.MemoryEntry{
			{ID: 1, OwningMessageID: 20, OwningSwipeIndex: 0},
			{ID: 2, OwningMessageID: 20, OwningSwipeIndex: 1},
		},
		CardChanges: []story.CardChange{
			{ID: 1, OwningMessageID: ptr(ident.MessageID(20)), OwningSwipeIndex: ptr(0), CreatedAt: at},
			{ID: 2, OwningMessageID: ptr(ident.MessageID(20)), OwningSwipeIndex: ptr(1), Undone: true, CreatedAt: at},
		},
		PlayerChanges: []story.PlayerChange{
			{ID: 3, TargetKind: story.CardPersona, Field: story.FieldSecrets, NewText: "edited", WorldText: "orig", CreatedAt: at},
		},
		LLMMessages: []story.LLMMessage{
			{ID: 1, At: at, RawRequest: []byte(" \n\t "), RawResponse: []byte("not-json{!")},
			{ID: 2, At: at, DurationMS: 4200, RawRequest: []byte(`{"a":1}`)},
		},
	}
}

func build(t *testing.T, rec ports.GameRecords) (export.GameExport, []byte) {
	t.Helper()
	exp, err := export.Build(rec, time.Date(2026, 3, 2, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(exp)
	if err != nil {
		t.Fatal(err)
	}
	return exp, raw
}

func TestEachSwipeCarriesWhatItOwnsAndTheTopListOnlyWhatIsInForce(t *testing.T) {
	t.Parallel()
	exp, _ := build(t, aGame())
	swipes := exp.Story[0].Swipes
	if swipes[0].Active || !swipes[1].Active {
		t.Errorf("active = %v, %v, want only the second", swipes[0].Active, swipes[1].Active)
	}
	for i, swipe := range swipes {
		if len(swipe.MemoryEntries) != 1 || int(swipe.MemoryEntries[0].ID) != i+1 {
			t.Errorf("Swipe %d: MemoryEntries = %+v", i, swipe.MemoryEntries)
		}
		if len(swipe.CardChanges) != 1 || int(swipe.CardChanges[0].ID) != i+1 {
			t.Errorf("Swipe %d: CardChanges = %+v", i, swipe.CardChanges)
		}
	}
	if len(exp.CardChanges) != 1 || exp.CardChanges[0].ID != 2 || !exp.CardChanges[0].Undone {
		t.Errorf("CardChanges = %+v, want only active Swipe undone change", exp.CardChanges)
	}
	if len(exp.PlayerChanges) != 1 || exp.PlayerChanges[0].ID != 3 || exp.PlayerChanges[0].NewText != "edited" {
		t.Errorf("PlayerChanges = %+v, want 1 player change", exp.PlayerChanges)
	}
}

func TestAnExportHoldsNoAPIKey(t *testing.T) {
	t.Parallel()
	exp, raw := build(t, aGame())
	if len(exp.Settings.Connections) != 1 || exp.Settings.Connections[0].Name != "C" {
		t.Fatalf("Connections = %+v", exp.Settings.Connections)
	}
	if bytes.Contains(raw, []byte(apiKey)) || bytes.Contains(raw, []byte("api_key")) {
		t.Fatalf("the export holds the API key: %s", raw)
	}
}

func TestAPresetThatIsGoneOrNotChosenIsLeftOut(t *testing.T) {
	t.Parallel()
	exp, _ := build(t, aGame())
	got := exp.Settings.Presets
	if got.System == nil || got.System.ID != "sys" || got.System.Parameters != nil {
		t.Errorf("System = %+v", got.System)
	}
	if got.Options == nil || *got.Options.OptionCount != 3 || *got.Options.Parameters.TopP != 0.5 {
		t.Errorf("Options = %+v", got.Options)
	}
	if got.Quantifier != nil || got.Impersonate != nil {
		t.Errorf("deleted = %+v, not chosen = %+v, want both left out", got.Quantifier, got.Impersonate)
	}
}

func TestARawPayloadThatIsNotJSONBecomesNullOrAString(t *testing.T) {
	t.Parallel()
	exp, _ := build(t, aGame())
	for i, want := range [][2]string{{"null", `"not-json{!"`}, {`{"a":1}`, "null"}} {
		got := exp.LLMMessages[i]
		if string(got.RawRequest) != want[0] || string(got.RawResponse) != want[1] {
			t.Errorf("call %d = %s, %s, want %v", i, got.RawRequest, got.RawResponse, want)
		}
	}
	if exp.LLMMessages[0].DurationMS != 0 || exp.LLMMessages[1].DurationMS != 4200 {
		t.Errorf("durations = %d, %d, want 0, 4200", exp.LLMMessages[0].DurationMS, exp.LLMMessages[1].DurationMS)
	}
}

func TestEveryTimeIsInUTCWithNanoseconds(t *testing.T) {
	t.Parallel()
	exp, _ := build(t, aGame())
	if exp.SchemaVersion != 2 || exp.ExportedAt != "2026-03-02T00:00:00Z" {
		t.Errorf("version %d, exported at %s", exp.SchemaVersion, exp.ExportedAt)
	}
	for _, got := range []string{
		exp.Game.CreatedAt, exp.Game.UpdatedAt, exp.Story[0].Timestamp, exp.CardChanges[0].CreatedAt, exp.LLMMessages[0].At,
	} {
		if got != "2026-03-01T12:00:00.000000005Z" {
			t.Errorf("time = %s", got)
		}
	}
}

func TestAnEmptyListOrMapIsWrittenAsEmpty(t *testing.T) {
	t.Parallel()
	_, nothing := build(t, ports.GameRecords{})
	_, blanks := build(t, ports.GameRecords{
		World:   world.World{WorldMeta: world.WorldMeta{Scenarios: []world.Scenario{{}}}},
		Presets: []preset.Preset{{}}, Characters: []world.Character{{}},
		Story: []story.Message{{Swipes: []story.Swipe{{}}}},
	})
	raw := string(nothing) + string(blanks)
	if strings.Contains(raw, "null") {
		t.Errorf("null in %s", raw)
	}
	for _, want := range []string{
		`"story":[]`, `"card_changes":[]`, `"player_changes":[]`, `"llm_messages":[]`, `"scenarios":[]`, `"objectives":[]`, `"characters":[]`,
		`"inventory":[]`, `"connections":[]`, `"agents":[]`, `"memory_entries":[]`, `"characters_present":[]`,
		`"fired_triggers":[]`, `"added_rooms":{}`, `"encounters":{}`, `"characters":{}`, `"lore":{}`,
	} {
		if !strings.Contains(raw, want) {
			t.Errorf("no %s in the export of a Game that holds none", want)
		}
	}
}

func TestStartPremiseExportsOnlyWhenNonEmpty(t *testing.T) {
	t.Parallel()
	emptyRec := aGame()
	emptyRec.World.Scenarios = []world.Scenario{{ID: "s1", Text: "Opening"}}
	_, emptyRaw := build(t, emptyRec)
	if bytes.Contains(emptyRaw, []byte("start_premise")) {
		t.Fatalf("empty start_premise must be omitted: %s", emptyRaw)
	}

	filledRec := aGame()
	filledRec.World.Scenarios = []world.Scenario{{ID: "s1", Text: "Opening", StartPremise: "Scenario premise."}}
	filledRec.Story[0].Swipes[0].StartPremise = "Swipe premise."
	exp, filledRaw := build(t, filledRec)
	if exp.World.Scenarios[0].StartPremise != "Scenario premise." {
		t.Fatalf("Scenario StartPremise = %q", exp.World.Scenarios[0].StartPremise)
	}
	if exp.Story[0].Swipes[0].StartPremise != "Swipe premise." {
		t.Fatalf("Swipe StartPremise = %q", exp.Story[0].Swipes[0].StartPremise)
	}
	if !bytes.Contains(filledRaw, []byte(`"start_premise":"Scenario premise."`)) ||
		!bytes.Contains(filledRaw, []byte(`"start_premise":"Swipe premise."`)) {
		t.Fatalf("filled start_premise missing from export JSON: %s", filledRaw)
	}
}

func TestObjectivePlaceExportsOnlyWhenNonEmptyAndKeepsSchemaVersion(t *testing.T) {
	t.Parallel()
	emptyRec := aGame()
	emptyRec.World.Objectives = []world.Objective{{Key: "o", Direction: "D."}}
	_, emptyRaw := build(t, emptyRec)
	if bytes.Contains(emptyRaw, []byte(`"key":"o","direction":"D.","place"`)) {
		t.Fatalf("empty place must be omitted: %s", emptyRaw)
	}

	rec := aGame()
	rec.World.Objectives = []world.Objective{{Key: "o", Direction: "D.", Place: "room_1", Shows: []ident.RoomID{"room_2"}}}
	exp, raw := build(t, rec)
	if exp.SchemaVersion != 2 {
		t.Fatalf("SchemaVersion = %d, want 2 for the optional place field", exp.SchemaVersion)
	}
	if got := exp.World.Objectives[0].Place; got != "room_1" {
		t.Fatalf("Objective place = %q", got)
	}
	if !bytes.Contains(raw, []byte(`"place":"room_1","shows":["room_2"]`)) {
		t.Fatalf("place or shows missing from export JSON: %s", raw)
	}
}

func TestSpeakerMarkupExportsOnlyWhenTrue(t *testing.T) {
	t.Parallel()
	offRec := aGame()
	_, offRaw := build(t, offRec)
	if bytes.Contains(offRaw, []byte("speaker_markup")) {
		t.Fatalf("false speaker_markup must be omitted: %s", offRaw)
	}

	onRec := aGame()
	onRec.Presets[0].SpeakerMarkup = true
	exp, onRaw := build(t, onRec)
	if !exp.Settings.Presets.System.SpeakerMarkup {
		t.Fatalf("exported System preset SpeakerMarkup = false, want true")
	}
	if !bytes.Contains(onRaw, []byte(`"speaker_markup":true`)) {
		t.Fatalf("speaker_markup missing from export JSON: %s", onRaw)
	}
}
