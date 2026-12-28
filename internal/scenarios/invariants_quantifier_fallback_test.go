package scenarios_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

func quantifierFallbackSeed(quantifierOn bool) harness.Option {
	return harness.WithSeed(func(s *ports.Shipped) {
		w := &s.Worlds[0]
		w.OptionsAlwaysOn = false
		w.Triggers = []world.Trigger{{
			Key:       "region_omen",
			RegionID:  "r1",
			Narration: &world.TriggerNarration{Name: "Region Omen", Direction: "A bell sounds over the roof."},
		}}
		w.Objectives = []world.Objective{{
			Key:       "watch",
			Direction: "Keep watch from the roof.",
			DoneWhen:  "The watch ends.",
		}}
		w.Scenarios[0].Objectives = []ident.ObjectiveKey{"watch"}
		if !quantifierOn {
			s.DefaultSettings.Agents = nil
		}
	})
}

func quantifierSmallContextSeed() harness.Option {
	return harness.WithSeed(func(s *ports.Shipped) {
		s.DefaultSettings.Connections = append(s.DefaultSettings.Connections, settings.Connection{
			ID: "q-small", Name: "Quantifier Small", Provider: settings.ProviderMock, Model: "m",
			MaxContextTokens: 128, MaxOutputTokens: 32,
		})
		s.DefaultSettings.Slots.Quantifier = "q-small"
	})
}

func assertFallbackRanGameRules(t *testing.T, a *harness.App) {
	t.Helper()
	requireKinds(t, a, story.MessageOpeningNarration, story.MessageTypedInput, story.MessageNarration, story.MessageEventNarration)
	rows := a.Rows()
	if got := eventHeadersOf(rows); !slices.Equal(got, []string{"Region Omen"}) {
		t.Fatalf("event headers = %v, want [Region Omen]", got)
	}
	last := rows[len(rows)-1]
	if !slicesEqual(last.State.CharactersPresent, "ann") {
		t.Fatalf("the Characters present are %v, want the fallback set [ann]", last.State.CharactersPresent)
	}
	assertObjectives(t, readObjDebug(t, a), "watch current 1")
}

func TestFailedQuantifierStillFiresRegionTriggerAndCountsObjectiveNarrations(t *testing.T) {
	t.Parallel()
	a := harness.New(t, quantifierFallbackSeed(true))
	httpFailure := &ports.ModelError{Kind: ports.ErrHTTP, Status: 500, Detail: "overloaded"}
	a.Model.Queue("narration", mock.Reply{Text: "You keep watch."}, mock.Reply{Text: "A bell sounds over the roof."})
	// Both the Narration and its event Narration Quantifier calls fail on both tries.
	fail := mock.Reply{Err: httpFailure}
	a.Model.Queue("quantifier", fail, fail, fail, fail)
	a.Run("keep watch")
	requireIdle(t, a)
	assertFallbackRanGameRules(t, a)
	newest, err := a.Store.NewestPerRole(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if newest[failure.Quantifier].Error == "" {
		t.Fatalf("the Quantifier Role is not Degraded: %+v", newest[failure.Quantifier])
	}
	if banner := a.Screen("failure-banner"); !strings.Contains(banner, "Quantifier failed") {
		t.Errorf("the banner does not name the Quantifier: %s", banner)
	}
}

func TestDisabledQuantifierStillFiresRegionTriggerAndCountsObjectiveNarrationsWithoutMovingHealth(t *testing.T) {
	t.Parallel()
	a := harness.New(t, quantifierFallbackSeed(false))
	ctx := context.Background()
	oldID, err := a.Store.RecordCall(ctx, story.LLMMessage{
		GameID: &a.Game, Role: failure.Quantifier, Kind: story.CallQuantifier,
		Provider: "Mock", Model: "m", Error: "earlier quantifier failure", At: harness.Now,
	})
	if err != nil {
		t.Fatal(err)
	}
	a.Model.Queue("narration", mock.Reply{Text: "You keep watch."}, mock.Reply{Text: "A bell sounds over the roof."})
	a.Run("keep watch")
	requireIdle(t, a)
	assertFallbackRanGameRules(t, a)
	if got := a.RequestsOf("quantifier"); got != 0 {
		t.Fatalf("the Quantifier was asked %d times", got)
	}
	newest, err := a.Store.NewestPerRole(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got := newest[failure.Quantifier]; got.ID != oldID || got.Error != "earlier quantifier failure" {
		t.Fatalf("the Quantifier Role health moved: %+v", got)
	}
}

func TestQuantifierPromptWithNoRoomStillFiresRegionTriggerAndCountsObjectiveNarrationsWithoutMovingHealth(t *testing.T) {
	t.Parallel()
	a := harness.New(t, quantifierFallbackSeed(true), quantifierSmallContextSeed())
	ctx := context.Background()
	oldID, err := a.Store.RecordCall(ctx, story.LLMMessage{
		GameID: &a.Game, Role: failure.Quantifier, Kind: story.CallQuantifier,
		Provider: "Mock", Model: "m", Error: "earlier quantifier failure", At: harness.Now,
	})
	if err != nil {
		t.Fatal(err)
	}
	a.Model.Queue("narration", mock.Reply{Text: "You keep watch."}, mock.Reply{Text: "A bell sounds over the roof."})
	a.Run("keep watch")
	requireIdle(t, a)
	assertFallbackRanGameRules(t, a)
	if got := a.RequestsOf("quantifier"); got != 0 {
		t.Fatalf("the Quantifier was asked %d times", got)
	}
	newest, err := a.Store.NewestPerRole(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got := newest[failure.Quantifier]; got.ID != oldID || got.Error != "earlier quantifier failure" {
		t.Fatalf("the Quantifier Role health moved: %+v", got)
	}
}

func TestFallbackReadingThatContradictsTheWorldEndsWithTheContradictionLine(t *testing.T) {
	t.Parallel()
	a := harness.New(t, quantifierFallbackSeed(true))
	a.PutState(func(s *story.SwipeState) {
		s.CharactersPresent = []ident.CharacterID{"ghost"}
		s.Encounters = map[ident.CharacterID]story.Encounter{}
	})
	fail := mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 500, Detail: "overloaded"}}
	a.Model.Queue("narration", mock.Reply{Text: "You keep watch."})
	a.Model.Queue("quantifier", fail, fail)
	a.Run("keep watch")
	harness.CheckFailed(t, a.Status(), failure.LineContradiction, "characters_present contains Character 'ghost'")
	if got := a.Narrations(); got != 2 {
		t.Fatalf("narrations = %d, want 2 (opening + main)", got)
	}
	if got := eventHeadersOf(a.Rows()); len(got) != 0 {
		t.Fatalf("event headers = %v, want none", got)
	}
}
