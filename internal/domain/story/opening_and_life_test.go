package story_test

import (
	"slices"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func TestStartingStateCopiesFiredTriggersObjectiveAndDefaultRoom(t *testing.T) {
	t.Parallel()
	w := world.World{
		WorldMeta: world.WorldMeta{
			Key: "test", Name: "Test",
			Scenarios: []world.Scenario{{
				ID:            "s1",
				Text:          "Hello {{user}}",
				Characters:    []ident.CharacterID{"alec", "ghost"},
				FiredTriggers: []ident.TriggerKey{"t_one", "t_gone", "t_two", "t_one"},
			}},
		},
		Characters: []world.Character{{ID: "alec", CardSheet: world.CardSheet{Name: "Alec"}}},
		Objectives: []world.Objective{{Key: "obj_first"}},
		Triggers:   []world.Trigger{{Key: "t_one"}, {Key: "t_two"}},
	}
	swipes, _ := story.NewOpening(w, world.Persona{CardSheet: world.CardSheet{Name: "Leon"}}, world.PerspectiveThird, world.TensePast)
	if len(swipes) != 1 {
		t.Fatalf("got %d swipes, want 1", len(swipes))
	}
	sw := swipes[0]
	if sw.Text != "Hello Leon" {
		t.Fatalf("text %q", sw.Text)
	}
	if sw.State.CurrentRoomID != story.DefaultStartingRoomID() {
		t.Fatalf("room %q, want %q", sw.State.CurrentRoomID, story.DefaultStartingRoomID())
	}
	if !slices.Equal(sw.State.FiredTriggers, []ident.TriggerKey{"t_one", "t_two"}) {
		t.Fatalf("fired triggers %v", sw.State.FiredTriggers)
	}
	if sw.State.Objectives["obj_first"].Status != story.ObjectiveCurrent {
		t.Fatalf("objectives %+v, want obj_first current", sw.State.Objectives)
	}
	if !slices.Equal(sw.State.CharactersPresent, []ident.CharacterID{"alec"}) {
		t.Fatalf("present %v", sw.State.CharactersPresent)
	}
	w.Scenarios[0].FiredTriggers[0] = "mutated"
	if sw.State.FiredTriggers[0] != "t_one" {
		t.Fatalf("FiredTriggers aliased Scenario slice: %v", sw.State.FiredTriggers)
	}
}

func TestADisplayNameIsTrimmedAndNeverBlank(t *testing.T) {
	t.Parallel()
	if got, ok := story.ParseDisplayName("  Night Watch  "); !ok || got != "Night Watch" {
		t.Fatalf("got %q %v", got, ok)
	}
	if _, ok := story.ParseDisplayName("   \t\n "); ok {
		t.Fatal("expected blank display name to be rejected")
	}
}

func TestGamePagePagerHelpers(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ requested, total, size, page, pages, offset int }{
		{1, 0, 50, 1, 1, 0},
		{2, 50, 50, 1, 1, 0},
		{9, 51, 50, 2, 2, 50},
		{0, 51, 50, 1, 2, 0},
		{2, 51, 0, 2, 2, 50},
		{2, 5, 2, 2, 3, 2},
	} {
		p := story.NewGamePage(tc.requested, tc.total, tc.size)
		if p.Page != tc.page || p.PageCount() != tc.pages || p.Offset() != tc.offset {
			t.Errorf("%+v: page %d of %d, offset %d", tc, p.Page, p.PageCount(), p.Offset())
		}
	}
	p1 := story.NewGamePage(1, 51, story.SavedGamesPageSize)
	if p1.HasPrevious() || !p1.HasNext() || p1.PreviousPage() != 1 || p1.NextPage() != 2 {
		t.Fatalf("page 1 helpers wrong: %+v", p1)
	}
	p2 := story.NewGamePage(2, 51, story.SavedGamesPageSize)
	if !p2.HasPrevious() || p2.HasNext() || p2.PreviousPage() != 1 || p2.NextPage() != 2 {
		t.Fatalf("page 2 helpers wrong: %+v", p2)
	}
}

func TestCountsAsNarrationFollowsMessageKindAndAuthoredOpening(t *testing.T) {
	t.Parallel()
	cases := []struct {
		kind     story.MessageKind
		authored bool
		want     bool
	}{
		{story.MessageNarration, false, true},
		{story.MessageNarration, true, true},
		{story.MessageOpeningNarration, true, false},
		{story.MessageOpeningNarration, false, true},
		{story.MessageEventNarration, false, false},
		{story.MessageImpersonateInput, false, false},
		{story.MessageTypedInput, false, false},
	}
	for _, tc := range cases {
		if got := story.CountsAsNarration(tc.kind, tc.authored); got != tc.want {
			t.Errorf("CountsAsNarration(%q, %v) = %v, want %v", tc.kind, tc.authored, got, tc.want)
		}
	}
}

