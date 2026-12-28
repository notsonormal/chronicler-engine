package promptproof_test

import (
	"context"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/jobs"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/jobsteps"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/revision"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
)

func newCustomProofApp(t *testing.T, data ports.Shipped, worldKey ident.WorldKey, personaKey ident.PersonaKey) *proofApp {
	t.Helper()
	clk := fixedClock{}
	store, err := memstore.Open(ports.Options{Shipped: data, Clock: clk.Now})
	if err != nil {
		t.Fatal(err)
	}
	model := mock.New()
	wrapped := llm.WithWorkarounds(model)
	envMap := map[string]string{
		"OPENCODE_GO_API_KEY": "recorded",
		"OPENROUTER_API_KEY":  "recorded",
	}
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
		WorldKey: worldKey, PersonaKey: personaKey,
	})
	if err != nil {
		t.Fatal(err)
	}
	return &proofApp{t: t, store: store, engine: engine, model: model, game: gameID, env: envMap, waiter: waiter}
}

func promptText(req ports.ModelRequest) string {
	var b strings.Builder
	for _, m := range req.Messages {
		b.WriteString(m.Text)
		b.WriteByte('\n')
	}
	return b.String()
}

func worldLoreBlock(text string) string {
	const openTag, closeTag = "<WorldLore>", "</WorldLore>"
	start := strings.Index(text, openTag)
	if start < 0 {
		return ""
	}
	end := strings.Index(text[start:], closeTag)
	if end < 0 {
		return ""
	}
	return text[start : start+end+len(closeTag)]
}

