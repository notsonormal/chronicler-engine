package scenarios_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

const (
	memWideWindow            = 131_072
	memStoryLength           = 300
	memNextCutPadding        = 50
	memNearACutHistoryTokens = 6_000

	memFirstEntry  = "Mara promised to wait at the gate at dawn."
	memSecondEntry = "Mara waited at the gate; the caravan left at noon."
	memThirdEntry  = "The caravan reached the river by nightfall."
	memNextNarr    = "You listen."
	memNextEntry   = "Mara and the caravan crossed the river at first light."

	memNearACutNarration = "The lamps of the inn burn low while the rain " +
		"drums on the shutters. Mara counts the coins on the table twice, then pushes half of them " +
		"toward you without a word. Outside, the caravan master shouts at his drivers, and the wagons " +
		"creak as the mules lean into their harnesses. The innkeeper wipes the same mug for the third " +
		"time, watching the door. A stranger in a grey cloak sits by the fire, his boots still wet, his " +
		"hand never far from the hilt at his side. When the wind rattles the latch he looks up, meets " +
		"your eyes, and looks away again. Mara leans close and says that the road north is closed by " +
		"the flood, that the bridge at Harrow fell two nights ago, and that the only other way is the " +
		"old smuggler path through the marsh. She says it costs a day, maybe two, and that the caravan " +
		"will not wait. Then she sits back, folds her arms, and waits for your answer while the fire " +
		"spits and the stranger listens."

	memInputShorterThanStandIn = "I keep my voice low and tell Mara that I will " +
		"not leave the caravan to the marsh road without a guide. I ask her who still knows the " +
		"smuggler path, how deep the water stands this time of year, and whether the stranger by the " +
		"fire came in from the north before the bridge fell. I push the coins back across the table " +
		"and say that I would rather pay a guide than pay for a funeral. Then I tell her my plan: we " +
		"wait until the caravan master has finished shouting, we offer him half of what we carry for " +
		"one more day at the inn, and at first light I ride out with her to the ford below Harrow to " +
		"see whether the water has gone down. If the ford is passable we bring the wagons that way, and if " +
		"it is not, we take the marsh path together and nobody walks it alone. I finish my drink, " +
		"look once at the stranger, and ask Mara whether she trusts him."

	memInputLongerThanStandIn = "I stand up so that the whole room can hear me, " +
		"and I tell the caravan master that his drivers will not take the wagons into the marsh " +
		"tonight, whatever he pays them. I remind him that the bridge at Harrow fell two nights ago, " +
		"that the flood has not gone down since, and that the smuggler path was never meant for " +
		"wagons in the first place. I tell him what Mara told me: that the path is narrow, that the " +
		"water stands knee deep on the best day of the year, and that the reeds hide the holes where " +
		"a mule can break a leg. I ask him how many mules he can afford to lose, and how many " +
		"drivers. Then I turn to the drivers themselves and ask which of them has walked the marsh " +
		"before, and nobody answers. I tell them that I have, once, in the dry season, with a guide " +
		"who knew every stone, and that it still took us a whole day to cross. I say that we can wait " +
		"one more day at the inn, that the innkeeper has room and bread enough, and that at first " +
		"light Mara and I will ride to the ford below Harrow to see whether the water has gone down. " +
		"If the ford is passable, the wagons go that way and lose nothing but a morning. If it is " +
		"not, we hire a guide, we unload the heaviest crates, and we take the marsh path in daylight, " +
		"with the mules on short ropes and a lantern at the front and the back. I tell the caravan " +
		"master that I will pay for the guide myself, out of my share, and that he can keep his " +
		"coins. I tell him that a day lost is nothing beside a wagon lost, and that the buyers in the " +
		"north will wait for their cloth if they want it at all. Then I look at the stranger by the " +
		"fire, who has not moved, and I ask him, loud enough for everyone, which way he came, and " +
		"whether he saw the ford on his road. I wait for his answer with my hand on the table, next " +
		"to my coins, and I do not sit down until he speaks. When he does not, I tell the room that a " +
		"man who will not say where he came from does not ride with this caravan, and I ask the " +
		"innkeeper to give him a room as far from the stables as the house allows."
)

type memShape struct {
	window  int
	history int
	padding int
}

var (
	memShapeLong      = memShape{window: 8192, history: 0, padding: 450}
	memShapeSplitting = memShape{window: memWideWindow, history: 6_000, padding: 300}
	memShapeFitting   = memShape{window: memWideWindow, history: 0, padding: memStoryLength}
	memShapeOneCut    = memShape{window: memWideWindow, history: 6_000, padding: 205}
	// A small story whose next Job writes memory before its Narration and again after its last call.
	memShapeCutAndWriteAhead = memShape{window: memWideWindow, history: 1_500, padding: 60}
	memShapeNearACut         = memShape{window: memWideWindow, history: memNearACutHistoryTokens, padding: 180}
)