func TestNewOpeningRendersAndScansStartPremise(t *testing.T) {
	t.Parallel()
	w := world.World{
		WorldMeta: world.WorldMeta{
			Key: "test", Name: "Test",
			Scenarios: []world.Scenario{{
				ID:           "s1",
				Text:         "Morning in the den.",
				StartPremise: "{{user}} knows Katryn and the vault.",
			}, {
				ID:           "s2",
				Text:         "Evening.",
				StartPremise: "   ",
			}},
		},
		Characters: []world.Character{
			{ID: "katryn", CardSheet: world.CardSheet{Name: "Katryn"}},
			{ID: "octal", CardSheet: world.CardSheet{Name: "Octal"}},
		},
		Lorebook: world.Lorebook{
			CharacterModes: []world.CharacterLoadRule{
				{CharacterID: "katryn", Mode: world.LoadKeyed, Keys: []string{"Katryn"}},
				{CharacterID: "octal", Mode: world.LoadKeyed, Keys: []string{"Octal"}},
			},
			Entries: []world.LoreEntry{
				{Key: "vault", Name: "Vault", Mode: world.LoadKeyed, Keys: []string{"vault"}},
			},
		},
	}

	swipes, _ := story.NewOpening(w, world.Persona{CardSheet: world.CardSheet{Name: "Julian"}}, world.PerspectiveThird, world.TensePast)
	if len(swipes) != 2 {
		t.Fatalf("got %d swipes, want 2", len(swipes))
	}
	if swipes[0].StartPremise != "Julian knows Katryn and the vault." {
		t.Fatalf("swipe 0 StartPremise = %q", swipes[0].StartPremise)
	}
	if msg, ok := swipes[0].State.LoadedEntries.Characters["katryn"]; !ok || msg != 0 {
		t.Fatalf("katryn loaded = (%d, %v), want (0, true)", msg, ok)
	}
	if _, ok := swipes[0].State.LoadedEntries.Characters["octal"]; ok {
		t.Fatalf("octal should not be loaded from s1")
	}
	if msg, ok := swipes[0].State.LoadedEntries.Lore["vault"]; !ok || msg != 0 {
		t.Fatalf("vault loaded = (%d, %v), want (0, true)", msg, ok)
	}
	if len(swipes[1].State.LoadedEntries.Characters) != 0 || len(swipes[1].State.LoadedEntries.Lore) != 0 {
		t.Fatalf("blank StartPremise loaded entries: %+v", swipes[1].State.LoadedEntries)
	}
}

func TestNewOpeningRendersPerspectiveTenseAndPersonaFields(t *testing.T) {
	t.Parallel()
	w := world.World{
		WorldMeta: world.WorldMeta{
			Key: "test", Name: "Test",
			Scenarios: []world.Scenario{{
				ID:           "s1",
				Text:         "{{user}} ({{persona_description}}, {{persona_personality}}, {{persona_background}}) in {{narrative_perspective}}/{{narrative_tense}}.",
				StartPremise: "{{user}} is {{persona_description}} ({{narrative_perspective}}/{{narrative_tense}}).",
			}},
		},
	}
	per := world.Persona{CardSheet: world.CardSheet{
		Name: "Julian", Description: "sharp-eyed", Personality: "guarded", Scenario: "newly arrived",
	}}
	swipes, _ := story.NewOpening(w, per, world.PerspectiveSecond, world.TensePresent)
	if want := "Julian (sharp-eyed, guarded, newly arrived) in second/present."; swipes[0].Text != want {
		t.Fatalf("opening text = %q, want %q", swipes[0].Text, want)
	}
	if want := "Julian is sharp-eyed (second/present)."; swipes[0].StartPremise != want {
		t.Fatalf("start premise = %q, want %q", swipes[0].StartPremise, want)
	}
}

func TestATriggerThatStillHasAnObjectiveToEndDoesNotStartAsFired(t *testing.T) {
	t.Parallel()
	w := world.World{
		Objectives: []world.Objective{
			{Key: "done", DoneBy: "t_done"},
			{Key: "current", DoneBy: "t_current", Needs: []ident.ObjectiveKey{"done"}},
			{Key: "later", DoneBy: "t_later", Needs: []ident.ObjectiveKey{"current"}},
		},
		Triggers: []world.Trigger{{Key: "t_done"}, {Key: "t_current"}, {Key: "t_later"}},
	}
	scenario := &world.Scenario{
		Objectives:    []ident.ObjectiveKey{"current"},
		FiredTriggers: []ident.TriggerKey{"t_done", "t_current", "t_later"},
	}

	state := story.StartingState(scenario, w, "hall")

	if !slices.Equal(state.FiredTriggers, []ident.TriggerKey{"t_done"}) {
		t.Errorf("fired = %v, want only the one whose Objective starts done", state.FiredTriggers)
	}
}