func TestPKGirlChapter1AndChapter6StartPremiseAndLoreSurvival(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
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
	ch1App := newCustomProofApp(t, data, "the_pk_girl", "jake_calloway")
	ch1Msgs := ch1App.messages()
	ch1 := ch1Msgs[0].Swipes[ch1Msgs[0].ActiveSwipeIndex]
	if len(ch1.State.LoadedEntries.Characters) != 0 {
		t.Fatalf("Chapter 1 loaded unexpected keyed Characters from start_premise: %+v", ch1.State.LoadedEntries.Characters)
	}
	if _, ok := ch1.State.LoadedEntries.Lore["pk_powers"]; ok {
		t.Fatalf("Chapter 1 unexpectedly recorded always_on pk_powers in LoadedEntries.Lore: %+v", ch1.State.LoadedEntries.Lore)
	}
	ch1App.model.Queue("narration", mock.Reply{Text: "You glance at the mall entrance."})
	ch1App.model.Queue("quantifier", mock.Reply{Text: `{"characters_present":[],"movement":{"destination":"Majesty Mall: Front"}}`})
	ch1App.run("Look around.")
	var ch1Narrator *ports.ModelRequest
	for i := range ch1App.model.Requests() {
		req := ch1App.model.Requests()[i]
		if mock.KindOf(req) == "narration" {
			ch1Narrator = &req
			break
		}
	}
	if ch1Narrator == nil {
		t.Fatal("expected a Chapter 1 Narrator request")
	}
	if wl := worldLoreBlock(promptText(*ch1Narrator)); !strings.Contains(wl, "--- PK powers ---") {
		t.Fatalf("Chapter 1 <WorldLore> missing always-on PK powers:\n%s", wl)
	}

	a := newCustomProofApp(t, data, "the_pk_girl", "jake_calloway")
	msgs := a.messages()
	if rep := a.engine.SwitchSwipe(ctx, a.ref(), msgs[0].ID, 3); rep.Refusal != nil {
		t.Fatalf("SwitchSwipe to Chapter 6 refused: %+v", rep.Refusal)
	}
	msgs = a.messages()
	ch6 := msgs[0].Swipes[msgs[0].ActiveSwipeIndex]
	for _, id := range []ident.CharacterID{"katryn", "octal"} {
		if at, ok := ch6.State.LoadedEntries.Characters[id]; !ok || at != 0 {
			t.Fatalf("Chapter 6 missing keyed Character %q at Message 0: %+v", id, ch6.State.LoadedEntries.Characters)
		}
	}
	if _, ok := ch6.State.LoadedEntries.Lore["pk_powers"]; ok {
		t.Fatalf("Chapter 6 unexpectedly recorded always_on pk_powers in LoadedEntries.Lore: %+v", ch6.State.LoadedEntries.Lore)
	}

	longReply := strings.Repeat("Ethan leans over the monitor while the street stays quiet outside. ", 18)
	for range 3 {
		a.model.Queue("narration", mock.Reply{Text: longReply})
		a.model.Queue("quantifier", mock.Reply{Text: `{"characters_present":["ethan"],"movement":{"destination":"Ethan's den"}}`})
		a.run("Ask Ethan what happened.")
	}

	reqs := a.model.Requests()
	var cutWriter, firstNarrator, postCutNarrator *ports.ModelRequest
	for i := range reqs {
		kind := mock.KindOf(reqs[i])
		text := promptText(reqs[i])
		if kind == "memory" && strings.Contains(text, "[#1 Narration]") && cutWriter == nil {
			cutWriter = &reqs[i]
		}
		if kind == "narration" && firstNarrator == nil {
			firstNarrator = &reqs[i]
		}
		if kind == "narration" && strings.Contains(text, "<StoryMemory>") {
			postCutNarrator = &reqs[i]
		}
	}
	if firstNarrator == nil {
		t.Fatal("expected a Chapter 6 Narrator request")
	}
	if wl := worldLoreBlock(promptText(*firstNarrator)); !strings.Contains(wl, "--- PK powers ---") {
		t.Fatalf("Chapter 6 <WorldLore> missing always-on PK powers:\n%s", wl)
	}
	if cutWriter == nil {
		t.Fatal("expected a Story memory writer call covering Message 1")
	}
	if !strings.Contains(promptText(*cutWriter), "<StartPremise>\nHow things stood when the story began. The player does not see this note.\nJake knows Laurie, Cassie, Monika, and Ethan.") {
		t.Fatalf("first memory writer prompt missing rendered Chapter 6 StartPremise:\n%s", promptText(*cutWriter))
	}
	if postCutNarrator == nil {
		t.Fatal("expected a post-cut Narrator prompt with <StoryMemory>")
	}
	postText := promptText(*postCutNarrator)
	if wl := worldLoreBlock(postText); !strings.Contains(wl, "--- PK powers ---") {
		t.Fatalf("post-cut Chapter 6 <WorldLore> missing always-on PK powers:\n%s", wl)
	}
	premIdx := strings.Index(postText, "<StartPremise>")
	memIdx := strings.Index(postText, "<StoryMemory>")
	if premIdx < 0 || memIdx < 0 || premIdx >= memIdx {
		t.Fatalf("post-cut Narrator must place <StartPremise> before <StoryMemory>:\n%s", postText)
	}
	if !strings.Contains(postText, "--- Katryn ---") || !strings.Contains(postText, "--- Octal ---") {
		t.Fatalf("post-cut Narrator lost Katryn or Octal from post-cut <LoadedLore>:\n%s", postText)
	}
}

