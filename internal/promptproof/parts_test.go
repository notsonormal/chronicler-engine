package promptproof_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/objectivecheck"
	"github.com/notsonormal/chronicler-engine/internal/application/options"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func assertPartsJoinIntoMessages(t *testing.T, name string, built prompt.Built) {
	t.Helper()
	if len(built.Messages) == 0 {
		t.Fatalf("%s: expected non-empty Built.Messages", name)
	}
	if len(built.Parts) == 0 {
		t.Fatalf("%s: expected non-empty Built.Parts", name)
	}
	joined := make([]strings.Builder, len(built.Messages))
	partRunesByMsg := make([]int, len(built.Messages))
	prevMsg := 0
	for i, p := range built.Parts {
		if p.Message < 0 || p.Message >= len(built.Messages) {
			t.Fatalf("%s: part %d (%s) has Message=%d out of range [0, %d)", name, i, p.Kind, p.Message, len(built.Messages))
		}
		if p.Message < prevMsg {
			t.Fatalf("%s: part %d (%s) has Message=%d out of order after %d", name, i, p.Kind, p.Message, prevMsg)
		}
		prevMsg = p.Message
		joined[p.Message].WriteString(p.Text)
		partRunesByMsg[p.Message] += utf8.RuneCountInString(p.Text)
	}
	for i, msg := range built.Messages {
		if got := joined[i].String(); got != msg.Text {
			t.Fatalf("%s: message %d (%s) joined parts != Built.Messages[%d].Text at %s", name, i, msg.Role, i, firstDifference(got, msg.Text))
		}
		if wantRunes := utf8.RuneCountInString(msg.Text); partRunesByMsg[i] != wantRunes {
			t.Fatalf("%s: message %d (%s) rune sum = %d, want %d", name, i, msg.Role, partRunesByMsg[i], wantRunes)
		}
	}
}

func assembleProofAppPrompt(
	t *testing.T,
	a *proofApp,
	presetType preset.Type,
	setup func(n *prompt.Narration, w world.World, rows []story.Row, st story.SwipeState, vars preset.Vars),
) prompt.Built {
	t.Helper()
	ctx := t.Context()
	g, err := a.store.Game(ctx, a.game)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := a.store.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	w, err := a.store.World(ctx, g.WorldKey)
	if err != nil {
		t.Fatal(err)
	}
	chars, err := a.store.Characters(ctx, g.WorldKey)
	if err != nil {
		t.Fatal(err)
	}
	w.Characters = chars
	persona, err := a.store.Persona(ctx, g.PersonaKey)
	if err != nil {
		t.Fatal(err)
	}
	msgs, err := a.store.Story(ctx, a.game)
	if err != nil || len(msgs) == 0 {
		t.Fatalf("Story: len=%d err=%v", len(msgs), err)
	}
	mem, err := a.store.MemoryEntries(ctx, a.game)
	if err != nil {
		t.Fatal(err)
	}
	cards, err := a.store.CardChanges(ctx, a.game)
	if err != nil {
		t.Fatal(err)
	}
	chosen, err := a.store.Preset(ctx, g.Settings.Presets.Preset(presetType))
	if err != nil {
		t.Fatal(err)
	}
	conn, ok := cfg.SlotConnection(presetType)
	if !ok {
		t.Fatalf("missing connection slot for %s", presetType)
	}

	last := msgs[len(msgs)-1]
	state := last.Swipes[last.ActiveSwipeIndex].State
	rows := story.Rows(msgs)
	history := make([]prompt.HistoryMessage, len(rows))
	for i, row := range rows {
		role := ports.RoleUser
		if story.IsNarrationKind(row.Kind) {
			role = ports.RoleAssistant
		}
		history[i] = prompt.HistoryMessage{ID: row.ID, Role: role, Text: row.Text}
	}
	var present []world.Character
	for _, id := range state.CharactersPresent {
		if ch, found := w.Character(id); found {
			present = append(present, ch)
		}
	}
	var nudges []string
	for _, tr := range rules.DueNudges(state, w, g.Settings.Nudges) {
		nudges = append(nudges, tr.Nudge)
	}
	var startPremise string
	if open := msgs[0]; open.ActiveSwipeIndex >= 0 && open.ActiveSwipeIndex < len(open.Swipes) {
		startPremise = open.Swipes[open.ActiveSwipeIndex].StartPremise
	}

	n := prompt.Narration{
		World:                   w,
		Persona:                 persona,
		Perspective:             string(g.Settings.Perspective),
		Tense:                   string(g.Settings.Tense),
		Room:                    func() world.Room { r, _ := state.Room(w.Map); return r }(),
		Present:                 present,
		StartPremise:            startPremise,
		History:                 history,
		AuthorsNote:             g.Settings.AuthorsNote,
		ObjectiveProgress:       state.Objectives,
		Nudges:                  nudges,
		MemoryEntries:           mem,
		CardChanges:             cards,
		LoadedEntries:           story.CloneSwipeState(state).LoadedEntries,
		HeldByRepeatingTriggers: state.HeldByRepeatingTriggers,
		Preset:                  chosen,
	}
	vars := preset.NewVars(persona.Name)
	vars.PersonaDescription = persona.Description
	vars.PersonaPersonality = persona.Personality
	vars.PersonaBackground = persona.Scenario
	vars.NarrativePerspective = string(g.Settings.Perspective)
	vars.NarrativeTense = string(g.Settings.Tense)
	if setup != nil {
		setup(&n, w, rows, state, vars)
	}

	budget := prompt.BudgetOf(conn)
	var reserved prompt.ReservedCut
	if n.Options != nil || n.ObjectiveCheck != "" {
		reserved = prompt.ReserveCutWithin(n, budget, story.FirstUncovered(mem, rows))
	} else {
		reserved = prompt.ReserveCut(n, budget)
	}
	built, err := prompt.AssembleWithCut(n, budget, reserved)
	if err != nil {
		t.Fatalf("AssembleWithCut: %v", err)
	}
	return built
}

