// Package promptproof verifies that the prompts assembled by the engine match the golden
// request fixtures byte for byte. Each test builds a Game from shipped or fixture data
// with a mock model returning the recorded replies, runs the Job, and compares the
// messages and `max_tokens` of every request against the golden JSON fixtures.
package promptproof_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/jobs"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/jobsteps"
	"github.com/notsonormal/chronicler-engine/internal/application/observe"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/revision"
	"github.com/notsonormal/chronicler-engine/internal/domain/action"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
)

type fixedClock struct{}

func (fixedClock) Now() time.Time { return memstore.Now }

type stepWaiter struct {
	mu      sync.Mutex
	changed chan struct{}
}

func newStepWaiter() *stepWaiter { return &stepWaiter{changed: make(chan struct{})} }

func (w *stepWaiter) Step(string, observe.Fields) {
	w.mu.Lock()
	close(w.changed)
	w.changed = make(chan struct{})
	w.mu.Unlock()
}

func (w *stepWaiter) next() <-chan struct{} {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.changed
}

type proofApp struct {
	t      *testing.T
	store  ports.Store
	engine jobspec.Engine
	model  *mock.Model
	game   ident.GameID
	env    map[string]string
	waiter *stepWaiter
}

func newProofApp(t *testing.T, st state) *proofApp {
	t.Helper()
	data, err := datafiles.LoadShipped(os.DirFS(dataDir))
	if err != nil {
		t.Fatal(err)
	}
	envMap := map[string]string{}
	for k, v := range st.Env {
		envMap[k] = v
	}
	clk := fixedClock{}
	store, err := memstore.Open(ports.Options{Shipped: data, Clock: clk.Now})
	if err != nil {
		t.Fatal(err)
	}
	model := mock.New()
	wrapped := llm.WithWorkarounds(model)
	env := func(name string) string { return envMap[name] }
	models := func(settings.Connection) (ports.Model, error) { return wrapped, nil }
	waiter := newStepWaiter()
	bridge := jobsteps.New(store, models, clk, env, slog.New(slog.NewTextHandler(io.Discard, nil)))
	engine := jobs.New(jobspec.Deps{
		Store: bridge.Store(), Model: bridge.Model(), Clock: clk,
		StoryMemory: bridge.StoryMemory(), Ledger: revision.New(nil), Observer: waiter,
	})
	t.Cleanup(engine.Close)
	gameID, err := games.New(store, clk, engine, nil).Create(t.Context(), games.CreateRequest{
		WorldKey: "death_flag", PersonaKey: "leon_blackwood",
	})
	if err != nil {
		t.Fatal(err)
	}
	return &proofApp{t: t, store: store, engine: engine, model: model, game: gameID, env: envMap, waiter: waiter}
}

func (a *proofApp) ref() jobspec.GameRef {
	return jobspec.GameRef{Kind: jobspec.NamesGame, Game: a.game}
}

func (a *proofApp) done() {
	ctx := context.Background()
	jid := a.game
	for {
		ch := a.waiter.next()
		if !a.engine.Status(ctx, jid).Busy {
			return
		}
		<-ch
	}
}

func (a *proofApp) expandUser(ctx context.Context, text string) string {
	a.t.Helper()
	if text == "" {
		return text
	}
	g, err := a.store.Game(ctx, a.game)
	if err != nil {
		a.t.Fatal(err)
	}
	p, err := a.store.Persona(ctx, g.PersonaKey)
	if err != nil {
		a.t.Fatal(err)
	}
	return preset.ReplaceUserPlaceholder(text, p.Name)
}

func (a *proofApp) run(text string) {
	a.t.Helper()
	ctx := a.t.Context()
	act := action.Parse(strings.TrimSpace(text))
	if act.Text != "" {
		act.Text = a.expandUser(ctx, act.Text)
	}
	if rep := a.engine.Send(ctx, a.ref(), act); rep.Refusal != nil {
		a.t.Fatalf("the Action %q was refused: %+v", text, rep.Refusal)
	}
	a.done()
}

func (a *proofApp) messages() []story.Message {
	a.t.Helper()
	msgs, err := a.store.Story(context.Background(), a.game)
	if err != nil {
		a.t.Fatal(err)
	}
	return msgs
}

const (
	fixtures = "../application/prompt/testdata/golden"
	dataDir  = "../../data"
)

type state struct {
	World   string            `json:"world"`
	Persona string            `json:"persona"`
	Action  string            `json:"action"`
	Env     map[string]string `json:"narration_connection_env"`
}

type recorded struct {
	MaxTokens int `json:"max_tokens"`
	Messages  []struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	} `json:"messages"`
}

