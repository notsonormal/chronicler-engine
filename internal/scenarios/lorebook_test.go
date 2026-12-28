package scenarios_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

const dramaticIronyClosingLine = "Each Character speaks only from what she has seen or been told in the story. Secrets work as dramatic irony: they shape how their owner acts, as subtext, until the story reveals them."

// [docs/specs/actions.md] SCENARIO: 10
func TestKeyedLorebookAnchorsAboveGapLoadsIntoImpersonateAndRollsBackAcrossSwipes(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		katryn := world.Character{
			ID: "katryn",
			CardSheet: world.CardSheet{
				Name:    "Katryn",
				Secrets: "Carries a forged seal.",
			},
		}
		s.Worlds[0].Characters = append(s.Worlds[0].Characters, katryn)
		s.Worlds[0].Lorebook = world.Lorebook{
			CharacterModes: []world.CharacterLoadRule{
				{CharacterID: "katryn", Mode: world.LoadKeyed, Keys: []string{"Katryn"}},
			},
			Entries: []world.LoreEntry{
				{
					Key:  "vault",
					Name: "Obsidian Vault",
					Text: "Hidden beneath the chapel.",
					Mode: world.LoadKeyed,
					Keys: []string{"vault"},
				},
				{
					Key:  "cipher",
					Name: "Broken Cipher",
					Text: "Used once in the courtyard.",
					Mode: world.LoadKeyed,
					Keys: []string{"cipher"},
				},
			},
		}
	}))
	a.Model.Queue("narration",
		mock.Reply{Text: "Temporary narration."},
		mock.Reply{Text: "You uncover the obsidian vault under the chapel."},
		mock.Reply{Text: "Nothing stands near the altar."},
		mock.Reply{Text: "Let me check behind the altar."},
	)

	a.Run("look first")
	for range 2 {
		rows := a.Rows()
		last := rows[len(rows)-1]
		if rec := a.Post("/history/delete", url.Values{"message": {fmt.Sprint(last.ID)}}); rec.Code != 200 {
			t.Fatalf("delete %d = %d %s", last.ID, rec.Code, rec.Body)
		}
	}
	rowsBefore := a.Rows()
	idBeforeAction := rowsBefore[len(rowsBefore)-1].ID

	a.Run("Ask about Katryn.")
	rows := a.Rows()
	inputMsg := rows[len(rows)-2]
	narrMsg := rows[len(rows)-1]
	if inputMsg.ID <= idBeforeAction+1 {
		t.Fatalf("expected monotonic id gap above %d, got input id %d", idBeforeAction, inputMsg.ID)
	}

	dbg := debugStateJSON(t, a)
	loaded := loadedEntriesOf(t, dbg)
	if got, ok := loaded.Characters["katryn"]; !ok || got != int64(inputMsg.ID) {
		t.Fatalf("katryn anchor = %v (ok=%v), want %d (debug=%v)", got, ok, inputMsg.ID, dbg)
	}
	if got, ok := loaded.Lore["vault"]; !ok || got != int64(narrMsg.ID) {
		t.Fatalf("vault anchor = %v (ok=%v), want %d (debug=%v)", got, ok, narrMsg.ID, dbg)
	}

	if rec := a.Post("/swipe/new", url.Values{"message": {fmt.Sprint(narrMsg.ID)}}); rec.Code != 200 {
		t.Fatalf("swipe/new = %d %s", rec.Code, rec.Body)
	}
	a.Done()
	loadedRetry := loadedEntriesOf(t, debugStateJSON(t, a))
	if _, exists := loadedRetry.Lore["vault"]; exists {
		t.Fatalf("retried swipe without vault keyword must remove vault: %+v", loadedRetry)
	}

	if rec := a.Post(fmt.Sprintf("/message/%d/swipe/0", narrMsg.ID), nil); rec.Code != 200 {
		t.Fatalf("switch swipe = %d %s", rec.Code, rec.Body)
	}
	loadedSw0 := loadedEntriesOf(t, debugStateJSON(t, a))
	if got, ok := loadedSw0.Lore["vault"]; !ok || got != int64(narrMsg.ID) {
		t.Fatalf("restored swipe 0 vault anchor = %v (ok=%v), want %d", got, ok, narrMsg.ID)
	}

	a.Run("/impersonate")
	reqs := a.RequestTexts("narration")
	if len(reqs) == 0 {
		t.Fatal("expected impersonate narration request")
	}
	impCall := reqs[len(reqs)-1]
	for _, want := range []string{
		"--- Katryn ---",
		"Secrets (dramatic irony): Carries a forged seal.",
		"--- Obsidian Vault ---\nHidden beneath the chapel.",
		dramaticIronyClosingLine,
	} {
		if !strings.Contains(impCall, want) {
			t.Errorf("impersonate prompt missing %q:\n%s", want, impCall)
		}
	}
	if strings.Contains(impCall, "Broken Cipher") {
		t.Errorf("impersonate prompt leaked unloaded entry Broken Cipher:\n%s", impCall)
	}
}

