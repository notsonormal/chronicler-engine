package promptproof_test

import (
	"encoding/json"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
)

type rewriteProofState struct {
	MaxContextTokens           int    `json:"max_context_tokens"`
	MaxHistoryTokens           int    `json:"max_history_tokens"`
	MaxOutputTokens            int    `json:"max_output_tokens"`
	OpeningAuthorsNote         string `json:"opening_authors_note"`
	OpeningRequest             string `json:"opening_request"`
	OpeningReply               string `json:"opening_reply"`
	DFAuthorsNote              string `json:"df_authors_note"`
	FirstRequest               string `json:"first_request"`
	FirstReply                 string `json:"first_reply"`
	SecondRequest              string `json:"second_request"`
	SecondReply                string `json:"second_reply"`
	AnotherReply               string `json:"another_reply"`
	InputRequest               string `json:"input_request"`
	InputReply                 string `json:"input_reply"`
	MemoryCutRequest           string `json:"memory_cut_request"`
	MemoryCutReply             string `json:"memory_cut_reply"`
	MemoryCutSecondMemoryReply string `json:"memory_cut_second_memory_reply"`
}

func configureRewriteConnAndNote(t *testing.T, a *proofApp, maxCtx, maxHist, maxOut int, note string) {
	t.Helper()
	ctx := t.Context()
	cfg, err := a.store.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for i := range cfg.Connections {
		if cfg.Connections[i].ID == cfg.Slots.Narration {
			cfg.Connections[i].MaxContextTokens = maxCtx
			cfg.Connections[i].MaxHistoryTokens = maxHist
			cfg.Connections[i].MaxOutputTokens = maxOut
		}
	}
	if err := a.store.SaveSettings(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	if note == "" {
		return
	}
	if err := a.store.Update(ctx, a.game, func(tx ports.GameTx) error {
		g, err := tx.Game()
		if err != nil {
			return err
		}
		g.Settings.AuthorsNote = note
		return tx.UpdateGameSettings(g.DisplayName, g.Settings)
	}); err != nil {
		t.Fatal(err)
	}
}

func TestRewritePromptsMatchGolden(t *testing.T) {
	t.Parallel()
	var df state
	if err := json.Unmarshal(read(t, "state_death_flag.json"), &df); err != nil {
		t.Fatal(err)
	}
	var rs rewriteProofState
	if err := json.Unmarshal(read(t, "state_rewrite.json"), &rs); err != nil {
		t.Fatal(err)
	}
	narration := string(read(t, "narration.response.txt"))
	quantifier := string(read(t, "quantifier.response.txt"))

	t.Run("OpeningNarration", func(t *testing.T) {
		t.Parallel()
		a := newProofApp(t, df)
		configureRewriteConnAndNote(t, a, rs.MaxContextTokens, rs.MaxHistoryTokens, rs.MaxOutputTokens, rs.OpeningAuthorsNote)
		msgs := a.messages()
		openingID := msgs[len(msgs)-1].ID
		a.model.Queue("narration", mock.Reply{Text: rs.OpeningReply})
		if rep := a.engine.Rewrite(t.Context(), a.ref(), openingID, a.expandUser(t.Context(), rs.OpeningRequest)); rep.Refusal != nil {
			t.Fatalf("Rewrite opening refused: %+v", rep.Refusal)
		}
		a.done()
		reqs := a.model.Requests()
		if len(reqs) != 1 {
			t.Fatalf("got %d requests, want 1", len(reqs))
		}
		assertRequestMatchesFixture(t, "rewrite_opening", reqs[0], "narration", "rewrite_opening.request.json")
	})

	t.Run("NarrationFollowUpAnotherDraftAndInput", func(t *testing.T) {
		t.Parallel()
		a := newProofApp(t, df)
		configureRewriteConnAndNote(t, a, rs.MaxContextTokens, rs.MaxHistoryTokens, rs.MaxOutputTokens, rs.DFAuthorsNote)
		a.model.Queue("narration",
			mock.Reply{Text: narration},
			mock.Reply{Text: rs.FirstReply},
			mock.Reply{Text: rs.SecondReply},
			mock.Reply{Text: rs.AnotherReply},
			mock.Reply{Text: rs.InputReply},
		).Queue("quantifier", mock.Reply{Text: quantifier})
		a.run(df.Action)

		msgs := a.messages()
		narrID := msgs[len(msgs)-1].ID
		if rep := a.engine.Rewrite(t.Context(), a.ref(), narrID, a.expandUser(t.Context(), rs.FirstRequest)); rep.Refusal != nil {
			t.Fatalf("Rewrite narration refused: %+v", rep.Refusal)
		}
		a.done()
		if rep := a.engine.Rewrite(t.Context(), a.ref(), narrID, a.expandUser(t.Context(), rs.SecondRequest)); rep.Refusal != nil {
			t.Fatalf("Rewrite follow-up refused: %+v", rep.Refusal)
		}
		a.done()
		if rep := a.engine.AnotherDraft(t.Context(), a.ref(), narrID); rep.Refusal != nil {
			t.Fatalf("AnotherDraft refused: %+v", rep.Refusal)
		}
		a.done()
		if rep := a.engine.Delete(t.Context(), a.ref(), narrID); rep.Refusal != nil {
			t.Fatalf("Delete narration refused: %+v", rep.Refusal)
		}
		msgs = a.messages()
		inputID := msgs[len(msgs)-1].ID
		if rep := a.engine.Rewrite(t.Context(), a.ref(), inputID, a.expandUser(t.Context(), rs.InputRequest)); rep.Refusal != nil {
			t.Fatalf("Rewrite input refused: %+v", rep.Refusal)
		}
		a.done()

		reqs := a.model.Requests()
		if len(reqs) != 6 {
			t.Fatalf("got %d requests, want 6", len(reqs))
		}
		assertRequestMatchesFixture(t, "rewrite_narration", reqs[2], "narration", "rewrite_narration.request.json")
		assertRequestMatchesFixture(t, "rewrite_followup", reqs[3], "narration", "rewrite_followup.request.json")
		assertRequestMatchesFixture(t, "rewrite_another_draft", reqs[4], "narration", "rewrite_another_draft.request.json")
		assertRequestMatchesFixture(t, "rewrite_input", reqs[5], "narration", "rewrite_input.request.json")
	})

	t.Run("MemoryCutRewrite", func(t *testing.T) {
		t.Parallel()
		var s8 s8State
		if err := json.Unmarshal(read(t, "state_s8.json"), &s8); err != nil {
			t.Fatal(err)
		}
		a := newS8ProofApp(t, s8)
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
		a.model.Queue("narration",
			mock.Reply{Text: s8.Narrations[0]},
			mock.Reply{Text: s8.Narrations[1]},
			mock.Reply{Text: s8.Narrations[2]},
			mock.Reply{Text: rs.MemoryCutReply},
		).Queue("quantifier",
			mock.Reply{Text: `{"characters_present":["aria"],"movement":{"destination":null}}`},
			mock.Reply{Text: `{"characters_present":["aria"],"movement":{"destination":null}}`},
			mock.Reply{Text: `{"characters_present":["aria"],"movement":{"destination":null}}`},
		).Queue("memory",
			mock.Reply{Text: s8.MemoryReply},
			mock.Reply{Text: rs.MemoryCutSecondMemoryReply},
		)
		for _, act := range s8.Actions {
			a.run(act)
		}
		msgs := a.messages()
		lastID := msgs[len(msgs)-1].ID
		if rep := a.engine.Rewrite(t.Context(), a.ref(), lastID, a.expandUser(t.Context(), rs.MemoryCutRequest)); rep.Refusal != nil {
			t.Fatalf("Rewrite memory-cut refused: %+v", rep.Refusal)
		}
		a.done()
		reqs := a.model.Requests()
		if len(reqs) != 9 {
			t.Fatalf("got %d requests, want 9", len(reqs))
		}
		assertRequestMatchesFixture(t, "rewrite_memory_cut", reqs[8], "narration", "rewrite_memory_cut.request.json")
	})
}
