package promptproof_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func newNudgesProofApp(t *testing.T) *proofApp {
	t.Helper()
	var st objectivesProofState
	if err := json.Unmarshal(read(t, "state_nudges.json"), &st); err != nil {
		t.Fatal(err)
	}
	return newObjectivesProofApp(t, st)
}

// [docs/specs/triggers.md] SCENARIO: 15
func TestNudgeBlocksMatchGolden(t *testing.T) {
	t.Parallel()

	a := newNudgesProofApp(t)
	a.model.Queue("narration",
		mock.Reply{Text: "Leon sets his hands near the hearth and listens to the rain."},
		mock.Reply{Text: "The shutters rattle while Leon asks Maren about the road."},
		mock.Reply{Text: "Maren wipes the same glass and nods toward the kettle."},
		mock.Reply{Text: "Leon watches the shutters and waits for the storm to ease."},
	).Queue("quantifier",
		mock.Reply{Text: `{"characters_present": ["maren"], "movement": {"destination": null}}`},
		mock.Reply{Text: `{"characters_present": ["maren"], "movement": {"destination": null}}`},
		mock.Reply{Text: `{"characters_present": ["maren"], "movement": {"destination": null}}`},
		mock.Reply{Text: `{"characters_present": ["maren"], "movement": {"destination": null}}`},
	).Queue("options", mock.Reply{
		Text: "<Suggestion>Lift the kettle.</Suggestion>\n<Suggestion>Ask about the road.</Suggestion>\n<Suggestion>Watch the door.</Suggestion>",
	})
	a.run("I warm my hands by the hearth.")
	a.run("I ask Maren about the road.")
	a.run("I listen to the kettle.")
	a.run("/options")
	a.run("I watch the shutters.")

	assertRecorded(t, a, "narration", map[int]string{
		0: "nudge_narration",
		1: "nudge_between",
		2: "nudge_every_due",
		3: "nudge_after_options",
	})
	assertRecorded(t, a, "options", map[int]string{0: "nudge_options"})

	// A due nudge stays out of Impersonate, a Rewrite of an Input, and a Draft of a typed Input.
	b := newNudgesProofApp(t)
	b.model.Queue("narration",
		mock.Reply{Text: "Leon leans toward the hearth and watches the steam rise."},
		mock.Reply{Text: "A smaller gesture answers the quiet room."},
		mock.Reply{Text: "Leon lifts the kettle from its iron hook."},
		mock.Reply{Text: "The room settles into a hushed answer."},
	).Queue("quantifier",
		mock.Reply{Text: `{"characters_present": ["maren"], "movement": {"destination": null}}`},
		mock.Reply{Text: `{"characters_present": ["maren"], "movement": {"destination": null}}`},
	)
	b.accept(b.engine.Send(t.Context(), b.ref(), jobspec.Action{Kind: jobspec.Impersonate, Text: "I lean toward the hearth."}))
	imp := b.messages()
	b.accept(b.engine.Rewrite(t.Context(), b.ref(), imp[len(imp)-1].ID, "Make the gesture smaller."))
	b.run("I lift the kettle from the hook.")
	var narrationID jobspec.MessageID
	for _, m := range b.messages() {
		if m.Kind == story.MessageNarration {
			narrationID = m.ID
			break
		}
	}
	if rep := b.engine.Delete(t.Context(), b.ref(), narrationID); rep.Refusal != nil {
		t.Fatalf("Delete narration refused: %+v", rep.Refusal)
	}
	typed := b.messages()[len(b.messages())-1]
	if typed.Kind != story.MessageTypedInput {
		t.Fatalf("last message kind = %q, want typed_input", typed.Kind)
	}
	b.accept(b.engine.Rewrite(t.Context(), b.ref(), typed.ID, "Say it more quietly."))

	assertRecorded(t, b, "narration", map[int]string{
		0: "nudge_impersonate",
		1: "nudge_rewrite_input",
		3: "nudge_typed_input_draft",
	})
}

func TestRewriteOfNarrationAndEventNarrationShowDueNudge(t *testing.T) {
	t.Parallel()

	a := newNudgesProofApp(t)
	a.model.Queue("narration", mock.Reply{Text: "Leon leans toward the hearth and listens."}).
		Queue("quantifier", mock.Reply{Text: `{"characters_present": ["maren"], "movement": {"destination": null}}`})
	a.run("I warm my hands by the hearth.")
	narrID := a.lastID(story.MessageNarration)
	a.model.Queue("narration", mock.Reply{Text: "Leon edges closer to the hearth and listens."})
	a.accept(a.engine.Rewrite(t.Context(), a.ref(), narrID, "Make it shorter."))
	var narrations []string
	for _, req := range a.model.Requests() {
		if mock.KindOf(req) == "narration" {
			narrations = append(narrations, req.Messages[len(req.Messages)-1].Text)
		}
	}
	if len(narrations) != 2 {
		t.Fatalf("got %d narration requests, want 2", len(narrations))
	}
	if !strings.Contains(narrations[1], "<Nudge>") || !strings.Contains(narrations[1], "Laurie offers Leon a mug of tea.") {
		t.Errorf("Rewrite of a Narration has no due nudge:\n%s", narrations[1])
	}

	b := newNudgesProofApp(t)
	w, err := b.store.World(t.Context(), "proof_nudges")
	if err != nil {
		t.Fatal(err)
	}
	everyTurn := 1
	w.Triggers = append(w.Triggers,
		world.Trigger{Key: "knock", Repeat: true, Narration: &world.TriggerNarration{Name: "Knock", Direction: "A knock sounds."}},
		world.Trigger{Key: "every_turn_nudge", Repeat: true, Every: &everyTurn, Nudge: "Mention the rain at the door."},
	)
	if err := b.store.SaveTriggers(t.Context(), "proof_nudges", w.Triggers); err != nil {
		t.Fatal(err)
	}
	b.model.Queue("narration",
		mock.Reply{Text: "The wind shakes the shutters."},
		mock.Reply{Text: "A knock sounds at the door."},
	).Queue("quantifier",
		mock.Reply{Text: `{"characters_present": ["maren"], "movement": {"destination": null}}`},
		mock.Reply{Text: `{"characters_present": ["maren"], "movement": {"destination": null}}`},
	)
	b.run("I listen to the storm.")
	narrations = nil
	for _, req := range b.model.Requests() {
		if mock.KindOf(req) == "narration" {
			narrations = append(narrations, req.Messages[len(req.Messages)-1].Text)
		}
	}
	if len(narrations) != 2 {
		t.Fatalf("got %d narration requests, want 2", len(narrations))
	}
	if !strings.Contains(narrations[1], "<Nudge>") || !strings.Contains(narrations[1], "Mention the rain at the door.") {
		t.Errorf("event Narration has no due nudge:\n%s", narrations[1])
	}
}
