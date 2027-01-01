package jobsteps_test

import (
	"context"
	"errors"
	"runtime"
	"slices"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/jobs"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/jobsteps"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/gate"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

type fataler interface {
	Fatal(args ...any)
	Fatalf(format string, args ...any)
}

type dockRefModel struct {
	offered     []string
	failureText string
}

type dockEnv struct {
	store  ports.Store
	model  *mock.Model
	eng    jobspec.Engine
	gid    ident.GameID
	gameID jobspec.GameID
	ref    jobspec.GameRef
	want   dockRefModel
}

func newDockEnv(t *testing.T, rt fataler, alwaysOn bool) *dockEnv {
	t.Helper()
	shipped := storetest.DefaultShipped()
	shipped.Worlds[0].Scenarios[0].StartingRoomID = "yard"
	shipped.DefaultSettings.Slots.Impersonate = "conn-main"
	shipped.DefaultSettings.Slots.Options = "conn-main"
	shipped.DefaultSettings.Agents = []settings.Agent{
		{Name: "quantifier", AgentType: "quantifier", Enabled: true},
		{Name: "options", AgentType: "options", Enabled: true},
	}
	clock := storetest.NewClock(storetest.BaseTime())
	st, err := memstore.Open(ports.Options{Shipped: shipped, Clock: clock.Now})
	if err != nil {
		rt.Fatal(err)
	}
	ctx := context.Background()
	gs := storetest.SampleGameSettings()
	// The model counts no event Narration, and the World of the fixtures has one that can come.
	gs.Events = story.EventsManual
	gs.OptionsAlwaysOn = alwaysOn
	gid, err := st.CreateGame(ctx, story.NewGame{
		WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "dock-g1", DisplayName: "Dock G1", Settings: gs,
	})
	if err != nil {
		rt.Fatal(err)
	}
	m := mock.New()
	b := jobsteps.New(st, func(settings.Connection) (ports.Model, error) { return m, nil }, clock, func(string) string { return "" }, nil)
	eng := jobs.New(jobspec.Deps{Store: b.Store(), Model: b.Model(), Clock: clock})
	gameID := gid
	return &dockEnv{
		store: st, model: m, eng: eng, gid: gid, gameID: gameID,
		ref: jobspec.GameRef{Kind: jobspec.NamesGame, Game: gameID},
	}
}

func (d *dockEnv) waitIdle(rt fataler) {
	ctx := context.Background()
	for d.eng.Status(ctx, d.gameID).Busy {
		runtime.Gosched()
	}
	_ = rt
}

func (d *dockEnv) setOptionsAgent(rt *rapid.T, enabled bool) {
	ctx := context.Background()
	cfg, err := d.store.Settings(ctx)
	if err != nil {
		rt.Fatal(err)
	}
	for i := range cfg.Agents {
		if cfg.Agents[i].AgentType == "options" {
			cfg.Agents[i].Enabled = enabled
		}
	}
	if err := d.store.SaveSettings(ctx, cfg); err != nil {
		rt.Fatal(err)
	}
}

func (d *dockEnv) queueOptionsOutcome(mode string, set []string) (expectOK bool, expectFail string) {
	switch mode {
	case "ok":
		var b strings.Builder
		for _, item := range set {
			b.WriteString("<Option>" + item + "</Option>\n")
		}
		d.model.Queue("options", mock.Reply{Text: b.String()})
		return true, ""
	case "parse_fail":
		d.model.Queue("options", mock.Reply{Text: "not valid options"}, mock.Reply{Text: "still not valid"})
		return false, "Options generation failed."
	case "cut":
		d.model.Queue("options",
			mock.Reply{Text: "<Option>Cut A</Option>", Cut: true},
			mock.Reply{Text: "<Option>Cut B</Option>", Cut: true},
		)
		return false, "Options generation failed: answer limit reached."
	default:
		d.model.Queue("options", mock.Reply{Err: errors.New("boom")}, mock.Reply{Err: errors.New("boom")})
		return false, "Options generation failed."
	}
}

func (d *dockEnv) assertDock(rt fataler, step string) {
	ctx := context.Background()
	got, err := d.store.Dock(ctx, d.gid)
	if err != nil {
		rt.Fatalf("%s: Dock read error: %v", step, err)
	}
	gotEmpty := len(got.Offered) == 0
	wantEmpty := len(d.want.offered) == 0
	if gotEmpty != wantEmpty || (!wantEmpty && !slices.Equal(got.Offered, d.want.offered)) {
		rt.Fatalf("%s: dock Offered = %#v, want %#v", step, got.Offered, d.want.offered)
	}
	gotFail := ""
	if got.Failure != nil {
		gotFail = got.Failure.Line
	}
	if gotFail != d.want.failureText {
		rt.Fatalf("%s: dock Failure = %q (raw=%v), want %q", step, gotFail, got.Failure, d.want.failureText)
	}
}

func (d *dockEnv) waitForCall(rt *rapid.T, kind string, after int) {
	ctx := context.Background()
	for {
		reqs := d.model.Requests()
		count := 0
		for _, req := range reqs {
			if mock.KindOf(req) == kind {
				count++
			}
		}
		if count > after {
			return
		}
		if !d.eng.Status(ctx, d.gameID).Busy {
			dock, _ := d.store.Dock(ctx, d.gameID)
			rt.Fatalf("game went idle before %s call started (dock=%+v, fail=%v)", kind, dock, func() any {
				l, ok := d.eng.Failure(ctx, d.gameID)
				if !ok {
					return nil
				}
				return l
			}())
		}
		runtime.Gosched()
	}
}

func (d *dockEnv) countCalls(kind string) int {
	count := 0
	for _, req := range d.model.Requests() {
		if mock.KindOf(req) == kind {
			count++
		}
	}
	return count
}

func TestRapidDockReferenceMachine(t *testing.T) {
	t.Parallel()
	gate.FullRapid(t)
	var totalSteps int
	rapid.Check(t, func(rt *rapid.T) {
		alwaysOn := rapid.Bool().Draw(rt, "alwaysOn")
		env := newDockEnv(t, rt, alwaysOn)
		defer func() {
			env.eng.Close()
			_ = env.store.Close()
		}()

		ctx := context.Background()
		env.assertDock(rt, "init")

		ops := []string{
			"action_ok", "action_fail", "options_cmd", "options_no_agent",
			"retry", "impersonate", "stop_main", "stop_tail", "stop_idle",
			"swipe", "delete", "edit_last_narr", "edit_earlier_or_input",
		}
		optModes := []string{"ok", "parse_fail", "cut", "transport_err"}
		steps := rapid.IntRange(10, 22).Draw(rt, "steps")
		for i := range steps {
			op := rapid.SampledFrom(ops).Draw(rt, "op")
			msgs, err := env.store.Story(ctx, env.gid)
			if err != nil {
				rt.Fatal(err)
			}
			last := msgs[len(msgs)-1]
			set := []string{"Opt A", "Opt B"}
			if i%2 == 1 {
				set = []string{"Opt C"}
			}

			switch op {
			case "action_ok":
				env.setOptionsAgent(rt, true)
				env.model.Queue("narration", mock.Reply{Text: "New scene."})
				env.model.Queue("quantifier", mock.Reply{Text: `{"characters_present":[],"movement":{"destination":null}}`})
				ok, failText := false, ""
				if alwaysOn {
					mode := rapid.SampledFrom(optModes).Draw(rt, "tail_mode")
					ok, failText = env.queueOptionsOutcome(mode, set)
				}
				if r := env.eng.Send(ctx, env.ref, jobspec.Action{Kind: jobspec.Typed, Text: "look"}); r.Refusal != nil {
					rt.Fatalf("action_ok refused: %+v", r.Refusal)
				}
				env.waitIdle(rt)
				if alwaysOn {
					if ok {
						env.want = dockRefModel{offered: set}
					} else {
						env.want = dockRefModel{failureText: failText}
					}
				} else {
					env.want = dockRefModel{}
				}
			case "action_fail":
				env.model.Queue("narration", mock.Reply{Err: errors.New("narr down")})
				if r := env.eng.Send(ctx, env.ref, jobspec.Action{Kind: jobspec.Typed, Text: "look"}); r.Refusal != nil {
					rt.Fatalf("action_fail refused: %+v", r.Refusal)
				}
				env.waitIdle(rt)
				// Failed Narration before save keeps both Offered and Options failure.
			case "options_cmd":
				env.setOptionsAgent(rt, true)
				mode := rapid.SampledFrom(optModes).Draw(rt, "opts_mode")
				ok, failText := env.queueOptionsOutcome(mode, set)
				if r := env.eng.Send(ctx, env.ref, jobspec.Action{Kind: jobspec.Options, Text: "careful"}); r.Refusal != nil {
					rt.Fatalf("options_cmd refused: %+v", r.Refusal)
				}
				env.waitIdle(rt)
				if ok {
					env.want = dockRefModel{offered: set}
				} else {
					env.want.failureText = failText
				}
			case "options_no_agent":
				env.setOptionsAgent(rt, false)
				if r := env.eng.Send(ctx, env.ref, jobspec.Action{Kind: jobspec.Options}); r.Refusal != nil {
					rt.Fatalf("options_no_agent refused: %+v", r.Refusal)
				}
				env.waitIdle(rt)
				env.want.failureText = "Options agent is not available."
				env.setOptionsAgent(rt, true)
			case "retry":
				env.setOptionsAgent(rt, true)
				if last.Kind == story.MessageTypedInput {
					continue
				}
				env.model.Queue("narration", mock.Reply{Text: "Retried text."})
				env.model.Queue("quantifier", mock.Reply{Text: `{"characters_present":[],"movement":{"destination":null}}`})
				ok, failText := false, ""
				if alwaysOn && (last.Kind == story.MessageNarration || last.Kind == story.MessageOpeningNarration || last.Kind == story.MessageEventNarration) {
					mode := rapid.SampledFrom(optModes).Draw(rt, "retry_opts")
					ok, failText = env.queueOptionsOutcome(mode, set)
				}
				if r := env.eng.Retry(ctx, env.ref, jobspec.MessageID(last.ID)); r.Refusal != nil {
					rt.Fatalf("retry refused: %+v", r.Refusal)
				}
				env.waitIdle(rt)
				switch {
				case last.Kind == story.MessageImpersonateInput:
					// Impersonate retry leaves dock unchanged.
				case alwaysOn && ok:
					env.want = dockRefModel{offered: set}
				case alwaysOn:
					env.want = dockRefModel{failureText: failText}
				default:
					env.want = dockRefModel{}
				}
			case "impersonate":
				env.model.Queue("narration", mock.Reply{Text: "I wait quietly."})
				env.model.Queue("quantifier", mock.Reply{Text: `{"characters_present":[],"movement":{"destination":null}}`})
				if r := env.eng.Send(ctx, env.ref, jobspec.Action{Kind: jobspec.Impersonate}); r.Refusal != nil {
					rt.Fatalf("impersonate refused: %+v", r.Refusal)
				}
				env.waitIdle(rt)
				// Impersonate leaves Offered and Options failure unchanged.
			case "stop_main":
				before := env.countCalls("narration")
				gate := make(chan struct{})
				env.model.Queue("narration", mock.Reply{Text: "Held narr.", Gate: gate})
				if r := env.eng.Send(ctx, env.ref, jobspec.Action{Kind: jobspec.Typed, Text: "hold"}); r.Refusal != nil {
					close(gate)
					rt.Fatalf("stop_main send refused: %+v", r.Refusal)
				}
				env.waitForCall(rt, "narration", before)
				if r := env.eng.Stop(ctx, env.ref); r.Refusal != nil {
					close(gate)
					rt.Fatalf("stop_main Stop refused: %+v", r.Refusal)
				}
				close(gate)
				env.want.failureText = ""
			case "stop_tail":
				if !alwaysOn {
					continue
				}
				env.setOptionsAgent(rt, true)
				before := env.countCalls("options")
				gate := make(chan struct{})
				env.model.Queue("narration", mock.Reply{Text: "Scene before tail stop."})
				env.model.Queue("quantifier", mock.Reply{Text: `{"characters_present":[],"movement":{"destination":null}}`})
				env.model.Queue("options", mock.Reply{Text: "<Option>Late tail</Option>", Gate: gate})
				if r := env.eng.Send(ctx, env.ref, jobspec.Action{Kind: jobspec.Typed, Text: "tail"}); r.Refusal != nil {
					close(gate)
					rt.Fatalf("stop_tail send refused: %+v", r.Refusal)
				}
				env.waitForCall(rt, "options", before)
				if r := env.eng.Stop(ctx, env.ref); r.Refusal != nil {
					close(gate)
					rt.Fatalf("stop_tail Stop refused: %+v", r.Refusal)
				}
				close(gate)
				// Narration already cleared the dock; Stop cleared any Options failure.
				env.want = dockRefModel{}
			case "stop_idle":
				if r := env.eng.Stop(ctx, env.ref); r.Refusal != nil {
					rt.Fatalf("stop_idle refused: %+v", r.Refusal)
				}
				env.want.failureText = ""
			case "swipe":
				if len(last.Swipes) < 2 {
					continue
				}
				next := ((last.ActiveSwipeIndex + 1) % len(last.Swipes)) + 1
				if r := env.eng.SwitchSwipe(ctx, env.ref, jobspec.MessageID(last.ID), next); r.Refusal != nil {
					rt.Fatalf("swipe refused: %+v", r.Refusal)
				}
				env.want = dockRefModel{}
			case "delete":
				if len(msgs) < 2 {
					continue
				}
				if r := env.eng.Delete(ctx, env.ref, jobspec.MessageID(last.ID)); r.Refusal != nil {
					rt.Fatalf("delete refused: %+v", r.Refusal)
				}
				env.want = dockRefModel{}
			case "edit_last_narr":
				if last.Kind != story.MessageNarration && last.Kind != story.MessageOpeningNarration && last.Kind != story.MessageEventNarration {
					continue
				}
				if r := env.eng.Edit(ctx, env.ref, jobspec.MessageID(last.ID), "Edited narration."); r.Refusal != nil {
					rt.Fatalf("edit_last_narr refused: %+v", r.Refusal)
				}
				env.want.offered = nil
			case "edit_earlier_or_input":
				target := last
				if last.Kind != story.MessageTypedInput && len(msgs) >= 2 {
					target = msgs[0]
				} else if last.Kind != story.MessageTypedInput {
					continue
				}
				if r := env.eng.Edit(ctx, env.ref, jobspec.MessageID(target.ID), "Edited other."); r.Refusal != nil {
					rt.Fatalf("edit_earlier_or_input refused: %+v", r.Refusal)
				}
			}

			totalSteps++
			env.assertDock(rt, op)
		}
	})
	if totalSteps == 0 {
		t.Fatal("rapid dock machine ran 0 steps")
	}
}