// [docs/specs/options.md] SCENARIO: 30
func TestOptionsReadsAlwaysOnAndLoadedEntriesWithRelationshipFiltering(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		carla := world.Character{
			ID: "carla",
			CardSheet: world.CardSheet{
				Name:    "Carla",
				Secrets: "Always-on secret.",
				Relationships: []world.Relationship{
					{With: "katryn", Static: "CARLA_REL_TO_KEYED_KATRYN"},
				},
			},
		}
		katryn := world.Character{
			ID: "katryn",
			CardSheet: world.CardSheet{
				Name:    "Katryn",
				Secrets: "Keyed secret.",
			},
		}
		silas := world.Character{
			ID: "silas",
			CardSheet: world.CardSheet{
				Name:        "Silas",
				Description: "SILAS_UNLOADED_DESC",
			},
		}
		s.Worlds[0].Characters = []world.Character{carla, katryn, silas}
		s.Worlds[0].Scenarios[0].Characters = []ident.CharacterID{"carla"}
		s.Worlds[0].OptionsAlwaysOn = false
		s.Worlds[0].Lorebook = world.Lorebook{
			CharacterModes: []world.CharacterLoadRule{
				{CharacterID: "katryn", Mode: world.LoadKeyed, Keys: []string{"Katryn"}},
				{CharacterID: "silas", Mode: world.LoadKeyed, Keys: []string{"Silas"}},
			},
			Entries: []world.LoreEntry{
				{
					Key:  "vault",
					Name: "Obsidian Vault",
					Text: "Loaded keyed vault lore.",
					Mode: world.LoadKeyed,
					Keys: []string{"vault"},
				},
				{
					Key:  "hidden_lore",
					Name: "Silent Tomb",
					Text: "UNLOADED_TOMB_LORE",
					Mode: world.LoadKeyed,
					Keys: []string{"tomb"},
				},
			},
		}
	}))
	a.Model.Queue("narration", mock.Reply{Text: "You notice a scratch near the door."})
	a.Model.Queue("options", mock.Reply{Text: setA})

	a.Run("examine the hall")
	// Anchor the loaded entries directly on the narration Swipe to match a Trigger load until Triggers land.
	rows := a.Rows()
	last := rows[len(rows)-1]
	if err := a.Store.Update(context.Background(), a.Game, func(tx ports.GameTx) error {
		st := last.State
		st.LoadedEntries.SetAnchor(world.CharacterEntryKey("katryn"), last.ID)
		st.LoadedEntries.SetAnchor(world.LoreEntryKey("vault"), last.ID)
		return tx.SaveSwipeState(last.ID, st)
	}); err != nil {
		t.Fatal(err)
	}

	a.Run("/options")
	reqs := a.RequestTexts("options")
	if len(reqs) != 1 {
		t.Fatalf("expected 1 options call, got %d", len(reqs))
	}
	optionsPrompt := reqs[0]
	for _, want := range []string{
		"<CharacterCards>",
		"--- Carla ---",
		"Secrets (dramatic irony): Always-on secret.",
		"<LoadedLore>\nAdded to the story here:\n--- Katryn ---",
		"Secrets (dramatic irony): Keyed secret.",
		"--- Obsidian Vault ---\nLoaded keyed vault lore.",
		dramaticIronyClosingLine,
	} {
		if !strings.Contains(optionsPrompt, want) {
			t.Errorf("options prompt missing %q:\n%s", want, optionsPrompt)
		}
	}
	for _, forbid := range []string{
		"CARLA_REL_TO_KEYED_KATRYN",
		"Still active from earlier in the story:",
		"SILAS_UNLOADED_DESC",
		"UNLOADED_TOMB_LORE",
	} {
		if strings.Contains(optionsPrompt, forbid) {
			t.Errorf("options prompt unexpectedly contains %q:\n%s", forbid, optionsPrompt)
		}
	}
}

