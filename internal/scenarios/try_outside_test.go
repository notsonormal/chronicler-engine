package scenarios_test

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/shippeddata"
)

// nextTryStep walks a story: to the Place of the current Objective, with the end conditions met now
// and then.
func nextTryStep(w world.World, now worldeditor.TryNow, n int) worldeditor.TryStep {
	texts := []string{"I look around.", "I ask Laurie about Cassie and Monika.", "I wait for Ethan.", "I talk about R.O.S.A. and the mall."}
	step := worldeditor.TryStep{Text: texts[n%len(texts)], Room: ident.RoomID(now.Room.Part.Key), Present: slices.Clone(now.Present)}
	if len(now.Objectives) > 0 && n%2 == 1 {
		if standing, found := w.ObjectiveStanding(ident.ObjectiveKey(now.Objectives[0].Part.Key)); found {
			if room, ok := w.PlaceRoom(standing.Place); ok {
				step.Room = room
			}
		}
	}
	if n%7 == 4 && len(w.Characters) > 0 {
		step.Present = []ident.CharacterID{w.Characters[n%len(w.Characters)].ID}
	}
	if n%3 == 2 {
		for _, o := range now.Ends {
			step.Done = append(step.Done, ident.ObjectiveKey(o.Part.Key))
		}
	}
	return step
}

func comparedState(s story.SwipeState) string {
	var objectives []string
	for key, o := range s.Objectives {
		objectives = append(objectives, fmt.Sprintf("%s %s %d", key, o.Status, o.Narrations))
	}
	slices.Sort(objectives)
	sorted := func(keys []string) []string {
		slices.Sort(keys)
		return keys
	}
	var fired, present, characters, lore []string
	for _, k := range s.FiredTriggers {
		fired = append(fired, string(k))
	}
	for _, id := range s.CharactersPresent {
		present = append(present, string(id))
	}
	for id := range maps.Keys(s.LoadedEntries.Characters) {
		characters = append(characters, string(id))
	}
	for key := range maps.Keys(s.LoadedEntries.Lore) {
		lore = append(lore, string(key))
	}
	return fmt.Sprintf("room %s\npresent %v\nhappened %v\nrepeating %v\nobjectives %v\nloaded %v %v", s.CurrentRoomID,
		sorted(present), sorted(fired), s.NudgeFirstShown, objectives, sorted(characters), sorted(lore))
}

// [docs/specs/try_it.md] SCENARIO: 1
func TestTryItFollowsTheRulesOfAGameThroughEachStartOfThePKGirl(t *testing.T) {
	t.Parallel()
	shipped := shippeddata.LoadShipped(t, "../../data")
	i := slices.IndexFunc(shipped.Worlds, func(w world.World) bool { return w.Key == "the_pk_girl" })
	scenarios := shipped.Worlds[i].Scenarios
	if len(scenarios) != 3 {
		t.Fatalf("The PK Girl has %d starting scenarios, want 3", len(scenarios))
	}
	var personas []world.Persona
	for _, p := range shipped.Personas {
		if p.WorldKey == "the_pk_girl" {
			personas = append(personas, p)
		}
	}
	slices.SortFunc(personas, func(a, b world.Persona) int { return strings.Compare(string(a.Key), string(b.Key)) })
	for _, scenario := range scenarios {
		t.Run(string(scenario.ID), func(t *testing.T) {
			t.Parallel()
			playBoth(t, scenario.ID, personas[0])
		})
	}
}

func playBoth(t *testing.T, scenario ident.ScenarioID, persona world.Persona) {
	t.Helper()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		*s = shippeddata.LoadShipped(t, "../../data")
		i := slices.IndexFunc(s.Worlds, func(w world.World) bool { return w.Key == "the_pk_girl" })
		s.Worlds[i].DefaultScenarioID = scenario
	}), harness.WithGame("the_pk_girl", persona.Key))
	reader := worldeditor.NewReader(a.Store, a.Worlds)
	way := worldeditor.TryWay{Scenario: scenario}
	came := 0
	for n := range 30 {
		page, found, err := reader.Try(context.Background(), "the_pk_girl", way)
		if err != nil || !found || page.Reason != "" || page.Stopped != "" {
			t.Fatalf("try: %v %v %q %q", found, err, page.Reason, page.Stopped)
		}
		w, err := a.Worlds.Get(context.Background(), "the_pk_girl")
		if err != nil {
			t.Fatal(err)
		}
		w.Characters = page.Characters
		step := nextTryStep(w, page.Now, n)
		way.Steps = append(way.Steps, step)
		page, _, err = reader.Try(context.Background(), "the_pk_girl", way)
		if err != nil || len(page.Turns) != n+1 {
			t.Fatalf("step %d: %v %q, %d turns", n, err, page.Stopped, len(page.Turns))
		}
		turn := page.Turns[n]

		present := make([]string, len(step.Present))
		for i, id := range step.Present {
			present[i] = string(id)
		}
		a.Model.Queue("narration", mock.Reply{Text: "The story goes on.", MayStay: true}, mock.Reply{Text: "The story goes on.", MayStay: true}).
			Queue("quantifier", harness.QuantifierResult(string(step.Room), "", present...))
		if len(step.Done) > 0 {
			var done []map[string]any
			for _, key := range step.Done {
				done = append(done, map[string]any{"key": key, "done": true})
			}
			raw, err := json.Marshal(done)
			if err != nil {
				t.Fatal(err)
			}
			a.Model.Queue("objective_check", mock.Reply{Text: string(raw)})
		}
		before, asked := len(a.Rows()), len(a.RequestTexts("narration"))
		a.Run(step.Text)
		rows := a.Rows()

		if got, want := comparedState(turn.State), comparedState(rows[len(rows)-1].State); got != want {
			t.Fatalf("Narration %d:\nTry it:\n%s\nthe Game:\n%s", n+1, got, want)
		}
		var gameEvent, tryEvent string
		for _, row := range rows[before:] {
			if row.Kind == story.MessageEventNarration {
				gameEvent = row.EventHeader
			}
		}
		if turn.Event != nil {
			tryEvent = turn.Event.Name
			came++
		}
		if !strings.Contains(gameEvent, tryEvent) || (gameEvent == "") != (tryEvent == "") {
			t.Fatalf("Narration %d: the Game had the Event %q, Try it %q", n+1, gameEvent, tryEvent)
		}
		prompt := a.RequestTexts("narration")[asked]
		var nudges []string
		for _, h := range turn.Nudges {
			nudges = append(nudges, h.Name)
		}
		for _, tr := range w.Triggers {
			if tr.Nudge == "" {
				continue
			}
			vars := preset.VarsFor(persona, w.Perspective, w.Tense)
			inGame := strings.Contains(prompt, vars.Render(tr.Nudge))
			if inGame != slices.Contains(nudges, tr.DisplayName()) {
				t.Fatalf("Narration %d: Nudge %q is in the Game %v, in Try it %v", n+1, tr.DisplayName(), inGame, !inGame)
			}
		}
		came += len(turn.Nudges)
	}
	if came < 3 {
		t.Fatalf("only %d Events and Nudges came: the walk proves too little", came)
	}
}
