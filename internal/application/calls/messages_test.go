package calls_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"slices"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/calls"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func openMessagesFixture(t *testing.T) (ports.Store, ident.GameID, ident.GameID) {
	t.Helper()
	ctx := context.Background()
	store, err := memstore.Open(ports.Options{
		Clock: clock{}.Now,
		Shipped: ports.Shipped{
			Worlds:   []world.World{{WorldMeta: world.WorldMeta{Key: "w", Name: "W"}}},
			Personas: []world.Persona{{Key: "p", CardSheet: world.CardSheet{Name: "P"}}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	g1, err := store.CreateGame(ctx, story.NewGame{WorldKey: "w", PersonaKey: "p", Name: "g1", DisplayName: "One"})
	if err != nil {
		t.Fatal(err)
	}
	g2, err := store.CreateGame(ctx, story.NewGame{WorldKey: "w", PersonaKey: "p", Name: "g2", DisplayName: "Two"})
	if err != nil {
		t.Fatal(err)
	}
	return store, g1, g2
}

func TestParseAndResolveGameFilter(t *testing.T) {
	t.Parallel()
	if f, err := calls.ParseGameFilter("", false); err != nil || f != nil {
		t.Fatalf("absent filter = (%+v, %v)", f, err)
	}
	if f, err := calls.ParseGameFilter("all", true); err != nil || !f.All {
		t.Fatalf("all filter = (%+v, %v)", f, err)
	}
	if f, err := calls.ParseGameFilter("7", true); err != nil || f.All || f.GameID != 7 {
		t.Fatalf("game filter = (%+v, %v)", f, err)
	}
	for _, bad := range []string{"0", "-1", "two", ""} {
		if _, err := calls.ParseGameFilter(bad, true); !errors.Is(err, errtext.ErrInvalidInput) {
			t.Fatalf("ParseGameFilter(%q) = %v, want ErrInvalidInput", bad, err)
		}
	}
	active := ident.GameID(1)
	knows := func(id ident.GameID) bool { return id == 1 || id == 2 }
	if got := calls.ResolveGameFilter(nil, &active, knows); got.GameID != 1 {
		t.Fatalf("default active = %+v", got)
	}
	if got := calls.ResolveGameFilter(&calls.GameFilter{GameID: 999}, &active, knows); got.GameID != 1 {
		t.Fatalf("unknown game fallback = %+v", got)
	}
	if got := calls.ResolveGameFilter(nil, nil, knows); !got.All {
		t.Fatalf("no active game fallback = %+v", got)
	}
}

func TestListMessagesFilteringDetailAndSentParts(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, g1, g2 := openMessagesFixture(t)
	g1p, g2p := g1, g2
	_, _ = store.RecordCall(ctx, story.LLMMessage{
		GameID: &g1p, Role: failure.Narrator, Kind: story.CallNarration,
		RawRequest: []byte(`{"messages":[{"role":"system","content":"sys"},{"role":"user","content":"u1"},{"role":"assistant","content":"a1"},{"role":"user","content":"u2"}]}`),
		ParsedText: "hello",
	})
	id2, _ := store.RecordCall(ctx, story.LLMMessage{
		GameID: &g2p, Role: failure.Quantifier, Kind: story.CallQuantifier, Error: "LLM Error: bad json\nmore detail",
	})
	idOrphan, _ := store.RecordCall(ctx, story.LLMMessage{
		GameID: nil, Role: failure.StoryMemory, Kind: story.CallStoryMemory, Error: "LLM Error: failed",
	})

	resolved, msgs, err := calls.ListMessages(ctx, store, calls.MessageQuery{ActiveGame: &g1p})
	if err != nil || resolved.GameID != g1 || len(msgs) != 1 {
		t.Fatalf("active filter = (%+v, %+v, %v)", resolved, msgs, err)
	}
	parts := calls.SentParts(msgs[0].RawRequest)
	if len(parts) != 4 || parts[0].Role != ports.RoleSystem || parts[1].Text != "u1" || parts[2].Role != ports.RoleAssistant || parts[3].Text != "u2" {
		t.Fatalf("SentParts = %+v", parts)
	}
	if calls.SentParts([]byte("not-json")) != nil {
		t.Fatal("malformed RawRequest should return nil parts")
	}

	resolved, msgs, err = calls.ListMessages(ctx, store, calls.MessageQuery{Filter: &calls.GameFilter{All: true}, ActiveGame: &g1p})
	if err != nil || !resolved.All || len(msgs) != 3 || msgs[0].ID != idOrphan || msgs[1].ID != id2 {
		t.Fatalf("all filter newest-first = (%+v, %+v, %v)", resolved, msgs, err)
	}
	_, filtered, err := calls.ListMessages(ctx, store, calls.MessageQuery{Filter: &calls.GameFilter{All: true}, Role: failure.Quantifier, FailedOnly: true})
	if err != nil || len(filtered) != 1 || filtered[0].ID != id2 {
		t.Fatalf("role+failed filter = (%+v, %v)", filtered, err)
	}

	detail, err := calls.MessageDetail(ctx, store, id2)
	if err != nil || detail.ID != id2 {
		t.Fatalf("MessageDetail = (%+v, %v)", detail, err)
	}
	if _, err := calls.MessageDetail(ctx, store, idOrphan+99); !errors.Is(err, errtext.ErrNotFound) {
		t.Fatalf("missing MessageDetail = %v, want ErrNotFound", err)
	}
}

func TestAnnotateChangesTheRowBeforeItIsWritten(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, err := memstore.Open(ports.Options{Clock: clock{}.Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	m := mock.New()
	rec := calls.New(func(settings.Connection) (ports.Model, error) { return m, nil },
		store, clock{}, noEnv, slog.New(slog.NewTextHandler(io.Discard, nil)))

	rare := call(conn())
	rare.Role = failure.Trigger
	rare.Kind = string(story.CallEvent)
	rare.Annotate = func(_ calls.Answer, row *story.LLMMessage) {
		row.UnpromptedEntries = []string{"ghost_note"}
	}
	if _, err := rec.Complete(ctx, rare, nil); err != nil {
		t.Fatal(err)
	}
	all, _ := store.ListAllLLMMessages(ctx)
	if len(all) != 1 || !slices.Equal(all[0].UnpromptedEntries, []string{"ghost_note"}) {
		t.Fatalf("rows = %+v", all)
	}
}

func TestExtractTokenUsageAcrossProviders(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		raw     string
		wantIn  *int64
		wantOut *int64
	}{
		{
			name:    "openai",
			raw:     `{"usage":{"prompt_tokens":320,"completion_tokens":45}}`,
			wantIn:  int64Ptr(320),
			wantOut: int64Ptr(45),
		},
		{
			name:    "anthropic",
			raw:     `{"usage":{"input_tokens":512,"output_tokens":88}}`,
			wantIn:  int64Ptr(512),
			wantOut: int64Ptr(88),
		},
		{
			name:    "gemini",
			raw:     `{"usageMetadata":{"promptTokenCount":777,"candidatesTokenCount":99}}`,
			wantIn:  int64Ptr(777),
			wantOut: int64Ptr(99),
		},
		{
			name:    "missing_and_invalid",
			raw:     `not-json`,
			wantIn:  nil,
			wantOut: nil,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := calls.ExtractTokenUsage([]byte(tc.raw))
			if !equalInt64Ptr(got.InputTokens, tc.wantIn) || !equalInt64Ptr(got.OutputTokens, tc.wantOut) {
				t.Fatalf("ExtractTokenUsage = (%v, %v), want (%v, %v)", got.InputTokens, got.OutputTokens, tc.wantIn, tc.wantOut)
			}
		})
	}
}

func int64Ptr(v int64) *int64 { return &v }

func equalInt64Ptr(a, b *int64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}