// sceneReply returns a writer JSON reply whose `from` and `to` are placeholders: the engine sets
// the first scene's start and every range itself.
func sceneReply(what string) mock.Reply {
	raw, _ := json.Marshal(map[string]any{
		"entries": []map[string]any{{
			"from":          1,
			"to":            1,
			"time":          "Day 1, evening",
			"place":         "The inn",
			"took_part":     []string{"Ann"},
			"others":        []string{},
			"what_happened": what,
		}},
		"card_changes": []any{},
	})
	return mock.Reply{Text: string(raw)}
}

func newStoryMemoryApp(t *testing.T, s memShape, extra ...harness.Option) *harness.App {
	t.Helper()
	opts := []harness.Option{
		harness.WithConnection(func(c *settings.Connection) {
			c.MaxContextTokens = s.window
			c.MaxHistoryTokens = s.history
		}),
	}
	opts = append(opts, extra...)
	a := harness.New(t, opts...)
	padStory(a, 0, s.padding)
	return a
}

func padStory(a *harness.App, from, count int) {
	a.T.Helper()
	if count <= 0 {
		return
	}
	rows := a.Rows()
	state := rows[len(rows)-1].State
	batch := make([]story.NewMessage, count)
	for i := range count {
		batch[i] = story.NewMessage{
			Kind:      story.MessageNarration,
			Timestamp: harness.Now,
			Swipe: story.NewSwipe{
				Text: fmt.Sprintf(
					"Story entry %d: the long tale of the inn, told again at length for everyone who came to listen that evening.",
					from+i,
				),
				State: state,
			},
		}
	}
	if err := a.Store.Update(context.Background(), a.Game, func(tx ports.GameTx) error {
		_, err := tx.SaveText(batch...)
		return err
	}); err != nil {
		a.T.Fatal(err)
	}
}

func callsOfAction(a *harness.App, command string) []ports.ModelRequest {
	a.T.Helper()
	seen := len(a.Model.Requests())
	a.Run(command)
	return callsSince(a, seen)
}

func callsSince(a *harness.App, seen int) []ports.ModelRequest {
	reqs := a.Model.Requests()
	if seen >= len(reqs) {
		return nil
	}
	return reqs[seen:]
}

func kindsOf(calls []ports.ModelRequest) []string {
	out := make([]string, len(calls))
	for i, req := range calls {
		out[i] = mock.KindOf(req)
	}
	return out
}

func ofKind(t *testing.T, calls []ports.ModelRequest, kind string) ports.ModelRequest {
	t.Helper()
	for _, req := range calls {
		if mock.KindOf(req) == kind {
			return req
		}
	}
	t.Fatalf("expected a %q call in %v", kind, kindsOf(calls))
	return ports.ModelRequest{}
}

func writerCalls(calls []ports.ModelRequest) []ports.ModelRequest {
	var out []ports.ModelRequest
	for _, req := range calls {
		if mock.KindOf(req) == "memory" {
			out = append(out, req)
		}
	}
	return out
}

func writerCallsBeforeNarration(t *testing.T, calls []ports.ModelRequest) []ports.ModelRequest {
	t.Helper()
	for i, req := range calls {
		if mock.KindOf(req) == "narration" {
			return writerCalls(calls[:i])
		}
	}
	t.Fatalf("expected a narration call in %v", kindsOf(calls))
	return nil
}

func reqSystemPrompt(req ports.ModelRequest) string {
	var b strings.Builder
	for _, m := range req.Messages {
		if m.Role == ports.RoleSystem {
			b.WriteString(m.Text)
		}
	}
	return b.String()
}

func reqUserPrompt(req ports.ModelRequest) string {
	var b strings.Builder
	for _, m := range req.Messages {
		if m.Role == ports.RoleUser {
			b.WriteString(m.Text)
		}
	}
	return b.String()
}

func betweenTags(text, openTag, closeTag string) (string, bool) {
	start := strings.Index(text, openTag)
	if start < 0 {
		return "", false
	}
	start += len(openTag)
	end := strings.Index(text[start:], closeTag)
	if end < 0 {
		return "", false
	}
	return text[start : start+end], true
}

func narratorMemoryBlock(narrator ports.ModelRequest) (string, bool) {
	return betweenTags(reqUserPrompt(narrator), "<StoryMemory>\n", "</StoryMemory>")
}

func afterMemoryBlock(narrator ports.ModelRequest) string {
	p := reqUserPrompt(narrator)
	if _, rest, ok := strings.Cut(p, "</StoryMemory>"); ok {
		return rest
	}
	return p
}

func writerPreviousEntry(writer ports.ModelRequest) (string, bool) {
	entry, ok := betweenTags(reqUserPrompt(writer), "<PreviousEntry>\n", "\n</PreviousEntry>")
	if !ok || strings.HasPrefix(entry, "(none") {
		return "", false
	}
	return entry, true
}

