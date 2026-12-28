package promptproof_test

import (
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

// The requests of the Objective check: two current Objectives and one asked ahead of its needs,
// the persona and the perspective of the Game in a done_when, the event Narration, the
// Retrigger, an ended Objective and the Retry. An Impersonate asks nothing.
func TestObjectiveCheckRequestsMatchGolden(t *testing.T) {
	t.Parallel()
	a := newObjectiveBlocksApp(t, "state_objective_check.json", 4096)
	if err := a.store.Update(t.Context(), a.game, func(tx ports.GameTx) error {
		g, err := tx.Game()
		if err != nil {
			return err
		}
		g.Settings.Perspective, g.Settings.Tense = "second", "present"
		g.Settings.AuthorsNote = "Keep the atmosphere tense and quiet."
		return tx.UpdateGameSettings(g.DisplayName, g.Settings)
	}); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{
		"Leon shook the rain from his coat and sat beside the hearth.",
		"Maren set a bowl of broth on the table and said nothing.",
		"The iron bell tolled once beneath the boards.",
		"Maren banks the fire and waits.",
		"The bolt slid home as the lamp guttered.",
		"Maren dries her hands and answers in a low voice.",
		"I ask Maren what she saw through the shutters.",
	} {
		a.model.Queue("narration", mock.Reply{Text: text}).Queue("quantifier", mock.Reply{Text: stayingReading})
	}
	a.model.Queue("objective_check",
		mock.Reply{Text: `[{"key": "arrive", "done": false}, {"key": "watch", "done": false}, {"key": "leave", "done": false}]`},
		mock.Reply{Text: `[{"key": "arrive", "done": true, "quote": "Leon shook the rain from his coat and sat beside the hearth."}, {"key": "watch", "done": false}, {"key": "leave", "done": false}]`},
	)

	a.run("I sit down by the fire with my sealed letter.")
	a.run("I watch the shutters.")
	a.accept(a.engine.Delete(t.Context(), a.ref(), a.lastID(story.MessageEventNarration)))
	a.accept(a.engine.Retrigger(t.Context(), a.ref(), a.lastID(story.MessageNarration)))
	a.run("I wait.")
	a.accept(a.engine.Retry(t.Context(), a.ref(), a.lastID(story.MessageNarration)))
	checksBefore := len(a.requestsOf("objective_check"))
	a.run("/impersonate")

	if got := len(a.requestsOf("objective_check")); got != checksBefore || got != 6 {
		t.Fatalf("objective_check requests = %d before the Impersonate and %d after it, want 6 and 6", checksBefore, got)
	}
	assertRecorded(t, a, "objective_check", map[int]string{
		0: "objective_check_first",
		1: "objective_check_second",
		2: "objective_check_event",
		3: "objective_check_retrigger",
		4: "objective_check_after_end",
		5: "objective_check_retry",
	})
	assertRecorded(t, a, "narration", map[int]string{
		4: "objective_check_narration_after_end",
		6: "objective_check_impersonate",
	})
}

func TestObjectiveCheckRequestsBehindAHistoryCutMatchGolden(t *testing.T) {
	t.Parallel()
	a := newObjectiveBlocksApp(t, "state_objective_check_cut.json", 420)
	for _, sentence := range []string{
		"Leon shook the rain from his coat and sat beside the hearth. ",
		"Maren set a bowl of broth on the table and said nothing. ",
		"The wind pushed at the shutters and the lamp leaned. ",
		"Somewhere below the floor a bolt scraped. ",
		"Maren banked the fire and waited. ",
		"The lamp guttered low over the taps. ",
	} {
		a.model.Queue("narration", mock.Reply{Text: strings.Repeat(sentence, 6)}).
			Queue("quantifier", mock.Reply{Text: stayingReading}).
			Queue("memory", mock.Reply{Text: `{"entries": [{"from": 1, "to": 99, "time": "Day 1, dusk", "place": "Taproom", "took_part": ["Leon", "Maren"], "others": [], "what_happened": "Leon took shelter at the inn."}], "card_changes": []}`})
	}
	a.model.Queue("objective_check",
		mock.Reply{Text: `[{"key": "vigil", "done": false}, {"key": "quiet", "done": false}, {"key": "rule", "done": false}]`},
		mock.Reply{Text: `[{"key": "quiet", "done": true, "quote": "Maren set a bowl of broth on the table and said nothing."}]`},
	)

	for _, act := range []string{
		"I sit down by the fire.", "I drink the broth.", "I listen to the wind.",
		"I kneel and listen at the floor.", "I wait.", "I warm my hands.",
	} {
		a.run(act)
	}

	assertRecorded(t, a, "objective_check", map[int]string{
		1: "objective_check_cut_second",
		3: "objective_check_cut_fourth",
		5: "objective_check_cut_sixth",
	})
}
