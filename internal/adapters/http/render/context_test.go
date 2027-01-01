package render

import (
	"strings"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

func newTestRenderer(t *testing.T) *Renderer {
	t.Helper()
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestContextAssignsUniqueSanitizedItemIDs(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"---", ""},
		{"azAZ09_", "azAZ09_"},
		{"!/@:[`{", ""},
		{"--a--b!!", "a-b"},
		{"ann's room/1", "ann-s-room-1"},
		{"  hello world  ", "hello-world"},
	}
	for _, tc := range cases {
		if got := slugContextID(tc.in); got != tc.want {
			t.Errorf("slugContextID(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	seen := make(map[string]int)
	if got := uniqueContextDomID(seen, "ctx", "character", "ann"); got != "ctx-character-ann" {
		t.Errorf("first uniqueContextDomID = %q, want %q", got, "ctx-character-ann")
	}
	if got := uniqueContextDomID(seen, "ctx", "character", "ann"); got != "ctx-character-ann-2" {
		t.Errorf("second uniqueContextDomID = %q, want %q", got, "ctx-character-ann-2")
	}
	if got := uniqueContextDomID(seen, "ctx", "persona", "---"); got != "ctx-persona" {
		t.Errorf("empty slug uniqueContextDomID = %q, want %q", got, "ctx-persona")
	}
}

func TestContextShowsTokenCountsWithThousandsSeparators(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in   int
		want string
	}{
		{0, "0"},
		{999, "999"},
		{1000, "1,000"},
		{100000, "100,000"},
		{1234567, "1,234,567"},
		{-5, "-5"},
		{-1234, "-1,234"},
		{-100000, "-100,000"},
	}
	for _, tc := range cases {
		if got := formatTokenCount(tc.in); got != tc.want {
			t.Errorf("formatTokenCount(%d) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestContextBuildsEditActionsForPersonaAndCharacterCards(t *testing.T) {
	t.Parallel()
	seen := make(map[string]int)

	url, id := contextEditAction(seen, story.CardPersona, "")
	if url != "/fragment/game/persona" || id != "context-edit-persona" {
		t.Errorf("persona edit action = (%q, %q)", url, id)
	}
	url, id = contextEditAction(seen, story.CardCharacter, "ann smith")
	if url != "/fragment/game/characters/ann%20smith" || id != "context-edit-character-ann-smith" {
		t.Errorf("character edit action = (%q, %q)", url, id)
	}
	url, id = contextEditAction(seen, story.CardCharacter, "---")
	if url != "/fragment/game/characters/---" || id != "context-edit-character-item" {
		t.Errorf("punctuation character edit action = (%q, %q)", url, id)
	}
	url, id = contextEditAction(seen, story.CardCharacter, "")
	if url != "" || id != "" {
		t.Errorf("empty character id = (%q, %q), want empty", url, id)
	}
	url, id = contextEditAction(seen, story.CardTargetKind("unknown"), "x")
	if url != "" || id != "" {
		t.Errorf("unknown kind = (%q, %q), want empty", url, id)
	}
}

func TestContextSlicesActivateFirstSectionCountChangesAndOmitSentEditActions(t *testing.T) {
	t.Parallel()
	seenIDs := make(map[string]int)
	seenEditIDs := make(map[string]int)
	got := buildContextSlices(seenIDs, seenEditIDs, "ctx", []views.ContextSlice{
		{
			Kind:             views.SliceCharactersAndPersona,
			Label:            "Characters & Persona",
			Tokens:           300,
			Count:            2,
			ChangedSinceCall: true,
			Items: []views.ContextItem{
				{Kind: "character", ID: "ann", Name: "Ann", ChangedSinceCall: true, EditTargetKind: story.CardCharacter, EditTargetID: "ann"},
				{Kind: "character", ID: "bob", Name: "Bob", ChangedSinceCall: true, EditTargetKind: story.CardCharacter, EditTargetID: "bob"},
			},
		},
		{Kind: views.SliceMessages, Label: "Messages", Tokens: 100, Count: 1},
	})
	if len(got) != 2 {
		t.Fatalf("len(got) = %d, want 2", len(got))
	}
	if !got[0].DefaultActive || got[1].DefaultActive {
		t.Errorf("DefaultActive = (%v, %v), want (true, false)", got[0].DefaultActive, got[1].DefaultActive)
	}
	if got[0].ChangedCount != 2 || got[1].ChangedCount != 0 {
		t.Errorf("ChangedCount = (%d, %d), want (2, 0)", got[0].ChangedCount, got[1].ChangedCount)
	}
	if got[0].Items[0].EditURL == "" || got[0].Items[0].EditButtonID != "context-edit-character-ann" {
		t.Errorf("item edit action = (%q, %q)", got[0].Items[0].EditURL, got[0].Items[0].EditButtonID)
	}

	sent := buildContextSlices(make(map[string]int), nil, "ctx-sent", []views.ContextSlice{
		{Kind: views.SliceCharactersAndPersona, Items: []views.ContextItem{{Kind: "character", ID: "ann", EditTargetKind: story.CardCharacter, EditTargetID: "ann"}}},
	})
	if sent[0].Items[0].EditURL != "" || sent[0].Items[0].EditButtonID != "" {
		t.Errorf("nil seenEditIDs should omit edit action, got (%q, %q)", sent[0].Items[0].EditURL, sent[0].Items[0].EditButtonID)
	}
}

func TestContextRenderBranches(t *testing.T) {
	t.Parallel()
	r := newTestRenderer(t)

	t.Run("story memory over boundaries", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name     string
			used     int
			budget   int
			wantOver bool
		}{
			{"zero budget never over", 100, 0, false},
			{"at budget not over", 100, 100, false},
			{"above budget is over", 101, 100, true},
		}
		for _, tc := range cases {
			html, err := r.Context(views.ContextView{
				GameDisplayName: "Game",
				StoryMemory:     views.ContextMeter{UsedTokens: tc.used, BudgetTokens: tc.budget, Active: true},
			})
			if err != nil {
				t.Fatal(err)
			}
			hasOver := strings.Contains(html, "is-over")
			if hasOver != tc.wantOver {
				t.Errorf("%s: hasOver=%v, want %v", tc.name, hasOver, tc.wantOver)
			}
		}
	})

	t.Run("notices overflow slice tabs and empty excluded group", func(t *testing.T) {
		t.Parallel()
		noOverflow, err := r.Context(views.ContextView{
			GameDisplayName: "Game",
			Window:          views.ContextWindow{MaxContextTokens: 4000, InputLimitTokens: 3000, UsedTokens: 1000, FreeTokens: 2000},
			Slices: []views.ContextSlice{
				{Kind: views.SliceCharactersAndPersona, Label: "Characters & Persona", Tokens: 300, Count: 1, Items: []views.ContextItem{{Kind: "character", ID: "ann", Name: "Ann"}}},
				{Kind: views.SliceMessages, Label: "Messages", Tokens: 700, Count: 1},
			},
			NotInPrompt: views.ContextNotInPrompt{
				TotalCount: 1,
				Groups: []views.ContextExcludedGroup{
					{Kind: "empty-group", Label: "Empty Group", Count: 0, Items: []views.ContextExcludedItem{{ID: "x", Name: "Ignored"}}},
					{Kind: "lore", Label: "Skipped Lore", Count: 1, Items: []views.ContextExcludedItem{{ID: "vault", Name: "Vault", Reason: "No keyword"}}},
				},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		for _, absent := range []string{`id="context-overflow-notice"`, `id="context-forecast-notice"`, `data-out-group="empty-group"`, "Ignored"} {
			if strings.Contains(noOverflow, absent) {
				t.Errorf("unexpected %q in non-overflow output", absent)
			}
		}
		for _, want := range []string{
			`id="ctx-character-ann"`,
			`id="ctx-out-lore-vault"`,
			`2,000`,
			`free`,
		} {
			if !strings.Contains(noOverflow, want) {
				t.Errorf("missing %q", want)
			}
		}

		withNotices, err := r.Context(views.ContextView{
			GameDisplayName: "Game",
			ForecastNotice:  "Estimated before run.",
			Window:          views.ContextWindow{Overflow: true, OverflowLine: "Too long.", OverflowByTokens: 50},
		})
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{`id="context-forecast-notice"`, `Estimated before run.`, `id="context-overflow-notice"`, `Too long.`, `over limit`} {
			if !strings.Contains(withNotices, want) {
				t.Errorf("missing %q in overflow/forecast output", want)
			}
		}
	})
}

func TestContextSentRenderBranches(t *testing.T) {
	t.Parallel()
	r := newTestRenderer(t)
	tokIn := int64(120)
	tokOut := int64(45)
	at := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

	metaCases := []struct {
		name     string
		view     views.ContextSentView
		wantMeta bool
	}{
		{"no metadata", views.ContextSentView{GameDisplayName: "G", Unavailable: true, UnavailableReason: "Pruned"}, false},
		{"provider only", views.ContextSentView{GameDisplayName: "G", Provider: "Mock"}, true},
		{"model only", views.ContextSentView{GameDisplayName: "G", Model: "m1"}, true},
		{"timestamp only", views.ContextSentView{GameDisplayName: "G", At: at}, true},
		{"input tokens only", views.ContextSentView{GameDisplayName: "G", ProviderInputTokens: &tokIn}, true},
		{"output tokens only", views.ContextSentView{GameDisplayName: "G", ProviderOutputTokens: &tokOut}, true},
		{"call kind only", views.ContextSentView{GameDisplayName: "G", CallKind: "Narration"}, true},
	}
	for _, tc := range metaCases {
		html, err := r.ContextSent(tc.view)
		if err != nil {
			t.Fatal(err)
		}
		gotMeta := strings.Contains(html, `id="context-sent-meta"`)
		if gotMeta != tc.wantMeta {
			t.Errorf("%s: gotMeta=%v, want %v", tc.name, gotMeta, tc.wantMeta)
		}
	}

	changedHTML, err := r.ContextSent(views.ContextSentView{
		GameDisplayName: "G",
		Slices: []views.ContextSlice{
			{
				Kind:             views.SliceCharactersAndPersona,
				Label:            "Characters & Persona",
				Tokens:           300,
				Count:            2,
				ChangedSinceCall: true,
				Items: []views.ContextItem{
					{Kind: "character", ID: "ann", Name: "Ann", ChangedSinceCall: true, ChangedSinceCallNote: "Changed"},
					{Kind: "character", ID: "bob", Name: "Bob", ChangedSinceCall: true, ChangedSinceCallNote: "Changed"},
				},
			},
			{Kind: views.SliceMessages, Label: "Messages", Tokens: 100, Count: 1},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`2 changed`,
		`2 changed since call`,
		`id="ctx-sent-character-ann"`,
	} {
		if !strings.Contains(changedHTML, want) {
			t.Errorf("missing %q in changed sent output", want)
		}
	}
	if strings.Contains(changedHTML, ">Edit</button>") || strings.Contains(changedHTML, `hx-get="/fragment/game/`) {
		t.Errorf("sent mode must not include edit buttons")
	}
}
