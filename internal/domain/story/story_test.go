package story_test

import (
	"strings"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

var now = time.Date(2026, 9, 29, 14, 5, 0, 0, time.UTC)

func TestGenerateNameCountsUpPerWorldAndDate(t *testing.T) {
	t.Parallel()
	existing := []string{"Redmist Estate_2026-09-29_1", "Redmist Estate_2026-09-29_7", "Redmist Estate_2026-09-28_9", "Other_2026-09-29_3"}
	if got := story.GenerateName("Redmist Estate", existing, now); got != "Redmist Estate_2026-09-29_8" {
		t.Fatal(got)
	}
	if got := story.GenerateName("New", nil, now); got != "New_2026-09-29_1" {
		t.Fatal(got)
	}
}

func TestDefaultDisplayName(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"Redmist Estate_2026-09-29_1": "Redmist Estate — 29 Sep 2026 (1)",
		"hand written":                "hand written",
		"x_notadate_1":                "x_notadate_1",
		"x_2026-09-29_n":              "x_2026-09-29_n",
	}
	for in, want := range cases {
		if got := story.DefaultDisplayName(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func sampleWorld() world.World {
	return world.World{
		WorldMeta: world.WorldMeta{
			Key: "df", Description: "Hello {{user}}.",
			Scenarios: []world.Scenario{{
				ID: "dungeon", StartingRoomID: "dungeon", Text: "![x](a.png)\n\nYou, {{user}}.",
				Characters: []ident.CharacterID{"alec", "ghost"},
			}},
		},
		Characters: []world.Character{{ID: "alec"}},
	}
}

func TestOpeningHasOneSwipeAtTheStartingRoomWithKnownCharactersMetOnce(t *testing.T) {
	t.Parallel()
	swipes, active := story.NewOpening(sampleWorld(), world.Persona{CardSheet: world.CardSheet{Name: "Leon"}}, world.PerspectiveThird, world.TensePast)
	if len(swipes) != 1 || active != 0 {
		t.Fatalf("active %d of %+v", active, swipes)
	}
	swipe := swipes[0]
	if swipe.Text != "![x](a.png)\n\nYou, Leon." {
		t.Fatalf("%+v", swipe)
	}
	state := swipe.State
	if state.CurrentRoomID != "dungeon" ||
		len(state.CharactersPresent) != 1 || state.CharactersPresent[0] != "alec" {
		t.Fatalf("%+v", state)
	}
	if e := state.Encounters["alec"]; e.TimesMet != 1 {
		t.Fatalf("%+v", e)
	}
	if _, ghost := state.Encounters["ghost"]; ghost {
		t.Fatal("an unknown Character was met")
	}
}

func TestShownWorldDescriptionFillsVariablesAndIsEmptyForBlankText(t *testing.T) {
	t.Parallel()
	w := sampleWorld()
	leon := world.Persona{CardSheet: world.CardSheet{
		Name: "Leon", Description: "tall", Personality: "calm", Scenario: "an envoy",
	}}
	if got := story.ShownWorldDescription(w, leon, world.PerspectiveThird, world.TensePast); got != "Hello Leon." {
		t.Fatal(got)
	}
	w.Description = "{{user}} ({{persona_description}}, {{persona_personality}}, {{persona_background}}) in {{narrative_perspective}}/{{narrative_tense}}."
	if got := story.ShownWorldDescription(w, leon, world.PerspectiveSecond, world.TensePresent); got != "Leon (tall, calm, an envoy) in second/present." {
		t.Fatalf("ShownWorldDescription = %q", got)
	}
	w.Description = "  \n"
	if got := story.ShownWorldDescription(w, leon, world.PerspectiveThird, world.TensePast); got != "" {
		t.Fatalf("%q", got)
	}
}

func TestRoomHeadersShowOnlyWhereTheRoomChanges(t *testing.T) {
	t.Parallel()
	got := story.RoomHeaders([]string{"A", "A", "B", "", "B", "B"})
	want := []string{"A", "", "B", "", "B", ""}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
}

func TestSettingsOfUsesTheWorldSystemPresetAndTheModeDefaultsForTheOtherPresets(t *testing.T) {
	t.Parallel()
	w := sampleWorld()
	w.SystemPreset = "system_world"
	bundle := settings.ModePresetBundle{
		System: "system_mode", Quantifier: "quantifier_mode", ObjectiveCheck: "objective_check_mode",
		Impersonate: "impersonate_mode", Options: "options_mode",
	}
	got := story.SettingsOf(w, bundle)
	if got.Presets.System != "system_world" || got.Presets.Quantifier != "quantifier_mode" ||
		got.Presets.ObjectiveCheck != "objective_check_mode" || got.Presets.Impersonate != "impersonate_mode" ||
		got.Presets.Options != "options_mode" {
		t.Fatalf("SettingsOf with a World System preset = %+v", got.Presets)
	}
	w.SystemPreset = ""
	if got := story.SettingsOf(w, bundle); got.Presets.System != "system_mode" {
		t.Fatalf("SettingsOf without a World System preset System = %q, want the Mode default", got.Presets.System)
	}
	w.SystemPreset = "system_world"
	if got := story.PresetsForWorldMode(w, w.NarratorMode, bundle); got.System != "system_world" {
		t.Fatalf("PresetsForWorldMode in the World mode System = %q, want the World's preset", got.System)
	}
	other := world.ModeInteractiveFiction
	if w.NarratorMode == other {
		other = world.ModeNovel
	}
	if got := story.PresetsForWorldMode(w, other, bundle); got != bundle {
		t.Fatalf("PresetsForWorldMode in another mode = %+v, want the Mode default %+v", got, bundle)
	}
}

func TestNudgesAndEventsSettingsDefaultAndValidate(t *testing.T) {
	t.Parallel()
	if got := story.NudgesMode("").OrDefault(); got != story.NudgesNormal {
		t.Fatalf("empty NudgesMode.OrDefault = %q, want normal", got)
	}
	if got := story.EventsMode("").OrDefault(); got != story.EventsNormal {
		t.Fatalf("empty EventsMode.OrDefault = %q, want normal", got)
	}
	gs := story.SettingsOf(sampleWorld(), settings.ModePresetBundle{})
	if gs.Nudges != story.NudgesNormal || gs.Events != story.EventsNormal {
		t.Fatalf("SettingsOf = %+v, want normal/normal", gs)
	}
	norm, err := (story.GameSettings{}).NormalizeAndCheck()
	if err != nil || norm.Nudges != story.NudgesNormal || norm.Events != story.EventsNormal {
		t.Fatalf("NormalizeAndCheck empty = (%+v, %v)", norm, err)
	}
	for _, m := range story.NudgeModes {
		if parsed, err := story.ParseNudgesMode(string(m)); err != nil || parsed != m {
			t.Errorf("ParseNudgesMode(%q) = (%q, %v)", m, parsed, err)
		}
	}
	for _, m := range story.EventModes {
		if parsed, err := story.ParseEventsMode(string(m)); err != nil || parsed != m {
			t.Errorf("ParseEventsMode(%q) = (%q, %v)", m, parsed, err)
		}
	}
	if _, err := (story.GameSettings{Nudges: "bogus"}).NormalizeAndCheck(); err == nil {
		t.Fatal("expected error for unknown Nudges")
	}
	if _, err := (story.GameSettings{Events: "bogus"}).NormalizeAndCheck(); err == nil {
		t.Fatal("expected error for unknown Events")
	}
}

func TestGameSettingsValidateChecksValuesInOrder(t *testing.T) {
	t.Parallel()
	validBase := story.GameSettings{
		NarratorMode: world.ModeNovel,
		Perspective:  world.PerspectiveThird,
		Tense:        world.TensePast,
	}
	if err := validBase.Validate(); err != nil {
		t.Fatalf("Validate with empty optional modes: %v", err)
	}
	validFull := validBase
	validFull.Nudges = story.NudgesOff
	validFull.Events = story.EventsManual
	if err := validFull.Validate(); err != nil {
		t.Fatalf("Validate with explicit modes: %v", err)
	}

	cases := []struct {
		name string
		gs   story.GameSettings
		want string
	}{
		{
			name: "narrator mode first",
			gs: story.GameSettings{
				NarratorMode: "bad-mode",
				Perspective:  "bad-persp",
				Tense:        "bad-tense",
				Nudges:       "bad-nudges",
				Events:       "bad-events",
			},
			want: "Unknown narrator mode: bad-mode",
		},
		{
			name: "perspective second",
			gs: story.GameSettings{
				NarratorMode: world.ModeNovel,
				Perspective:  "bad-persp",
				Tense:        "bad-tense",
				Nudges:       "bad-nudges",
				Events:       "bad-events",
			},
			want: "Unknown narrative perspective: bad-persp",
		},
		{
			name: "tense third",
			gs: story.GameSettings{
				NarratorMode: world.ModeNovel,
				Perspective:  world.PerspectiveThird,
				Tense:        "bad-tense",
				Nudges:       "bad-nudges",
				Events:       "bad-events",
			},
			want: "Unknown narrative tense: bad-tense",
		},
		{
			name: "nudges fourth",
			gs: story.GameSettings{
				NarratorMode: world.ModeNovel,
				Perspective:  world.PerspectiveThird,
				Tense:        world.TensePast,
				Nudges:       "bad-nudges",
				Events:       "bad-events",
			},
			want: "Unknown nudges setting: bad-nudges",
		},
		{
			name: "events fifth",
			gs: story.GameSettings{
				NarratorMode: world.ModeNovel,
				Perspective:  world.PerspectiveThird,
				Tense:        world.TensePast,
				Events:       "bad-events",
			},
			want: "Unknown events setting: bad-events",
		},
	}
	for _, tc := range cases {
		err := tc.gs.Validate()
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: Validate() = %v, want %q", tc.name, err, tc.want)
		}
	}
}

func TestDraftOfKindAndPresetType(t *testing.T) {
	t.Parallel()
	cases := []struct {
		kind       story.MessageKind
		wantOf     story.DraftOf
		wantPreset preset.Type
	}{
		{story.MessageTypedInput, story.DraftOfInput, preset.Impersonate},
		{story.MessageImpersonateInput, story.DraftOfInput, preset.Impersonate},
		{story.MessageOpeningNarration, story.DraftOfNarration, preset.System},
		{story.MessageNarration, story.DraftOfNarration, preset.System},
		{story.MessageEventNarration, story.DraftOfEvent, preset.System},
	}
	for _, tc := range cases {
		got := story.DraftOfKind(tc.kind)
		if got != tc.wantOf {
			t.Errorf("DraftOfKind(%q) = %q, want %q", tc.kind, got, tc.wantOf)
		}
		if gotPreset := got.PresetType(); gotPreset != tc.wantPreset {
			t.Errorf("DraftOfKind(%q).PresetType() = %q, want %q", tc.kind, gotPreset, tc.wantPreset)
		}
	}
}