func TestStartPremiseAcrossAllCallKinds(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	data, err := datafiles.LoadShipped(os.DirFS(dataDir))
	if err != nil {
		t.Fatal(err)
	}
	w := world.World{
		WorldMeta: world.WorldMeta{
			Key: "prem_world", Name: "Premise World", Description: "A quiet hall.",
			NarratorMode: world.ModeNovel, Perspective: world.PerspectiveSecond, Tense: world.TensePast,
			OptionsAlwaysOn: true,
			Map: world.Map{
				ID: "m", Name: "M",
				Regions: []world.Region{{ID: "r1", Name: "R1", Rooms: []world.Room{
					{ID: "start", Name: "Start", Description: "The entry hall."},
					{ID: "vault", Name: "Vault", Description: "The stone vault."},
				}}},
			},
			Scenarios: []world.Scenario{{
				ID:             "s1",
				Name:           "S1",
				StartingRoomID: "start",
				Text:           "You stand in the hall.",
				StartPremise:   "{{user}} arrived alone with a secret brass key.",
				Characters:     []ident.CharacterID{},
				Objectives:     []ident.ObjectiveKey{"open_vault"},
			}},
		},
		Triggers: []world.Trigger{{
			Key:       "vault_event",
			RoomID:    "vault",
			Narration: &world.TriggerNarration{Name: "Vault Omen", Direction: "A cold draft rises."},
		}},
		Objectives: []world.Objective{{
			Key:       "open_vault",
			Direction: "Reach the vault.",
			DoneWhen:  "The Persona enters the vault.",
		}},
	}
	data.Worlds = []world.World{w}
	data.Characters = nil
	data.Personas = []world.Persona{{
		Key: "julian", WorldKey: "prem_world",
		CardSheet: world.CardSheet{Name: "Julian", Description: "A traveler."},
	}}
	for i := range data.DefaultSettings.Agents {
		data.DefaultSettings.Agents[i].Enabled = true
	}
	for i := range data.DefaultSettings.Connections {
		if data.DefaultSettings.Connections[i].ID == data.DefaultSettings.Slots.Narration {
			data.DefaultSettings.Connections[i].MaxContextTokens = 65536
			data.DefaultSettings.Connections[i].MaxHistoryTokens = 260
			data.DefaultSettings.Connections[i].MaxOutputTokens = 256
		}
	}

	a := newCustomProofApp(t, data, "prem_world", "julian")
	wantBlock := "<StartPremise>\nHow things stood when the story began. The player does not see this note.\nJulian arrived alone with a secret brass key.\n</StartPremise>"

	msgs := a.messages()
	a.model.Queue("narration", mock.Reply{Text: "Retried hall opening."})
	a.model.Queue("quantifier", mock.Reply{Text: `{"characters_present":[],"movement":{"destination":"Start"}}`})
	if rep := a.engine.Retry(ctx, a.ref(), msgs[0].ID); rep.Refusal != nil {
		t.Fatalf("Retry opening refused: %+v", rep.Refusal)
	}
	a.done()

	a.model.Queue("narration", mock.Reply{Text: "Drafted hall opening."})
	if rep := a.engine.Rewrite(ctx, a.ref(), msgs[0].ID, "Make it shorter."); rep.Refusal != nil {
		t.Fatalf("Rewrite opening refused: %+v", rep.Refusal)
	}
	a.done()

	a.model.Queue("narration", mock.Reply{Text: "You enter the vault."})
	a.model.Queue("quantifier", mock.Reply{Text: `{"characters_present":[],"movement":{"destination":"Vault"}}`})
	a.model.Queue("objective_check", mock.Reply{Text: `[]`})
	a.model.Queue("narration", mock.Reply{Text: "A cold draft swirls around your ankles."})
	a.model.Queue("quantifier", mock.Reply{Text: `{"characters_present":[],"movement":{"destination":"Vault"}}`})
	a.model.Queue("objective_check", mock.Reply{Text: `[]`})
	a.model.Queue("options", mock.Reply{Text: "<Suggestion>Search the stone.</Suggestion>\n<Suggestion>Listen.</Suggestion>\n<Suggestion>Step back.</Suggestion>"})
	a.run("Go to the vault.")

	a.model.Queue("narration", mock.Reply{Text: "I examine the dust carefully."})
	a.model.Queue("quantifier", mock.Reply{Text: `{"characters_present":[],"movement":{"destination":"Vault"}}`})
	a.run("/impersonate")

	msgs = a.messages()
	a.model.Queue("narration", mock.Reply{Text: "I kneel beside the stones."})
	if rep := a.engine.Rewrite(ctx, a.ref(), msgs[len(msgs)-1].ID, "Kneel instead."); rep.Refusal != nil {
		t.Fatalf("Rewrite input refused: %+v", rep.Refusal)
	}
	a.done()

	longText := strings.Repeat("Stone walls echo softly in the torchlight. ", 16)
	for range 4 {
		a.model.Queue("narration", mock.Reply{Text: longText})
		a.model.Queue("quantifier", mock.Reply{Text: `{"characters_present":[],"movement":{"destination":"Vault"}}`})
		a.model.Queue("objective_check", mock.Reply{Text: `[]`})
		a.run("Walk further down the long dark corridor.")
	}

	msgs = a.messages()
	a.model.Queue("narration", mock.Reply{Text: "Torchlight flickers along the damp stone."})
	if rep := a.engine.Rewrite(ctx, a.ref(), msgs[len(msgs)-1].ID, "Mention the dampness."); rep.Refusal != nil {
		t.Fatalf("Rewrite narration refused: %+v", rep.Refusal)
	}
	a.done()

	reqs := a.model.Requests()
	var (
		sawOpeningRetry, sawOpeningDraft, sawActionNarration, sawEventNarration bool
		sawImpersonate, sawInputDraft, sawNarrationDraft, sawOptions            bool
		sawObjectiveCheck, sawQuantifierWith1, sawQuantifierWithout1            bool
		sawMemoryWith1, sawMemoryWithout1                                       bool
	)
	for _, req := range reqs {
		kind := mock.KindOf(req)
		text := promptText(req)
		hasPrem := strings.Contains(text, wantBlock)
		switch kind {
		case "narration":
			switch {
			case strings.Contains(text, "(No history yet - this is the start of the conversation)") && strings.Contains(text, "<Rewrite>"):
				sawOpeningDraft = hasPrem
			case strings.Contains(text, "(No history yet - this is the start of the conversation)"):
				sawOpeningRetry = hasPrem
			case strings.Contains(text, "<Rewrite>") && strings.Contains(text, "Mention the dampness."):
				sawNarrationDraft = hasPrem
			case strings.Contains(text, "<Rewrite>"):
				sawInputDraft = hasPrem
			case strings.Contains(text, "Trigger direction: A cold draft rises."):
				sawEventNarration = hasPrem
			case strings.Contains(text, "<LatestMessage>\nGo to the vault.\n</LatestMessage>"):
				sawActionNarration = hasPrem
			case strings.Contains(text, "You are writing the next message as Julian"):
				sawImpersonate = hasPrem
			}
		case "options":
			if !hasPrem {
				t.Errorf("options call missing <StartPremise>:\n%s", text)
			} else {
				sawOptions = true
			}
		case "objective_check":
			if !hasPrem {
				t.Errorf("objective_check call missing <StartPremise>:\n%s", text)
			} else {
				sawObjectiveCheck = true
			}
		case "quantifier":
			hasMsg1 := strings.Contains(text, "Drafted hall opening.") || strings.Contains(text, "Retried hall opening.") || strings.Contains(text, "You stand in the hall.")
			switch {
			case hasMsg1 && hasPrem:
				sawQuantifierWith1 = true
			case hasMsg1 && !hasPrem:
				t.Errorf("quantifier with Message 1 missing <StartPremise>:\n%s", text)
			case !hasMsg1 && !hasPrem:
				sawQuantifierWithout1 = true
			case !hasMsg1 && hasPrem:
				t.Errorf("quantifier without Message 1 must omit <StartPremise>:\n%s", text)
			}
		case "memory":
			hasMsg1 := strings.Contains(text, "[#1 Narration]")
			switch {
			case hasMsg1 && hasPrem:
				sawMemoryWith1 = true
			case hasMsg1 && !hasPrem:
				t.Errorf("memory writer with Message 1 missing <StartPremise>:\n%s", text)
			case !hasMsg1 && !hasPrem:
				sawMemoryWithout1 = true
			case !hasMsg1 && hasPrem:
				t.Errorf("later memory writer cut without Message 1 must omit <StartPremise>:\n%s", text)
			}
		}
	}
	for name, ok := range map[string]bool{
		"openingRetry":       sawOpeningRetry,
		"openingDraft":       sawOpeningDraft,
		"actionNarration":    sawActionNarration,
		"eventNarration":     sawEventNarration,
		"impersonate":        sawImpersonate,
		"inputDraft":         sawInputDraft,
		"narrationDraft":     sawNarrationDraft,
		"options":            sawOptions,
		"objectiveCheck":     sawObjectiveCheck,
		"quantifierWith1":    sawQuantifierWith1,
		"quantifierWithout1": sawQuantifierWithout1,
		"memoryWith1":        sawMemoryWith1,
		"memoryWithout1":     sawMemoryWithout1,
	} {
		if !ok {
			t.Errorf("missing call or <StartPremise> for %s", name)
		}
	}
}