func transcribedIDs(a *harness.App, writer ports.ModelRequest) []ident.MessageID {
	up := reqUserPrompt(writer)
	var ids []ident.MessageID
	for _, row := range a.Rows() {
		if strings.Contains(up, fmt.Sprintf("[#%d ", row.ID)) {
			ids = append(ids, row.ID)
		}
	}
	return ids
}

func assertInOrder(t *testing.T, text string, parts ...string) {
	t.Helper()
	from := 0
	for _, part := range parts {
		at := strings.Index(text[from:], part)
		if at < 0 {
			t.Fatalf("%q missing after byte %d in:\n%s", part, from, text)
		}
		from += at + len(part)
	}
}

func assertBlockLacks(t *testing.T, block, entry string) {
	t.Helper()
	if strings.Contains(block, entry) {
		t.Fatalf("block unexpectedly holds %q:\n%s", entry, block)
	}
}

func assertMemoryFailureBanner(t *testing.T, a *harness.App) {
	t.Helper()
	banner := a.Screen("failure-banner")
	if !strings.Contains(banner, "Story memory failed") || !strings.Contains(banner, "keeping the earlier memory entries") {
		t.Fatalf("failure-banner missing story memory notice: %s", banner)
	}
}

func nextActionShows(a *harness.App) (string, bool) {
	a.T.Helper()
	padStory(a, len(a.Rows()), memNextCutPadding)
	calls := callsOfAction(a, "listen")
	return narratorMemoryBlock(ofKind(a.T, calls, "narration"))
}

func storyAfterOneCut(t *testing.T, queue func(*mock.Model)) (*harness.App, ident.MessageID) {
	t.Helper()
	a := newStoryMemoryApp(t, memShapeOneCut)
	a.Model.Queue("memory", sceneReply(memFirstEntry)).
		Queue("narration", mock.Reply{Text: "You look around."})
	if queue != nil {
		queue(a.Model)
	}
	calls := callsOfAction(a, "look")
	if got := kindsOf(calls); !slices.Equal(got, []string{"memory", "narration", "quantifier"}) {
		t.Fatalf("first cut calls = %v, want [memory narration quantifier]", got)
	}
	block, ok := narratorMemoryBlock(ofKind(t, calls, "narration"))
	if !ok || !strings.Contains(block, memFirstEntry) {
		t.Fatalf("first cut narrator block missing %q: ok=%v block=%q", memFirstEntry, ok, block)
	}
	ids := transcribedIDs(a, ofKind(t, calls, "memory"))
	if len(ids) == 0 {
		t.Fatal("expected Messages to leave history")
	}
	return a, ids[len(ids)-1]
}

func storyAfterTwoCuts(t *testing.T, queue func(*mock.Model)) *harness.App {
	t.Helper()
	a, _ := storyAfterOneCut(t, func(m *mock.Model) {
		m.Queue("memory", sceneReply(memSecondEntry)).
			Queue("narration", mock.Reply{Text: "You wait."})
		if queue != nil {
			queue(m)
		}
	})
	padStory(a, len(a.Rows()), memNextCutPadding)
	calls := callsOfAction(a, "wait")
	if got := kindsOf(calls); !slices.Equal(got, []string{"memory", "narration", "quantifier"}) {
		t.Fatalf("second cut calls = %v, want [memory narration quantifier]", got)
	}
	block, ok := narratorMemoryBlock(ofKind(t, calls, "narration"))
	if !ok {
		t.Fatal("expected story memory block on second cut")
	}
	assertInOrder(t, block, memFirstEntry, memSecondEntry)
	return a
}

func postOnLastMessage(a *harness.App, path string) int {
	a.T.Helper()
	last := a.Last()
	rec := a.Post(path, url.Values{"message": {strconv.FormatUint(uint64(last.ID), 10)}})
	return rec.Code
}

var switchTargetRe = regexp.MustCompile(`hx-post="/message/(\d+)/swipe/(\d+)"`)

func switchTarget(t *testing.T, storyLog string) (ident.MessageID, int) {
	t.Helper()
	m := switchTargetRe.FindStringSubmatch(storyLog)
	if m == nil {
		t.Fatalf("story-log lacks an enabled swipe switch:\n%s", storyLog)
	}
	id, err := strconv.ParseUint(m[1], 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	idx, err := strconv.Atoi(m[2])
	if err != nil {
		t.Fatal(err)
	}
	return ident.MessageID(id), idx
}

func rowByID(t *testing.T, a *harness.App, id ident.MessageID) story.Row {
	t.Helper()
	for _, r := range a.Rows() {
		if r.ID == id {
			return r
		}
	}
	t.Fatalf("message #%d not found in story", id)
	return story.Row{}
}

func cutTokensOf(row story.Row) int {
	return prompt.MessageTokens(row.Text)
}
