package promptproof_test

import (
	"encoding/json"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const (
	mockNarrationReply   = "[MockNarration] look around"
	mockQuantifierReply  = "[Continuation: <CurrentRoom>]"
	mockImpersonateReply = "[MockNarration] <CharacterCards>"
	mockOptionsReply     = "<Option>Option one from the mock.</Option>\n" +
		"<Option>Option two from the mock.</Option>\n" +
		"<Option>Option three from the mock.</Option>"
)

func configureMockConnection(t *testing.T, a *proofApp) {
	t.Helper()
	ctx := t.Context()
	cfg, err := a.store.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Connections = []settings.Connection{{
		ID:               "mock-conn",
		Name:             "mock-conn",
		Provider:         settings.ProviderMock,
		Model:            "mock",
		MaxContextTokens: 32768,
	}}
	cfg.Slots = settings.ConnectionSlots{
		Narration:  "mock-conn",
		Quantifier: "mock-conn",
	}
	if err := a.store.SaveSettings(ctx, cfg); err != nil {
		t.Fatal(err)
	}
}

func assertMessagesMatchFixture(t *testing.T, name string, got ports.ModelRequest, wantKind, fixture string) {
	t.Helper()
	var want recorded
	if err := json.Unmarshal(read(t, fixture), &want); err != nil {
		t.Fatal(err)
	}
	if mock.KindOf(got) != wantKind {
		t.Fatalf("%s: call kind is %s, want %s", name, mock.KindOf(got), wantKind)
	}
	assertMessagesMatch(t, name, got.Messages, want)
}

func TestAllShippedPresetsMatchGolden(t *testing.T) {
	t.Parallel()
	cases := []struct {
		label string
		// others names the case whose fixtures the calls other than the narrator share.
		others      string
		mode        world.NarratorMode
		perspective world.Perspective
		tense       world.Tense
		system      ident.PresetID
		quantifier  ident.PresetID
		impersonate ident.PresetID
		options     ident.PresetID
	}{
		{
			label:       "novel",
			others:      "novel",
			mode:        world.ModeNovel,
			perspective: world.PerspectiveThird,
			tense:       world.TensePast,
			system:      "system_default",
			quantifier:  "quantifier_default",
			impersonate: "impersonate_default",
			options:     "options_default",
		},
		{
			label:       "if",
			others:      "if",
			mode:        world.ModeInteractiveFiction,
			perspective: world.PerspectiveSecond,
			tense:       world.TensePresent,
			system:      "system_if_default",
			quantifier:  "quantifier_default",
			impersonate: "impersonate_if_default",
			options:     "options_if_default",
		},
		{
			label:       "if_plain",
			others:      "if",
			mode:        world.ModeInteractiveFiction,
			perspective: world.PerspectiveSecond,
			tense:       world.TensePresent,
			system:      "system_if_plain",
			quantifier:  "quantifier_default",
			impersonate: "impersonate_if_default",
			options:     "options_if_default",
		},
	}

	for _, tc := range cases {
		t.Run(tc.label, func(t *testing.T) {
			t.Parallel()
			a := newProofApp(t, state{World: "death_flag", Persona: "leon_blackwood"})
			configureMockConnection(t, a)
			gs := story.GameSettings{
				NarratorMode: tc.mode,
				Perspective:  tc.perspective,
				Tense:        tc.tense,
				Presets: settings.ModePresetBundle{
					System:      tc.system,
					Quantifier:  tc.quantifier,
					Impersonate: tc.impersonate,
					Options:     tc.options,
				},
			}
			gid, err := games.New(a.store, fixedClock{}, nil, nil).Create(t.Context(), games.CreateRequest{
				WorldKey: "death_flag", PersonaKey: "leon_blackwood",
				DisplayName: "Preset Proof " + tc.label, Settings: &gs,
			})
			if err != nil {
				t.Fatal(err)
			}
			a.game = gid

			a.model.Queue("narration", mock.Reply{Text: mockNarrationReply}, mock.Reply{Text: mockImpersonateReply}).
				Queue("quantifier", mock.Reply{Text: mockQuantifierReply}, mock.Reply{Text: mockQuantifierReply}, mock.Reply{Text: mockQuantifierReply}, mock.Reply{Text: mockQuantifierReply}).
				Queue("options", mock.Reply{Text: mockOptionsReply}, mock.Reply{Text: mockOptionsReply})

			a.run("look around")
			a.run("/impersonate")
			a.run("/options")

			gs.Presets.Options = "options_roadway_domains"
			if err := a.store.Update(t.Context(), gid, func(tx ports.GameTx) error {
				return tx.UpdateGameSettings("Preset Proof "+tc.label, gs)
			}); err != nil {
				t.Fatal(err)
			}
			a.run("/options")

			reqs := a.model.Requests()
			var narrs, quants, opts []ports.ModelRequest
			for _, req := range reqs {
				switch mock.KindOf(req) {
				case "narration":
					narrs = append(narrs, req)
				case "quantifier":
					quants = append(quants, req)
				case "options":
					opts = append(opts, req)
				}
			}
			if len(narrs) != 2 || len(quants) < 1 || len(opts) != 2 {
				t.Fatalf("%s: got %d narration, %d quantifier, %d options calls (total %d)", tc.label, len(narrs), len(quants), len(opts), len(reqs))
			}
			assertMessagesMatchFixture(t, tc.label+"_system", narrs[0], "narration", "preset_"+tc.label+"_system.request.json")
			assertMessagesMatchFixture(t, tc.label+"_quantifier", quants[0], "quantifier", "preset_"+tc.others+"_quantifier.request.json")
			assertMessagesMatchFixture(t, tc.label+"_impersonate", narrs[1], "narration", "preset_"+tc.others+"_impersonate.request.json")
			assertMessagesMatchFixture(t, tc.label+"_options_default", opts[0], "options", "preset_"+tc.others+"_options_default.request.json")
			assertMessagesMatchFixture(t, tc.label+"_options_roadway_domains", opts[1], "options", "preset_"+tc.others+"_options_roadway_domains.request.json")
		})
	}
}