type loadedEntriesJSON struct {
	Characters map[string]int64 `json:"characters"`
	Lore       map[string]int64 `json:"lore"`
}

func loadedEntriesOf(t *testing.T, dbg map[string]any) loadedEntriesJSON {
	t.Helper()
	raw, err := json.Marshal(dbg["loaded_entries"])
	if err != nil {
		t.Fatalf("marshal loaded_entries: %v", err)
	}
	var out loadedEntriesJSON
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode loaded_entries %s: %v", raw, err)
	}
	return out
}

// [docs/specs/story_memory.md] SCENARIO: 46
func TestANewGameStartsWithTheEntriesThatItsStartNames(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		w := &s.Worlds[0]
		w.Characters = []world.Character{
			{ID: "bram", CardSheet: world.CardSheet{Name: "Bram", Description: "BRAM_CARD"}},
			{ID: "silas", CardSheet: world.CardSheet{Name: "Silas", Description: "SILAS_CARD"}},
		}
		w.Scenarios[0].Characters = []ident.CharacterID{"bram"}
		w.Scenarios[0].Text = "A bell hangs over the gate."
		w.Scenarios[0].Objectives = []ident.ObjectiveKey{"enter"}
		w.Objectives = []world.Objective{{Key: "enter", Direction: "Find the way into the vault.", DoneWhen: "The vault is open."}}
		w.Lorebook = world.Lorebook{
			CharacterModes: []world.CharacterLoadRule{
				{CharacterID: "bram", Mode: world.LoadKeyed, Keys: []string{"Bram"}},
				{CharacterID: "silas", Mode: world.LoadKeyed, Keys: []string{"Silas"}},
			},
			Entries: []world.LoreEntry{
				{Key: "bell", Name: "Keep Bell", Text: "BELL_LORE", Mode: world.LoadKeyed, Keys: []string{"bell"}},
				{Key: "vault", Name: "Vault", Text: "VAULT_LORE", Mode: world.LoadKeyed, Keys: []string{"vault"}},
				{Key: "tomb", Name: "Tomb", Text: "TOMB_LORE", Mode: world.LoadKeyed, Keys: []string{"tomb"}},
			},
		}
	}))
	a.Model.Queue("narration", mock.Reply{Text: "You look around."})
	a.Run("look")

	calls := a.RequestTexts("narration")
	_, block, _ := strings.Cut(calls[len(calls)-1], "<LoadedLore>")
	block, _, _ = strings.Cut(block, "</LoadedLore>")
	for _, want := range []string{"BRAM_CARD", "BELL_LORE", "VAULT_LORE"} {
		if !strings.Contains(block, want) {
			t.Errorf("<LoadedLore> lacks %s: %q", want, block)
		}
	}
	for _, unnamed := range []string{"SILAS_CARD", "TOMB_LORE"} {
		if strings.Contains(calls[len(calls)-1], unnamed) {
			t.Errorf("the prompt holds %s, which the start does not name", unnamed)
		}
	}
}
