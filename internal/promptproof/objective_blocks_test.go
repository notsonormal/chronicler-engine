package promptproof_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

const stayingReading = `{"characters_present": ["maren"], "movement": {"destination": null}}`

func newObjectiveBlocksApp(t *testing.T, stateFile string, maxHistory int) *proofApp {
	t.Helper()
	var st objectivesProofState
	if err := json.Unmarshal(read(t, stateFile), &st); err != nil {
		t.Fatal(err)
	}
	st.MaxContext, st.MaxHistory, st.MaxOutput = 8192, maxHistory, 256
	return newObjectivesProofApp(t, st)
}

func (a *proofApp) lastID(kind story.MessageKind) jobspec.MessageID {
	a.t.Helper()
	msgs := a.messages()
	for i := len(msgs) - 1; i >= 0; i-- {
		if kind == "" || msgs[i].Kind == kind {
			return msgs[i].ID
		}
	}
	a.t.Fatalf("no Message of kind %q", kind)
	return 0
}

func (a *proofApp) accept(rep jobspec.Reply) {
	a.t.Helper()
	if rep.Refusal != nil {
		a.t.Fatalf("refused: %+v", rep.Refusal)
	}
	a.done()
}

// Quantifier and Objective check requests for one Job arrive in either order, so tests compare one kind at a time.
func (a *proofApp) requestsOf(kind string) []ports.ModelRequest {
	var requests []ports.ModelRequest
	for _, req := range a.model.Requests() {
		if mock.KindOf(req) == kind {
			requests = append(requests, req)
		}
	}
	return requests
}

func assertRecorded(t *testing.T, a *proofApp, kind string, names map[int]string) {
	t.Helper()
	requests := a.requestsOf(kind)
	for i, name := range names {
		if i >= len(requests) {
			t.Fatalf("%s: %d %s requests, want number %d", name, len(requests), kind, i+1)
		}
		assertRequestMatchesFixture(t, name, requests[i], kind, name+".request.json")
	}
}

// [docs/specs/objectives.md] SCENARIO: 17
// Objectives start and end inside the kept history, some are skipped, two are current at once,
// Retry and Draft of a Narration keep the Objective blocks, and Impersonate, Options, and Draft of an Input omit them.
func TestObjectiveBlocksInTheStoryMatchGolden(t *testing.T) {
	t.Parallel()
	a := newObjectiveBlocksApp(t, "state_objective_stream.json", 4096)
	var narrations []mock.Reply
	for _, text := range []string{
		"Leon shook the rain from his coat and sat beside the hearth.",
		"Maren set a bowl of broth on the table and said nothing.",
		"Maren lowered her glass and looked at Leon for a long moment.",
		"I ask Maren what she saw through the shutters.",
		"Maren dries her hands and answers in a low voice.",
		"The bolt slid home as the lamp guttered.",
		"Maren banks the fire and waits.",
		"The bolt drew back with a groan.",
	} {
		narrations = append(narrations, mock.Reply{Text: text})
		a.model.Queue("quantifier", mock.Reply{Text: stayingReading})
	}
	a.model.Queue("narration", narrations...).Queue("options", mock.Reply{
		Text: "<Suggestion>Pull up a stool.</Suggestion>\n<Suggestion>Order hot broth.</Suggestion>\n<Suggestion>Watch the door.</Suggestion>",
	})

	a.run("I sit down by the fire.")
	a.run("I watch the door.")
	a.run("/impersonate")
	a.accept(a.engine.Rewrite(t.Context(), a.ref(), a.lastID(""), "Ask more bluntly."))
	a.run("I wait.")
	a.run("/options")
	a.accept(a.engine.Retry(t.Context(), a.ref(), a.lastID(story.MessageNarration)))
	a.accept(a.engine.Rewrite(t.Context(), a.ref(), a.lastID(story.MessageNarration), "Make it quieter."))

	assertRecorded(t, a, "narration", map[int]string{
		0: "objective_stream_first",
		1: "objective_stream_after_end",
		2: "objective_stream_event",
		3: "objective_stream_impersonate",
		4: "objective_stream_rewrite_input",
		5: "objective_stream_after_event",
		6: "objective_stream_retry",
		7: "objective_stream_rewrite_narration",
	})
	assertRecorded(t, a, "quantifier", map[int]string{0: "objective_stream_quantifier"})
	assertRecorded(t, a, "options", map[int]string{0: "objective_stream_options"})
}

// [docs/specs/objectives.md] SCENARIO: 18
// A history cut drops the start of current Objectives: one with keyed material shows again as
// still active, one without does not, and an ended one does not.
func TestObjectiveBlocksBehindAHistoryCutMatchGolden(t *testing.T) {
	t.Parallel()
	a := newObjectiveBlocksApp(t, "state_objective_cut.json", 420)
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
	a.model.Queue("options", mock.Reply{
		Text: "<Suggestion>Pull up a stool.</Suggestion>\n<Suggestion>Order hot broth.</Suggestion>\n<Suggestion>Watch the door.</Suggestion>",
	})

	for _, act := range []string{
		"I sit down by the fire.", "I drink the broth.", "I listen to the wind.",
		"I kneel and listen at the floor.", "I wait.", "I warm my hands.", "/options",
	} {
		a.run(act)
	}

	assertRecorded(t, a, "narration", map[int]string{
		1: "objective_cut_second",
		2: "objective_cut_third",
		3: "objective_cut_fourth",
		4: "objective_cut_fifth",
		5: "objective_cut_sixth",
	})
	assertRecorded(t, a, "options", map[int]string{0: "objective_cut_options"})
}