func TestPromptproofGamesPartsJoinIntoMessages(t *testing.T) {
	t.Parallel()

	t.Run("death_flag_novel_modes", func(t *testing.T) {
		t.Parallel()
		var st state
		if err := json.Unmarshal(read(t, "state_death_flag.json"), &st); err != nil {
			t.Fatal(err)
		}
		a := newProofApp(t, st)

		narrationBuilt := assembleProofAppPrompt(t, a, preset.System, func(n *prompt.Narration, w world.World, rows []story.Row, _ story.SwipeState, _ preset.Vars) {
			n.Action = st.Action
			nextID := rows[len(rows)-1].ID + 1
			n.History = append(n.History, prompt.HistoryMessage{ID: nextID, Role: ports.RoleUser, Text: st.Action})
			n.LoadedEntries.RecordMatchesAt(w.Lorebook, w.Characters, st.Action, nextID)
		})
		assertPartsJoinIntoMessages(t, "death_flag_narration", narrationBuilt)
		assertRequestMatchesFixture(t, "death_flag_narration_parts", ports.ModelRequest{
			Purpose:   "narration",
			Messages:  prompt.RemoveImages(narrationBuilt.Messages),
			MaxTokens: narrationBuilt.MaxTokens,
		}, "narration", "narration.request.json")

		a.model.Queue("narration", mock.Reply{Text: string(read(t, "narration.response.txt"))}).
			Queue("quantifier", mock.Reply{Text: string(read(t, "quantifier.response.txt"))})
		a.run(st.Action)

		impBuilt := assembleProofAppPrompt(t, a, preset.Impersonate, func(n *prompt.Narration, w world.World, rows []story.Row, _ story.SwipeState, _ preset.Vars) {
			n.Impersonate = true
			n.Action = "Speak carefully."
			n.LoadedEntries.RecordMatchesAt(w.Lorebook, w.Characters, n.Action, rows[len(rows)-1].ID)
		})
		assertPartsJoinIntoMessages(t, "death_flag_impersonate", impBuilt)

		optBuilt := assembleProofAppPrompt(t, a, preset.Options, func(n *prompt.Narration, _ world.World, _ []story.Row, _ story.SwipeState, _ preset.Vars) {
			n.Options = &prompt.Options{Count: options.Count(n.Preset)}
		})
		assertPartsJoinIntoMessages(t, "death_flag_options", optBuilt)
		assertRequestMatchesFixture(t, "death_flag_options_parts", ports.ModelRequest{
			Purpose:   "options",
			Messages:  prompt.RemoveImages(optBuilt.Messages),
			MaxTokens: optBuilt.MaxTokens,
		}, "options", "options.request.json")
	})

	t.Run("death_flag_interactive_fiction", func(t *testing.T) {
		t.Parallel()
		var st ifState
		if err := json.Unmarshal(read(t, "state_if.json"), &st); err != nil {
			t.Fatal(err)
		}
		a := newProofApp(t, state{World: st.World, Persona: st.Persona, Action: st.Action, Env: st.Env})
		ifID, err := games.New(a.store, fixedClock{}, nil, nil).Create(t.Context(), games.CreateRequest{
			WorldKey: ident.WorldKey(st.World), PersonaKey: ident.PersonaKey(st.Persona),
			DisplayName: "IF Parts Proof",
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
		built := assembleProofAppPrompt(t, a, preset.System, func(n *prompt.Narration, w world.World, rows []story.Row, _ story.SwipeState, _ preset.Vars) {
			n.Action = st.Action
			nextID := rows[len(rows)-1].ID + 1
			n.History = append(n.History, prompt.HistoryMessage{ID: nextID, Role: ports.RoleUser, Text: st.Action})
			n.LoadedEntries.RecordMatchesAt(w.Lorebook, w.Characters, st.Action, nextID)
		})
		assertPartsJoinIntoMessages(t, "if_narration", built)
		assertRequestMatchesFixture(t, "if_narration_parts", ports.ModelRequest{
			Purpose:   "narration",
			Messages:  prompt.RemoveImages(built.Messages),
			MaxTokens: built.MaxTokens,
		}, "narration", "if_narration.request.json")
	})

	t.Run("s8_memory_cut_and_lore_placement", func(t *testing.T) {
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
		built := assembleProofAppPrompt(t, a, preset.System, func(n *prompt.Narration, w world.World, rows []story.Row, _ story.SwipeState, _ preset.Vars) {
			n.Action = "I step toward the tower."
			nextID := rows[len(rows)-1].ID + 1
			n.History = append(n.History, prompt.HistoryMessage{ID: nextID, Role: ports.RoleUser, Text: n.Action})
			n.LoadedEntries.RecordMatchesAt(w.Lorebook, w.Characters, n.Action, nextID)
		})
		assertPartsJoinIntoMessages(t, "s8_post_cut", built)
	})

	t.Run("s9_triggers_and_events", func(t *testing.T) {
		t.Parallel()
		var s9 s9State
		if err := json.Unmarshal(read(t, "state_s9.json"), &s9); err != nil {
			t.Fatal(err)
		}
		a := newS9ProofApp(t, s9)
		a.model.Queue("narration",
			mock.Reply{Text: s9.Replies[0]},
			mock.Reply{Text: s9.Replies[2]},
		).Queue("quantifier",
			mock.Reply{Text: s9.Replies[1]},
			mock.Reply{Text: s9.Replies[3]},
		)
		a.run(s9.Action)
		built := assembleProofAppPrompt(t, a, preset.System, func(n *prompt.Narration, _ world.World, _ []story.Row, _ story.SwipeState, _ preset.Vars) {
			n.Action = "I listen closely."
		})
		assertPartsJoinIntoMessages(t, "s9_after_event", built)
	})

	t.Run("objective_cut_and_objective_check", func(t *testing.T) {
		t.Parallel()
		a := newObjectiveBlocksApp(t, "state_objective_cut.json", 420)
		for _, sentence := range []string{
			"Leon shook the rain from his coat and sat beside the hearth. ",
			"Maren set a bowl of broth on the table and said nothing. ",
			"The wind pushed at the shutters and the lamp leaned. ",
			"Somewhere below the floor a bolt scraped. ",
		} {
			a.model.Queue("narration", mock.Reply{Text: strings.Repeat(sentence, 6)}).
				Queue("quantifier", mock.Reply{Text: stayingReading}).
				Queue("memory", mock.Reply{Text: `{"entries": [{"from": 1, "to": 99, "time": "Day 1, dusk", "place": "Taproom", "took_part": ["Leon", "Maren"], "others": [], "what_happened": "Leon took shelter at the inn."}], "card_changes": []}`})
		}
		for _, act := range []string{
			"I sit down by the fire.", "I drink the broth.", "I listen to the wind.", "I kneel and listen at the floor.",
		} {
			a.run(act)
		}
		optBuilt := assembleProofAppPrompt(t, a, preset.Options, func(n *prompt.Narration, _ world.World, _ []story.Row, _ story.SwipeState, _ preset.Vars) {
			n.Options = &prompt.Options{Count: options.Count(n.Preset)}
		})
		assertPartsJoinIntoMessages(t, "objective_cut_options", optBuilt)

		checkBuilt := assembleProofAppPrompt(t, a, preset.ObjectiveCheck, func(n *prompt.Narration, w world.World, _ []story.Row, st story.SwipeState, vars preset.Vars) {
			asked := objectivecheck.Askable(w.Objectives, st.Objectives)
			if len(asked) > 0 {
				n.ObjectiveCheck = objectivecheck.Question(asked, vars)
			}
		})
		assertPartsJoinIntoMessages(t, "objective_cut_check", checkBuilt)
	})

	t.Run("nudges_and_rewrite", func(t *testing.T) {
		t.Parallel()
		a := newNudgesProofApp(t)
		a.model.Queue("narration", mock.Reply{Text: "Leon leans toward the hearth and listens."}).
			Queue("quantifier", mock.Reply{Text: `{"characters_present": ["maren"], "movement": {"destination": null}}`})
		a.run("I warm my hands by the hearth.")

		nudgeBuilt := assembleProofAppPrompt(t, a, preset.System, func(n *prompt.Narration, _ world.World, _ []story.Row, _ story.SwipeState, _ preset.Vars) {
			n.Action = "I wait by the hearth."
		})
		assertPartsJoinIntoMessages(t, "nudges_narration", nudgeBuilt)

		rewriteBuilt := assembleProofAppPrompt(t, a, preset.System, func(n *prompt.Narration, _ world.World, rows []story.Row, _ story.SwipeState, _ preset.Vars) {
			if len(rows) > 1 {
				n.History = n.History[:len(n.History)-1]
			}
			n.Rewrite = &prompt.Rewrite{
				Of:          story.DraftOfNarration,
				CurrentText: "Leon leans toward the hearth and listens.",
				Chat:        []story.ChatLine{{Text: "Make it shorter."}},
			}
		})
		assertPartsJoinIntoMessages(t, "nudges_rewrite", rewriteBuilt)
	})

	t.Run("the_pk_girl_chapter_6", func(t *testing.T) {
		t.Parallel()
		data, err := datafiles.LoadShipped(os.DirFS(dataDir))
		if err != nil {
			t.Fatal(err)
		}
		for i := range data.DefaultSettings.Connections {
			if data.DefaultSettings.Connections[i].ID == data.DefaultSettings.Slots.Narration {
				data.DefaultSettings.Connections[i].MaxContextTokens = 65536
				data.DefaultSettings.Connections[i].MaxHistoryTokens = 400
				data.DefaultSettings.Connections[i].MaxOutputTokens = 512
			}
		}
		a := newCustomProofApp(t, data, "the_pk_girl", "jake_calloway")
		msgs := a.messages()
		if rep := a.engine.SwitchSwipe(t.Context(), a.ref(), msgs[0].ID, 3); rep.Refusal != nil {
			t.Fatalf("SwitchSwipe refused: %+v", rep.Refusal)
		}
		longReply := strings.Repeat("Ethan leans over the monitor while the street stays quiet outside. ", 18)
		for range 3 {
			a.model.Queue("narration", mock.Reply{Text: longReply}).
				Queue("quantifier", mock.Reply{Text: `{"characters_present":["ethan"],"movement":{"destination":"Ethan's den"}}`})
			a.run("Ask Ethan what happened.")
		}
		built := assembleProofAppPrompt(t, a, preset.System, func(n *prompt.Narration, _ world.World, _ []story.Row, _ story.SwipeState, _ preset.Vars) {
			n.Action = "Look at the monitor."
		})
		assertPartsJoinIntoMessages(t, "pk_girl_ch6_post_cut", built)
	})
}