func read(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(fixtures, name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestDeathFlagOpeningRequestsMatchGolden(t *testing.T) {
	t.Parallel()
	var st state
	if err := json.Unmarshal(read(t, "state_death_flag.json"), &st); err != nil {
		t.Fatal(err)
	}
	narration, quantifier := string(read(t, "narration.response.txt")), string(read(t, "quantifier.response.txt"))
	a := newProofApp(t, st)
	a.model.Queue("narration", mock.Reply{Text: narration}).Queue("quantifier", mock.Reply{Text: quantifier})
	a.run(st.Action)

	requests := a.model.Requests()
	if len(requests) != 2 {
		t.Fatalf("%d model calls, want a Narration and a Quantifier call", len(requests))
	}
	for i, name := range []string{"narration", "quantifier"} {
		var want recorded
		if err := json.Unmarshal(read(t, name+".request.json"), &want); err != nil {
			t.Fatal(err)
		}
		got := requests[i]
		if mock.KindOf(got) != name {
			t.Fatalf("call %d is a %s call, want %s", i, mock.KindOf(got), name)
		}
		if got.MaxTokens != want.MaxTokens {
			t.Errorf("%s: max_tokens %d, want %d", name, got.MaxTokens, want.MaxTokens)
		}
		assertMessagesMatch(t, name, got.Messages, want)
	}
}

type followUpState struct {
	GuideCommand           string `json:"guide_command"`
	ImpersonateCommand     string `json:"impersonate_command"`
	ImpersonateBareCommand string `json:"impersonate_bare_command"`
}

func assertMessagesMatch(t *testing.T, name string, got []ports.Message, want recorded) {
	t.Helper()
	if len(got) != len(want.Messages) {
		t.Fatalf("%s: %d messages, want %d", name, len(got), len(want.Messages))
	}
	for j, m := range want.Messages {
		if string(got[j].Role) != m.Role {
			t.Errorf("%s message %d: role %s, want %s", name, j, got[j].Role, m.Role)
		}
		if got[j].Text != m.Content {
			t.Errorf("%s message %d (%s) differs from golden at %s", name, j, m.Role, firstDifference(got[j].Text, m.Content))
		}
	}
}

func assertRequestMatchesFixture(t *testing.T, name string, got ports.ModelRequest, wantKind, fixture string) {
	t.Helper()
	var want recorded
	if err := json.Unmarshal(read(t, fixture), &want); err != nil {
		t.Fatal(err)
	}
	if mock.KindOf(got) != wantKind {
		t.Fatalf("%s: call kind is %s, want %s", name, mock.KindOf(got), wantKind)
	}
	if got.MaxTokens != want.MaxTokens {
		t.Errorf("%s: max_tokens %d, want %d", name, got.MaxTokens, want.MaxTokens)
	}
	assertMessagesMatch(t, name, got.Messages, want)
}

func TestRetryGuideAndImpersonateRequestsMatchGolden(t *testing.T) {
	t.Parallel()
	var st state
	if err := json.Unmarshal(read(t, "state_death_flag.json"), &st); err != nil {
		t.Fatal(err)
	}
	var s3 followUpState
	if err := json.Unmarshal(read(t, "state_s3.json"), &s3); err != nil {
		t.Fatal(err)
	}
	narration := string(read(t, "narration.response.txt"))
	quantifier := string(read(t, "quantifier.response.txt"))
	guideReply := string(read(t, "guide.response.txt"))
	impReply := string(read(t, "impersonate.response.txt"))
	impBareReply := string(read(t, "impersonate_bare.response.txt"))

	a := newProofApp(t, st)
	ref := a.ref()
	ctx := t.Context()

	a.model.Queue("narration", mock.Reply{Text: narration}).Queue("quantifier", mock.Reply{Text: quantifier})
	a.run(st.Action)

	msgs := a.messages()
	lastID := msgs[len(msgs)-1].ID
	a.model.Queue("narration", mock.Reply{Text: narration}).Queue("quantifier", mock.Reply{Text: quantifier})
	if rep := a.engine.Retry(ctx, ref, lastID); rep.Refusal != nil {
		t.Fatalf("Retry refused: %+v", rep.Refusal)
	}
	a.done()

	guideDir := strings.TrimPrefix(s3.GuideCommand, "/guide ")
	a.model.Queue("narration", mock.Reply{Text: guideReply}).Queue("quantifier", mock.Reply{Text: quantifier})
	if rep := a.engine.Send(ctx, ref, jobspec.Action{Kind: jobspec.Guide, Text: guideDir}); rep.Refusal != nil {
		t.Fatalf("Guide refused: %+v", rep.Refusal)
	}
	a.done()

	impDir := strings.TrimPrefix(s3.ImpersonateCommand, "/impersonate ")
	a.model.Queue("narration", mock.Reply{Text: impReply}).Queue("quantifier", mock.Reply{Text: quantifier})
	if rep := a.engine.Send(ctx, ref, jobspec.Action{Kind: jobspec.Impersonate, Text: impDir}); rep.Refusal != nil {
		t.Fatalf("Impersonate refused: %+v", rep.Refusal)
	}
	a.done()

	a.model.Queue("narration", mock.Reply{Text: impBareReply}).Queue("quantifier", mock.Reply{Text: quantifier})
	if rep := a.engine.Send(ctx, ref, jobspec.Action{Kind: jobspec.Impersonate}); rep.Refusal != nil {
		t.Fatalf("Bare Impersonate refused: %+v", rep.Refusal)
	}
	a.done()

	reqs := a.model.Requests()
	if len(reqs) != 10 {
		t.Fatalf("%d model calls, want 10", len(reqs))
	}
	assertRequestMatchesFixture(t, "retry", reqs[2], "narration", "retry.request.json")
	assertRequestMatchesFixture(t, "guide", reqs[4], "narration", "guide.request.json")
	assertRequestMatchesFixture(t, "impersonate", reqs[6], "narration", "impersonate.request.json")
	assertRequestMatchesFixture(t, "impersonate_bare", reqs[8], "narration", "impersonate_bare.request.json")
}

type optionsState struct {
	OptionsCommand       string `json:"options_command"`
	OptionsGuidedCommand string `json:"options_guided_command"`
}

func TestOptionsAndGuidedOptionsRequestsMatchGolden(t *testing.T) {
	t.Parallel()
	var st state
	if err := json.Unmarshal(read(t, "state_death_flag.json"), &st); err != nil {
		t.Fatal(err)
	}
	var optSt optionsState
	if err := json.Unmarshal(read(t, "state_options.json"), &optSt); err != nil {
		t.Fatal(err)
	}
	narration := string(read(t, "narration.response.txt"))
	quantifier := string(read(t, "quantifier.response.txt"))
	optionsReply := string(read(t, "options.response.txt"))

	a := newProofApp(t, st)

	a.model.Queue("narration", mock.Reply{Text: narration}).
		Queue("quantifier", mock.Reply{Text: quantifier}).
		Queue("options", mock.Reply{Text: optionsReply}, mock.Reply{Text: optionsReply})
	a.run(st.Action)
	a.run(optSt.OptionsCommand)
	a.run(optSt.OptionsGuidedCommand)

	reqs := a.model.Requests()
	if len(reqs) != 4 {
		t.Fatalf("%d model calls, want 4", len(reqs))
	}
	assertRequestMatchesFixture(t, "options", reqs[2], "options", "options.request.json")
	assertRequestMatchesFixture(t, "options_guided", reqs[3], "options", "options_guided.request.json")
}

type ifState struct {
	World       string            `json:"world"`
	Persona     string            `json:"persona"`
	Action      string            `json:"action"`
	Mode        string            `json:"narrator_mode"`
	Perspective string            `json:"narrative_perspective"`
	Tense       string            `json:"narrative_tense"`
	System      string            `json:"system_preset_id"`
	Quantifier  string            `json:"quantifier_preset_id"`
	Impersonate string            `json:"impersonate_preset_id"`
	Options     string            `json:"options_preset_id"`
	AuthorsNote string            `json:"authors_note"`
	Env         map[string]string `json:"narration_connection_env"`
}

func TestInteractiveFictionRequestMatchesGolden(t *testing.T) {
	t.Parallel()
	var st ifState
	if err := json.Unmarshal(read(t, "state_if.json"), &st); err != nil {
		t.Fatal(err)
	}
	a := newProofApp(t, state{World: st.World, Persona: st.Persona, Action: st.Action, Env: st.Env})
	ifID, err := games.New(a.store, fixedClock{}, nil, nil).Create(t.Context(), games.CreateRequest{
		WorldKey: ident.WorldKey(st.World), PersonaKey: ident.PersonaKey(st.Persona),
		DisplayName: "IF Proof",
		Settings: &story.GameSettings{
			NarratorMode: world.NarratorMode(st.Mode),
			Perspective:  world.Perspective(st.Perspective),
			Tense:        world.Tense(st.Tense),
			Presets: settings.ModePresetBundle{
				System: ident.PresetID(st.System), Quantifier: ident.PresetID(st.Quantifier),
				Impersonate: ident.PresetID(st.Impersonate), Options: ident.PresetID(st.Options),
			},
			AuthorsNote: st.AuthorsNote,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	a.game = ifID
	narrReply := string(read(t, "if_narration.response.txt"))
	quantReply := `{"characters_present": ["alec"], "destination": "dungeon"}`
	a.model.Queue("narration", mock.Reply{Text: narrReply}).Queue("quantifier", mock.Reply{Text: quantReply})
	a.run(st.Action)

	reqs := a.model.Requests()
	if len(reqs) != 2 {
		t.Fatalf("%d model calls, want a Narration and a Quantifier call", len(reqs))
	}
	assertRequestMatchesFixture(t, "if_narration", reqs[0], "narration", "if_narration.request.json")
}

// The Quantifier fixture read the Narration that the Narrator answered with, so the two
// recorded files must agree about it, or TestDeathFlagOpeningRequestsMatchGolden would hide a difference.
func TestTheRecordedQuantifierRequestHoldsTheRecordedNarration(t *testing.T) {
	t.Parallel()
	var q recorded
	if err := json.Unmarshal(read(t, "quantifier.request.json"), &q); err != nil {
		t.Fatal(err)
	}
	user := q.Messages[len(q.Messages)-1].Content
	if !strings.Contains(user, strings.TrimSpace(string(read(t, "narration.response.txt")))) {
		t.Fatalf("the Quantifier request does not hold the recorded Narration:\n%s", user)
	}
}

func firstDifference(got, want string) string {
	i := 0
	for i < len(got) && i < len(want) && got[i] == want[i] {
		i++
	}
	from := max(0, i-60)
	return "byte " + strconv.Itoa(i) + ": got " + quote(got, from, i+80) + ", want " + quote(want, from, i+80)
}

func quote(s string, from, to int) string {
	from, to = min(from, len(s)), min(to, len(s))
	b, _ := json.Marshal(s[from:to])
	return string(b)
}

type s8State struct {
	World world.WorldMeta `json:"world"`
	Map   struct {
		Overworld world.Map `json:"overworld"`
	} `json:"map"`
	Lorebook         lorebookFixture   `json:"lorebook"`
	Characters       []world.Character `json:"characters"`
	Persona          world.Persona     `json:"persona"`
	AuthorsNote      string            `json:"authors_note"`
	Actions          []string          `json:"actions"`
	Narrations       []string          `json:"narrations"`
	MemoryReply      string            `json:"memory_reply"`
	MaxContextTokens int               `json:"max_context_tokens"`
	MaxHistoryTokens int               `json:"max_history_tokens"`
	MaxOutputTokens  int               `json:"max_output_tokens"`
}

type lorebookFixture struct {
	CharacterModes []struct {
		CharacterID ident.CharacterID `json:"character_id"`
		Mode        world.LoadingMode `json:"mode"`
		Keys        []string          `json:"keys"`
	} `json:"character_modes"`
	Entries []struct {
		Key  ident.LoreKey     `json:"key"`
		Name string            `json:"name"`
		Mode world.LoadingMode `json:"mode"`
		Keys []string          `json:"keys"`
		Text string            `json:"text"`
	} `json:"entries"`
}

func newS8ProofApp(t *testing.T, s8 s8State) *proofApp {
	t.Helper()
	data, err := datafiles.LoadShipped(os.DirFS(dataDir))
	if err != nil {
		t.Fatal(err)
	}
	meta := s8.World
	meta.Map = s8.Map.Overworld
	var lb world.Lorebook
	for _, cm := range s8.Lorebook.CharacterModes {
		lb.CharacterModes = append(lb.CharacterModes, world.CharacterLoadRule{
			CharacterID: cm.CharacterID, Mode: cm.Mode, Keys: cm.Keys,
		})
	}
	for _, e := range s8.Lorebook.Entries {
		lb.Entries = append(lb.Entries, world.LoreEntry{
			Key: e.Key, Name: e.Name, Mode: e.Mode, Keys: e.Keys, Text: e.Text,
		})
	}
	w := world.World{WorldMeta: meta, Lorebook: lb}.WithDefaults()
	chars := make([]world.Character, len(s8.Characters))
	for i, c := range s8.Characters {
		c.WorldKey = meta.Key
		chars[i] = c
	}
	per := s8.Persona
	per.Key = "leon"
	per.WorldKey = meta.Key
	cfg := data.DefaultSettings
	for i := range cfg.Connections {
		if cfg.Connections[i].ID == cfg.Slots.Narration {
			cfg.Connections[i].MaxContextTokens = s8.MaxContextTokens
			cfg.Connections[i].MaxHistoryTokens = s8.MaxHistoryTokens
			cfg.Connections[i].MaxOutputTokens = s8.MaxOutputTokens
		}
	}
	for i := range cfg.Agents {
		if cfg.Agents[i].AgentType == "options" {
			cfg.Agents[i].Enabled = false
		}
	}
	data.Worlds = []world.World{w}
	data.Characters = chars
	data.Personas = []world.Persona{per}
	data.DefaultSettings = cfg
	envMap := map[string]string{"OPENCODE_GO_API_KEY": "recorded"}
	clk := fixedClock{}
	store, err := memstore.Open(ports.Options{Shipped: data, Clock: clk.Now})
	if err != nil {
		t.Fatal(err)
	}
	model := mock.New()
	wrapped := llm.WithWorkarounds(model)
	models := func(settings.Connection) (ports.Model, error) { return wrapped, nil }
	waiter := newStepWaiter()
	bridge := jobsteps.New(store, models, clk, func(name string) string { return envMap[name] }, slog.New(slog.NewTextHandler(io.Discard, nil)))
	engine := jobs.New(jobspec.Deps{
		Store: bridge.Store(), Model: bridge.Model(), Clock: clk,
		StoryMemory: bridge.StoryMemory(), Ledger: revision.New(nil), Observer: waiter,
	})
	t.Cleanup(engine.Close)
	gameID, err := games.New(store, clk, engine, nil).Create(t.Context(), games.CreateRequest{
		WorldKey: meta.Key, PersonaKey: per.Key,
	})
	if err != nil {
		t.Fatal(err)
	}
	return &proofApp{t: t, store: store, engine: engine, model: model, game: gameID, env: envMap, waiter: waiter}
}

func TestAuthorsNoteRequestMatchesGolden(t *testing.T) {
	t.Parallel()
	var st state
	if err := json.Unmarshal(read(t, "state_death_flag.json"), &st); err != nil {
		t.Fatal(err)
	}
	var s8 s8State
	if err := json.Unmarshal(read(t, "state_s8.json"), &s8); err != nil {
		t.Fatal(err)
	}
	a := newProofApp(t, st)
	if err := a.store.Update(t.Context(), a.game, func(tx ports.GameTx) error {
		g, err := tx.Game()
		if err != nil {
			return err
		}
		g.Settings.AuthorsNote = s8.AuthorsNote
		return tx.UpdateGameSettings(g.DisplayName, g.Settings)
	}); err != nil {
		t.Fatal(err)
	}
	if err := a.store.SaveSettings(t.Context(), func() settings.Settings {
		cfg, err := a.store.Settings(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		for i := range cfg.Connections {
			if cfg.Connections[i].ID == cfg.Slots.Narration {
				cfg.Connections[i].MaxContextTokens = 65536
				cfg.Connections[i].MaxHistoryTokens = 16384
				cfg.Connections[i].MaxOutputTokens = 1024
			}
		}
		return cfg
	}()); err != nil {
		t.Fatal(err)
	}
	a.model.Queue("narration", mock.Reply{Text: "Alec blinks in the dim light."}).
		Queue("quantifier", mock.Reply{Text: `{"characters_present":["alec"],"movement":{"destination":null}}`})
	a.run(st.Action)
	reqs := a.model.Requests()
	if len(reqs) < 1 {
		t.Fatal("no requests recorded")
	}
	assertRequestMatchesFixture(t, "authors_note", reqs[0], "narration", "authors_note.request.json")
}

func TestLorePlacementStoryMemoryWriterAndBudgetCutRequestsMatchGolden(t *testing.T) {
	t.Parallel()
	var s8 s8State
	if err := json.Unmarshal(read(t, "state_s8.json"), &s8); err != nil {
		t.Fatal(err)
	}
	a := newS8ProofApp(t, s8)
	a.model.Queue("narration",
		mock.Reply{Text: s8.Narrations[0]},
		mock.Reply{Text: s8.Narrations[1]},
		mock.Reply{Text: s8.Narrations[2]},
	).Queue("quantifier",
		mock.Reply{Text: `{"characters_present":["aria"],"movement":{"destination":null}}`},
		mock.Reply{Text: `{"characters_present":["aria"],"movement":{"destination":null}}`},
		mock.Reply{Text: `{"characters_present":["aria"],"movement":{"destination":null}}`},
	).Queue("memory", mock.Reply{Text: s8.MemoryReply})

	for _, act := range s8.Actions {
		a.run(act)
	}
	reqs := a.model.Requests()
	if len(reqs) < 7 {
		t.Fatalf("got %d requests, want at least 7", len(reqs))
	}
	assertRequestMatchesFixture(t, "lore_placement", reqs[2], "narration", "lore_placement.request.json")
	assertRequestMatchesFixture(t, "memory_writer", reqs[4], "memory", "memory_writer.request.json")
	assertRequestMatchesFixture(t, "budget_cut", reqs[5], "narration", "budget_cut.request.json")
}

func TestDeathFlagMemoryWriterRequestMatchesGolden(t *testing.T) {
	t.Parallel()
	var st state
	if err := json.Unmarshal(read(t, "state_death_flag.json"), &st); err != nil {
		t.Fatal(err)
	}
	a := newProofApp(t, st)
	if err := a.store.SaveSettings(t.Context(), func() settings.Settings {
		cfg, err := a.store.Settings(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		for i := range cfg.Connections {
			if cfg.Connections[i].ID == cfg.Slots.Narration {
				cfg.Connections[i].MaxContextTokens = 8192
				cfg.Connections[i].MaxHistoryTokens = 650
				cfg.Connections[i].MaxOutputTokens = 256
			}
		}
		return cfg
	}()); err != nil {
		t.Fatal(err)
	}
	a.model.Queue("memory", mock.Reply{Text: `{"entries":[{"from":1,"to":1,"time":"Day 1, morning","place":"The Dungeon","took_part":["Leon","Alec"],"others":[],"what_happened":"Leon entered the dungeon of the Blackwood Estate and remembered the games while Alec was held there."}],"card_changes":[]}`}).
		Queue("narration", mock.Reply{Text: "Alec watches the cell door in silence."}).
		Queue("quantifier", mock.Reply{Text: `{"characters_present":["alec"],"movement":{"destination":null}}`})
	a.run(st.Action)
	var memoryRequests []ports.ModelRequest
	for _, req := range a.model.Requests() {
		if mock.KindOf(req) == "memory" {
			memoryRequests = append(memoryRequests, req)
		}
	}
	if len(memoryRequests) != 1 {
		t.Fatalf("memory requests = %d, want 1", len(memoryRequests))
	}
	assertRequestMatchesFixture(t, "memory_writer_world_texts", memoryRequests[0], "memory", "memory_writer_world_texts.request.json")
}

type s9State struct {
	World world.WorldMeta `json:"world"`
	Map   struct {
		Overworld world.Map `json:"overworld"`
	} `json:"map"`
	Lorebook   lorebookFixture   `json:"lorebook"`
	Triggers   []triggerDTO      `json:"triggers"`
	Characters []world.Character `json:"characters"`
	Persona    world.Persona     `json:"persona"`
	Action     string            `json:"action"`
	Replies    []string          `json:"replies"`
	MaxContext int               `json:"max_context_tokens"`
	MaxHistory int               `json:"max_history_tokens"`
	MaxOutput  int               `json:"max_output_tokens"`
}

type triggerDTO struct {
	Key       ident.TriggerKey   `json:"key"`
	Repeat    bool               `json:"repeat"`
	RoomID    ident.RoomID       `json:"room_id"`
	Loads     world.TriggerLoads `json:"loads"`
	Objective ident.ObjectiveKey `json:"objective"`
	After     *int               `json:"after"`
	Nudge     string             `json:"nudge"`
	Every     *int               `json:"every"`
	Narration *struct {
		Name            string `json:"name"`
		NarrationPrompt string `json:"narration_prompt"`
	} `json:"narration"`
}

func newS9ProofApp(t *testing.T, s9 s9State) *proofApp {
	t.Helper()
	data, err := datafiles.LoadShipped(os.DirFS(dataDir))
	if err != nil {
		t.Fatal(err)
	}
	meta := s9.World
	meta.Map = s9.Map.Overworld
	w := world.World{WorldMeta: meta, Lorebook: s9.Lorebook.lorebook(), Triggers: triggersOf(s9.Triggers)}.WithDefaults()
	chars := make([]world.Character, len(s9.Characters))
	for i, c := range s9.Characters {
		c.WorldKey = meta.Key
		chars[i] = c
	}
	per := s9.Persona
	per.Key = "leon"
	per.WorldKey = meta.Key
	cfg := data.DefaultSettings
	for i := range cfg.Connections {
		if cfg.Connections[i].ID == cfg.Slots.Narration {
			cfg.Connections[i].MaxContextTokens = s9.MaxContext
			cfg.Connections[i].MaxHistoryTokens = s9.MaxHistory
			cfg.Connections[i].MaxOutputTokens = s9.MaxOutput
		}
	}
	for i := range cfg.Agents {
		if cfg.Agents[i].AgentType == "options" {
			cfg.Agents[i].Enabled = false
		}
	}
	data.Worlds = []world.World{w}
	data.Characters = chars
	data.Personas = []world.Persona{per}
	data.DefaultSettings = cfg
	envMap := map[string]string{"OPENCODE_GO_API_KEY": "recorded"}
	clk := fixedClock{}
	store, err := memstore.Open(ports.Options{Shipped: data, Clock: clk.Now})
	if err != nil {
		t.Fatal(err)
	}
	model := mock.New()
	wrapped := llm.WithWorkarounds(model)
	models := func(settings.Connection) (ports.Model, error) { return wrapped, nil }
	waiter := newStepWaiter()
	bridge := jobsteps.New(store, models, clk, func(name string) string { return envMap[name] }, slog.New(slog.NewTextHandler(io.Discard, nil)))
	engine := jobs.New(jobspec.Deps{
		Store: bridge.Store(), Model: bridge.Model(), Clock: clk,
		StoryMemory: bridge.StoryMemory(), Ledger: revision.New(nil), Observer: waiter,
	})
	t.Cleanup(engine.Close)
	gameID, err := games.New(store, clk, engine, nil).Create(t.Context(), games.CreateRequest{
		WorldKey: meta.Key, PersonaKey: per.Key,
	})
	if err != nil {
		t.Fatal(err)
	}
	return &proofApp{t: t, store: store, engine: engine, model: model, game: gameID, env: envMap, waiter: waiter}
}

func TestEventNarrationAndRetriggerRequestsMatchGolden(t *testing.T) {
	t.Parallel()
	var s9 s9State
	if err := json.Unmarshal(read(t, "state_s9.json"), &s9); err != nil {
		t.Fatal(err)
	}
	a := newS9ProofApp(t, s9)
	a.model.Queue("narration",
		mock.Reply{Text: s9.Replies[0]},
		mock.Reply{Text: s9.Replies[2]},
		mock.Reply{Text: s9.Replies[4]},
	).Queue("quantifier",
		mock.Reply{Text: s9.Replies[1]},
		mock.Reply{Text: s9.Replies[3]},
		mock.Reply{Text: s9.Replies[5]},
	)

	a.run(s9.Action)
	msgs := a.messages()
	if len(msgs) != 4 || msgs[3].Kind != story.MessageEventNarration {
		t.Fatalf("after action got %d messages, last kind %v", len(msgs), msgs[len(msgs)-1].Kind)
	}
	mainID := msgs[2].ID
	evID := msgs[3].ID

	if rep := a.engine.Delete(t.Context(), a.ref(), evID); rep.Refusal != nil {
		t.Fatalf("Delete event refused: %+v", rep.Refusal)
	}
	if rep := a.engine.Retrigger(t.Context(), a.ref(), mainID); rep.Refusal != nil {
		t.Fatalf("Retrigger refused: %+v", rep.Refusal)
	}
	a.done()

	reqs := a.model.Requests()
	if len(reqs) != 6 {
		t.Fatalf("got %d requests, want 6", len(reqs))
	}
	assertRequestMatchesFixture(t, "event_narration", reqs[2], "narration", "event_narration.request.json")
	assertRequestMatchesFixture(t, "retrigger", reqs[4], "narration", "retrigger.request.json")
}

func (f lorebookFixture) lorebook() world.Lorebook {
	var lb world.Lorebook
	for _, cm := range f.CharacterModes {
		lb.CharacterModes = append(lb.CharacterModes, world.CharacterLoadRule{
			CharacterID: cm.CharacterID, Mode: cm.Mode, Keys: cm.Keys,
		})
	}
	for _, e := range f.Entries {
		lb.Entries = append(lb.Entries, world.LoreEntry{
			Key: e.Key, Name: e.Name, Mode: e.Mode, Keys: e.Keys, Text: e.Text,
		})
	}
	return lb
}

func triggersOf(in []triggerDTO) []world.Trigger {
	triggers := make([]world.Trigger, len(in))
	for i, tr := range in {
		out := world.Trigger{
			Key: tr.Key, Repeat: tr.Repeat, RoomID: tr.RoomID, Loads: tr.Loads, Objective: tr.Objective, After: tr.After,
			Nudge: tr.Nudge, Every: tr.Every,
		}
		if tr.Narration != nil {
			out.Narration = &world.TriggerNarration{Name: tr.Narration.Name, Direction: tr.Narration.NarrationPrompt}
		}
		triggers[i] = out
	}
	return triggers
}

type objectiveDTO struct {
	Key       ident.ObjectiveKey   `json:"key"`
	Direction string               `json:"direction"`
	DoneWhen  string               `json:"done_when"`
	DoneBy    ident.TriggerKey     `json:"done_by"`
	Needs     []ident.ObjectiveKey `json:"needs"`
	Material  []ident.LoreKey      `json:"material"`
}

type objectivesProofState struct {
	World world.WorldMeta `json:"world"`
	Map   struct {
		Overworld world.Map `json:"overworld"`
	} `json:"map"`
	Objectives     []objectiveDTO    `json:"objectives"`
	Lorebook       lorebookFixture   `json:"lorebook"`
	Triggers       []triggerDTO      `json:"triggers"`
	Characters     []world.Character `json:"characters"`
	Persona        world.Persona     `json:"persona"`
	AuthorsNote    string            `json:"authors_note"`
	Action         string            `json:"action"`
	OptionsCommand string            `json:"options_command"`
	Replies        []string          `json:"replies"`
	MaxContext     int               `json:"max_context_tokens"`
	MaxHistory     int               `json:"max_history_tokens"`
	MaxOutput      int               `json:"max_output_tokens"`
}

func newObjectivesProofApp(t *testing.T, st objectivesProofState) *proofApp {
	t.Helper()
	data, err := datafiles.LoadShipped(os.DirFS(dataDir))
	if err != nil {
		t.Fatal(err)
	}
	meta := st.World
	meta.Map = st.Map.Overworld
	objs := make([]world.Objective, len(st.Objectives))
	for i, o := range st.Objectives {
		objs[i] = world.Objective{
			Key: o.Key, Direction: o.Direction, DoneWhen: o.DoneWhen, DoneBy: o.DoneBy, Needs: o.Needs, Material: o.Material,
		}
	}
	w := world.World{
		WorldMeta: meta, Objectives: objs, Lorebook: st.Lorebook.lorebook(), Triggers: triggersOf(st.Triggers),
	}.WithDefaults()
	chars := make([]world.Character, len(st.Characters))
	for i, c := range st.Characters {
		c.WorldKey = meta.Key
		chars[i] = c
	}
	per := st.Persona
	per.Key = "leon"
	per.WorldKey = meta.Key
	cfg := data.DefaultSettings
	for i := range cfg.Connections {
		if cfg.Connections[i].ID == cfg.Slots.Narration || cfg.Connections[i].ID == cfg.Slots.Quantifier {
			cfg.Connections[i].MaxContextTokens = st.MaxContext
			cfg.Connections[i].MaxHistoryTokens = st.MaxHistory
			cfg.Connections[i].MaxOutputTokens = st.MaxOutput
		}
	}
	data.Worlds = []world.World{w}
	data.Characters = chars
	data.Personas = []world.Persona{per}
	data.DefaultSettings = cfg
	envMap := map[string]string{"OPENCODE_GO_API_KEY": "recorded"}
	clk := fixedClock{}
	store, err := memstore.Open(ports.Options{Shipped: data, Clock: clk.Now})
	if err != nil {
		t.Fatal(err)
	}
	model := mock.New()
	wrapped := llm.WithWorkarounds(model)
	models := func(settings.Connection) (ports.Model, error) { return wrapped, nil }
	waiter := newStepWaiter()
	bridge := jobsteps.New(store, models, clk, func(name string) string { return envMap[name] }, slog.New(slog.NewTextHandler(io.Discard, nil)))
	engine := jobs.New(jobspec.Deps{
		Store: bridge.Store(), Model: bridge.Model(), Clock: clk,
		StoryMemory: bridge.StoryMemory(), Ledger: revision.New(nil), Observer: waiter,
	})
	t.Cleanup(engine.Close)
	gameID, err := games.New(store, clk, engine, nil).Create(t.Context(), games.CreateRequest{
		WorldKey: meta.Key, PersonaKey: per.Key,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Update(t.Context(), gameID, func(tx ports.GameTx) error {
		g, err := tx.Game()
		if err != nil {
			return err
		}
		g.Settings.AuthorsNote = st.AuthorsNote
		return tx.UpdateGameSettings(g.DisplayName, g.Settings)
	}); err != nil {
		t.Fatal(err)
	}
	return &proofApp{t: t, store: store, engine: engine, model: model, game: gameID, env: envMap, waiter: waiter}
}

func TestObjectiveNarrationQuantifierAndOptionsRequestsMatchGolden(t *testing.T) {
	t.Parallel()
	var st objectivesProofState
	if err := json.Unmarshal(read(t, "state_objectives.json"), &st); err != nil {
		t.Fatal(err)
	}
	a := newObjectivesProofApp(t, st)
	a.model.Queue("narration", mock.Reply{Text: st.Replies[0]}).
		Queue("quantifier", mock.Reply{Text: st.Replies[1]}).
		Queue("options", mock.Reply{Text: st.Replies[2]})

	a.run(st.Action)
	a.run(st.OptionsCommand)

	if got := len(a.model.Requests()); got != 4 {
		t.Fatalf("got %d requests, want 4", got)
	}
	assertRecorded(t, a, "narration", map[int]string{0: "objective_narration"})
	assertRecorded(t, a, "quantifier", map[int]string{0: "objective_quantifier"})
	assertRecorded(t, a, "objective_check", map[int]string{0: "objective_check"})
	assertRecorded(t, a, "options", map[int]string{0: "objective_options"})
}
