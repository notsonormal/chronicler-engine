package jobsteps_test

import (
	"context"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/jobs"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/jobsteps"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func TestPresetSamplersAndConnectionMaxOutputTokensReachModelCalls(t *testing.T) {
	t.Parallel()
	shipped := storetest.DefaultShipped()
	shipped.Worlds[0].Scenarios[0].StartingRoomID = "yard"
	shipped.DefaultSettings.Connections = []settings.Connection{
		{ID: "conn-narr", Name: "Narr", Provider: settings.ProviderMock, Model: "m-n", MaxContextTokens: 65536, MaxOutputTokens: 10000},
		{ID: "conn-quant", Name: "Quant", Provider: settings.ProviderMock, Model: "m-q", MaxContextTokens: 65536, MaxOutputTokens: 9000},
		{ID: "conn-opt", Name: "Opt", Provider: settings.ProviderMock, Model: "m-o", MaxContextTokens: 65536, MaxOutputTokens: 8000},
	}
	shipped.DefaultSettings.Slots = settings.ConnectionSlots{
		Narration:   "conn-narr",
		Quantifier:  "conn-quant",
		Impersonate: "conn-narr",
		Options:     "conn-opt",
	}
	shipped.DefaultSettings.Agents = []settings.Agent{
		{Name: "quantifier", AgentType: "quantifier", Enabled: true},
		{Name: "options", AgentType: "options", Enabled: true},
	}

	ctx := context.Background()
	clock := storetest.NewClock(storetest.BaseTime())
	st, err := memstore.Open(ports.Options{Shipped: shipped, Clock: clock.Now})
	storetest.WantOK(t, "memstore.Open", err)
	t.Cleanup(func() { _ = st.Close() })

	sysTemp, sysTopP, quantTemp, optTemp := 0.3, 0.85, 0.5, 0.7
	both := []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}
	for _, p := range []preset.Preset{
		{
			ID: "sys-tuned", Name: "Sys Tuned", Type: preset.System, Role: "Narrate.", AllowedModes: both,
			Parameters: preset.GenerationParameters{
				Temperature: &sysTemp,
				TopP:        &sysTopP,
				Custom:      map[string]any{"top_k": float64(40)},
			},
		},
		{
			ID: "quant-tuned", Name: "Quant Tuned", Type: preset.Quantifier, Role: "Quantify.", AllowedModes: both,
			Parameters: preset.GenerationParameters{Temperature: &quantTemp},
		},
		{
			ID: "opt-tuned", Name: "Opt Tuned", Type: preset.Options, Role: "Offer options.", AllowedModes: both,
			Parameters: preset.GenerationParameters{Temperature: &optTemp},
		},
	} {
		storetest.WantOK(t, "SavePreset "+string(p.ID), st.SavePreset(ctx, p))
	}

	gs := storetest.SampleGameSettings()
	gs.Presets.System = "sys-tuned"
	gs.Presets.Quantifier = "quant-tuned"
	gs.Presets.Options = "opt-tuned"
	gid, err := st.CreateGame(ctx, story.NewGame{
		WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-params", DisplayName: "Params", Settings: gs,
	})
	storetest.WantOK(t, "CreateGame", err)

	m := mock.New()
	m.Queue("narration", mock.Reply{Text: "You look around."})
	m.Queue("quantifier", mock.Reply{Text: `{"characters_present":[],"movement":{"destination":null}}`})
	m.Queue("options", mock.Reply{Text: "<Option>Wait</Option>"})

	b := jobsteps.New(st, func(settings.Connection) (ports.Model, error) { return m, nil }, clock, func(string) string { return "" }, nil)
	eng := jobs.New(jobspec.Deps{Store: b.Store(), Model: b.Model(), Clock: clock})
	t.Cleanup(eng.Close)

	ref := jobspec.GameRef{Kind: jobspec.NamesGame, Game: gid}
	env := &dockEnv{store: st, model: m, eng: eng, gid: gid, gameID: gid, ref: ref}
	if r := eng.Send(ctx, ref, jobspec.Action{Kind: jobspec.Typed, Text: "look"}); r.Refusal != nil {
		t.Fatalf("Send look refused: %+v", r.Refusal)
	}
	env.waitIdle(t)
	if r := eng.Send(ctx, ref, jobspec.Action{Kind: jobspec.Options}); r.Refusal != nil {
		t.Fatalf("Send /options refused: %+v", r.Refusal)
	}
	env.waitIdle(t)

	byKind := map[string]ports.ModelRequest{}
	for _, req := range m.Requests() {
		byKind[mock.KindOf(req)] = req
	}
	for _, tc := range []struct {
		kind      string
		maxTokens int
		temp      float64
		topP      *float64
		topK      any
		gameID    ident.GameID
	}{
		{"narration", 10000, 0.3, &sysTopP, float64(40), gid},
		{"quantifier", 9000, 0.5, nil, nil, gid},
		{"options", 8000, 0.7, nil, nil, gid},
	} {
		req, ok := byKind[tc.kind]
		if !ok {
			t.Fatalf("missing %s request", tc.kind)
		}
		if req.MaxTokens != tc.maxTokens {
			t.Errorf("%s MaxTokens = %d, want %d", tc.kind, req.MaxTokens, tc.maxTokens)
		}
		if req.Temperature == nil || *req.Temperature != tc.temp {
			t.Errorf("%s Temperature = %v, want %v", tc.kind, req.Temperature, tc.temp)
		}
		if tc.topP == nil && req.TopP != nil {
			t.Errorf("%s TopP = %v, want nil", tc.kind, req.TopP)
		}
		if tc.topP != nil && (req.TopP == nil || *req.TopP != *tc.topP) {
			t.Errorf("%s TopP = %v, want %v", tc.kind, req.TopP, *tc.topP)
		}
		if req.Custom["top_k"] != tc.topK {
			t.Errorf("%s Custom[top_k] = %v, want %v", tc.kind, req.Custom["top_k"], tc.topK)
		}
		if req.GameID != tc.gameID {
			t.Errorf("%s GameID = %d, want %d", tc.kind, req.GameID, tc.gameID)
		}
	}
}
