package views_test

import (
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func TestWorldsSelectionEncodingAndColons(t *testing.T) {
	t.Parallel()
	if sel, problem := views.ParseWorldsSelection(nil); sel != nil || problem != "" {
		t.Fatalf("nil query = (%+v, %q)", sel, problem)
	}
	for _, bad := range []string{"", "bogus", "world:", "world:test:unknown", "free:other", "world:%ZZ"} {
		if _, problem := views.ParseWorldsSelection([]string{bad}); problem == "" || !strings.Contains(problem, "worlds_selection") {
			t.Errorf("ParseWorldsSelection(%q) problem = %q", bad, problem)
		}
	}
	roundTrips := []views.WorldsSelection{
		{Kind: views.SelectWorld, WorldKey: "ns:world"},
		{Kind: views.SelectWorldGroup, WorldKey: "ns:world", Group: views.GroupTriggers},
		{Kind: views.SelectCharacter, WorldKey: "ns:world", CharacterID: "role:hero"},
		{Kind: views.SelectWorldPersona, WorldKey: "ns:world", PersonaKey: "p:one"},
		{Kind: views.SelectTrigger, WorldKey: "ns:world", TriggerKey: "tr:one"},
		{Kind: views.SelectFreePersonas},
		{Kind: views.SelectFreePersona, PersonaKey: "free:p"},
	}
	for _, orig := range roundTrips {
		enc := orig.Encode()
		got, problem := views.ParseWorldsSelection([]string{enc})
		if problem != "" || got == nil || *got != orig {
			t.Errorf("round-trip %+v via %q -> (%+v, %q)", orig, enc, got, problem)
		}
	}
}

func TestWorldsPanelSortingFlagsAndFallbacks(t *testing.T) {
	t.Parallel()
	longDesc := strings.Repeat("word ", 40) + "ENDING_TOKEN."
	details := []catalogue.WorldDetails{
		{World: world.World{WorldMeta: world.WorldMeta{Key: "w_test", Name: "Test World", Description: longDesc}}},
		{World: world.World{WorldMeta: world.WorldMeta{Key: "w_mist", Name: "Mist Harbour"}}},
		{
			World: world.World{
				WorldMeta: world.WorldMeta{
					Key:         "w_apple",
					Name:        "apple Orchard",
					Description: longDesc,
					Map: world.Map{
						ID:   "ow",
						Name: "OW",
						Regions: []world.Region{{
							ID:    "r",
							Name:  "R",
							Rooms: []world.Room{{ID: "yard", Name: "Yard"}},
						}},
					},
				},
				Triggers: []world.Trigger{
					{Key: "t_bad_char", CharacterID: "ghost", Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 1}},
					{Key: "t_bad_room", RoomID: "nowhere"},
				},
			},
			Characters: []world.Character{
				{
					WorldKey: "w_apple",
					ID:       "anna",
					CardSheet: world.CardSheet{
						Name:          "Anna",
						Description:   longDesc,
						Relationships: []world.Relationship{{With: "nobody", Static: "Missing friend"}},
					},
				},
			},
		},
	}

	panel := views.BuildWorldsPanel(details, nil, map[ident.WorldKey]int{"w_apple": 1}, nil)
	if len(panel.Worlds) != 3 || panel.Worlds[0].Name != "apple Orchard" || panel.Worlds[1].Name != "Mist Harbour" || panel.Worlds[2].Name != "Test World" {
		t.Fatalf("world order = %+v", panel.Worlds)
	}
	if !panel.Worlds[0].Triggers[0].Flagged || !panel.Worlds[0].Triggers[1].Flagged {
		t.Fatalf("expected both triggers flagged: %+v", panel.Worlds[0].Triggers)
	}
	if panel.Preview.World == nil || panel.Preview.World.Description != longDesc || panel.Preview.World.GameCount != 1 {
		t.Fatalf("world preview = %+v", panel.Preview.World)
	}

	groupSel := views.WorldsSelection{Kind: views.SelectWorldGroup, WorldKey: "w_apple", Group: views.GroupCharacters}
	gp := views.BuildWorldsPanel(details, nil, nil, &groupSel)
	short := gp.Preview.CardList.Items[0].ShortDescription
	if !strings.HasSuffix(short, "…") || strings.Contains(short, "ENDING_TOKEN") {
		t.Fatalf("short description = %q", short)
	}

	charSel := views.WorldsSelection{Kind: views.SelectCharacter, WorldKey: "w_apple", CharacterID: "anna"}
	cp := views.BuildWorldsPanel(details, nil, nil, &charSel)
	if !cp.Preview.Card.Relationships[0].Missing {
		t.Fatalf("expected missing relationship flag: %+v", cp.Preview.Card.Relationships)
	}

	stale := views.WorldsSelection{Kind: views.SelectCharacter, WorldKey: "w_apple", CharacterID: "missing"}
	sp := views.BuildWorldsPanel(details, nil, nil, &stale)
	if sp.Preview.World == nil || sp.Preview.World.Key != "w_apple" {
		t.Fatalf("stale char fallback = %+v", sp.Preview)
	}
	staleFree := views.WorldsSelection{Kind: views.SelectFreePersona, PersonaKey: "missing"}
	sf := views.BuildWorldsPanel(details, nil, nil, &staleFree)
	if sf.Preview.CardList == nil || sf.Preview.CardList.Title != "Free Personas" {
		t.Fatalf("stale free fallback = %+v", sf.Preview)
	}
	empty := views.BuildWorldsPanel(nil, nil, nil, nil)
	if !empty.Preview.Empty {
		t.Fatalf("expected empty preview, got %+v", empty.Preview)
	}
}

func TestWorldFormAndHelpers(t *testing.T) {
	t.Parallel()
	newForm, err := views.BuildWorldForm(nil)
	if err != nil || newForm.IsEdit || newForm.FormAction != "/worlds" || newForm.SubmitText != "Create World" {
		t.Fatalf("newForm = (%+v, %v)", newForm, err)
	}
	w := world.World{WorldMeta: world.WorldMeta{Key: "k", Name: "N", NarratorMode: world.ModeInteractiveFiction, Perspective: world.PerspectiveSecond, Tense: world.TensePast}}
	editForm, err := views.BuildWorldForm(&w)
	if err != nil || !editForm.IsEdit || !editForm.IsReadonly || editForm.FormAction != "/worlds/k" {
		t.Fatalf("editForm = (%+v, %v)", editForm, err)
	}
	if got := views.Initials("  alice   vance "); got != "AV" {
		t.Fatalf("Initials = %q", got)
	}
	if got := views.Initials("Alice Bob Carol"); got != "AB" {
		t.Fatalf("Initials(3 words) = %q", got)
	}
	if got := views.Initials("  "); got != "?" {
		t.Fatalf("Initials empty = %q", got)
	}
	for _, tc := range []struct{ in, want string }{
		{"", ""},
		{"/assets/a.png", "/assets/a.png"},
		{"http://example.com/a.png", "http://example.com/a.png"},
		{"https://example.com/a.png", "https://example.com/a.png"},
		{"data/images/a.png", "/data/images/a.png"},
	} {
		if got := views.PreviewURLFor(tc.in); got != tc.want {
			t.Errorf("PreviewURLFor(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	exact120 := strings.Repeat("x", 120)
	if got := views.TruncatedPreview(exact120); got != exact120 {
		t.Fatalf("TruncatedPreview(120) = %q, want unchanged", got)
	}
	if got := views.TruncatedPreview(strings.Repeat("x", 121)); got != exact120+"…" {
		t.Fatalf("TruncatedPreview(121) = %q", got)
	}
	if got := views.ComparisonText(world.OperatorEq, "2 times"); got != "2 times" {
		t.Fatalf("ComparisonText Eq = %q", got)
	}
	if got := views.ComparisonText(world.OperatorLt, "2 times"); got != "fewer than 2 times" {
		t.Fatalf("ComparisonText Lt = %q", got)
	}
	if got := views.ComparisonText(world.OperatorGte, "1 time"); got != "at least 1 time" {
		t.Fatalf("ComparisonText Gte = %q", got)
	}
}

func TestWorldsSelectionKindIsFreeAndHexCodec(t *testing.T) {
	t.Parallel()

	var zero views.WorldsSelection
	if zero.Encode() != "" || zero.WorldKeyOrEmpty() != "" || zero.IsFree() {
		t.Fatalf("zero selection = (encode:%q, world:%q, free:%t)", zero.Encode(), zero.WorldKeyOrEmpty(), zero.IsFree())
	}

	isFreeCases := []struct {
		kind views.WorldsSelectionKind
		want bool
	}{
		{0, false},
		{views.SelectWorld, false},
		{views.SelectWorldGroup, false},
		{views.SelectCharacter, false},
		{views.SelectWorldPersona, false},
		{views.SelectTrigger, false},
		{views.SelectStory, false},
		{views.SelectObjective, false},
		{views.SelectFreePersonas, true},
		{views.SelectFreePersona, true},
	}
	for _, tc := range isFreeCases {
		sel := views.WorldsSelection{Kind: tc.kind, WorldKey: "w", PersonaKey: "p"}
		if got := sel.IsFree(); got != tc.want {
			t.Errorf("WorldsSelection{Kind: %d}.IsFree() = %t, want %t", tc.kind, got, tc.want)
		}
	}

	// Unreserved ASCII boundary characters must stay literal; adjacent reserved bytes must percent-encode.
	unreserved := views.WorldsSelection{Kind: views.SelectWorld, WorldKey: "AZaz09-_.~"}
	if got, want := unreserved.Encode(), "world:AZaz09-_.~"; got != want {
		t.Fatalf("Encode unreserved = %q, want %q", got, want)
	}
	adjacent := views.WorldsSelection{Kind: views.SelectWorld, WorldKey: "@[/{`"}
	if got, want := adjacent.Encode(), "world:%40%5B%2F%7B%60"; got != want {
		t.Fatalf("Encode adjacent = %q, want %q", got, want)
	}
	if dec, prob := views.ParseWorldsSelection([]string{adjacent.Encode()}); prob != "" || dec == nil || dec.WorldKey != adjacent.WorldKey {
		t.Fatalf("round-trip adjacent = (%+v, %q)", dec, prob)
	}

	// Lowercase and uppercase hex boundaries decode accurately.
	dec, prob := views.ParseWorldsSelection([]string{"world:%30%39%61%66%41%46"})
	if prob != "" || dec == nil || dec.WorldKey != "09afAF" {
		t.Fatalf("lowercase/boundary hex decode = (%+v, %q)", dec, prob)
	}

	malformed := []string{
		"world:persona:foo",
		"free:other:bar",
		"world:a%",
		"world:a%A",
		"world:%0Z",
		"world:%Z0",
		"world:%2/",
		"world:%2:",
		"world:%6`",
		"world:%6g",
		"world:%4@",
		"world:%4G",
	}
	for _, raw := range malformed {
		if sel, p := views.ParseWorldsSelection([]string{raw}); sel != nil || p == "" {
			t.Errorf("ParseWorldsSelection(%q) = (%+v, %q), want error", raw, sel, p)
		}
	}
}

func TestWorldsTreeSelectionFlagsAndPreviews(t *testing.T) {
	t.Parallel()

	details := []catalogue.WorldDetails{
		{
			World: world.World{
				WorldMeta: world.WorldMeta{
					Key:  "w1",
					Name: "Alpha World",
					Map: world.Map{
						ID:   "ow",
						Name: "OW",
						Regions: []world.Region{{
							ID:    "r",
							Name:  "R",
							Rooms: []world.Room{{ID: "yard", Name: "Yard"}},
						}},
					},
				},
				Triggers: []world.Trigger{
					{
						Key:         "tr1",
						CharacterID: "c1",
						RoomID:      "yard",
						Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 2},
					},
					{
						Key:         "tr2",
						CharacterID: "c2",
						RoomID:      "missing_room",
					},
					{
						Key:         "tr3",
						RoomID:      "yard",
						Requirement: &world.TriggerRequirement{Operator: world.OperatorEq, Threshold: 1},
					},
				},
			},
			Characters: []world.Character{
				{WorldKey: "w1", ID: "c1", CardSheet: world.CardSheet{Name: "Alice"}},
				{WorldKey: "w1", ID: "c2", CardSheet: world.CardSheet{Name: "Bob"}},
			},
		},
		{
			World: world.World{WorldMeta: world.WorldMeta{Key: "w2", Name: "Beta World"}},
			Characters: []world.Character{
				{WorldKey: "w2", ID: "c3", CardSheet: world.CardSheet{Name: "Cara"}},
			},
		},
	}
	personas := []world.Persona{
		{Key: "wp1", WorldKey: "w1", CardSheet: world.CardSheet{Name: "Hero 1"}},
		{Key: "wp2", WorldKey: "w1", CardSheet: world.CardSheet{Name: "Hero 2"}},
		{Key: "wp3", WorldKey: "w2", CardSheet: world.CardSheet{Name: "Beta Hero"}},
		{Key: "fp1", CardSheet: world.CardSheet{Name: "Free 1"}},
		{Key: "fp2", CardSheet: world.CardSheet{Name: "Free 2"}},
	}

	selPtr := func(s views.WorldsSelection) *views.WorldsSelection { return &s }
	previewVariant := func(p views.WorldsPreview) string {
		switch {
		case p.World != nil:
			return "world"
		case p.CardList != nil:
			return "card_list"
		case p.TriggersGroup != nil:
			return "triggers_group"
		case p.Card != nil:
			return "card"
		case p.Trigger != nil:
			return "trigger"
		case p.Empty:
			return "empty"
		default:
			return "none"
		}
	}

	cases := []struct {
		name         string
		sel          *views.WorldsSelection
		w1Exp, w1Sel bool
		w1Chars      bool
		w1Pers       bool
		w1Trig       bool
		w1Char2      bool
		w1Per2       bool
		w1Trig2      bool
		w2Exp, w2Sel bool
		freeExp      bool
		freeSel      bool
		freeLeaf2    bool
		wantPreview  string
		check        func(t *testing.T, p views.WorldsPanel)
	}{
		{
			name:        "nil_defaults_to_first_world",
			sel:         nil,
			w1Exp:       true,
			w1Sel:       true,
			wantPreview: "world",
			check: func(t *testing.T, p views.WorldsPanel) {
				t.Helper()
				if p.Worlds[0].Triggers[0].Number != 1 || p.Worlds[0].Triggers[0].Flagged ||
					p.Worlds[0].Triggers[1].Number != 2 || !p.Worlds[0].Triggers[1].Flagged {
					t.Errorf("trigger leaf numbers/flags = %+v", p.Worlds[0].Triggers)
				}
			},
		},
		{
			name:        "select_world_w2",
			sel:         selPtr(views.WorldsSelection{Kind: views.SelectWorld, WorldKey: "w2"}),
			w2Exp:       true,
			w2Sel:       true,
			wantPreview: "world",
		},
		{
			name:        "select_group_characters",
			sel:         selPtr(views.WorldsSelection{Kind: views.SelectWorldGroup, WorldKey: "w1", Group: views.GroupCharacters}),
			w1Exp:       true,
			w1Chars:     true,
			wantPreview: "card_list",
		},
		{
			name:        "select_group_personas",
			sel:         selPtr(views.WorldsSelection{Kind: views.SelectWorldGroup, WorldKey: "w1", Group: views.GroupPersonas}),
			w1Exp:       true,
			w1Pers:      true,
			wantPreview: "card_list",
		},
		{
			name:        "select_group_triggers",
			sel:         selPtr(views.WorldsSelection{Kind: views.SelectWorldGroup, WorldKey: "w1", Group: views.GroupTriggers}),
			w1Exp:       true,
			w1Trig:      true,
			wantPreview: "triggers_group",
			check: func(t *testing.T, p views.WorldsPanel) {
				t.Helper()
				trs := p.Preview.TriggersGroup.Triggers
				if trs[0].Number != 1 || trs[1].Number != 2 || trs[2].Number != 3 {
					t.Errorf("trigger group numbers = %d, %d, %d", trs[0].Number, trs[1].Number, trs[2].Number)
				}
				if trs[0].Sentence.Condition == nil || trs[1].Sentence.Condition != nil || trs[2].Sentence.Condition != nil {
					t.Errorf("trigger conditions = (%+v, %+v, %+v)", trs[0].Sentence.Condition, trs[1].Sentence.Condition, trs[2].Sentence.Condition)
				}
			},
		},
		{
			name:        "select_character_c2",
			sel:         selPtr(views.WorldsSelection{Kind: views.SelectCharacter, WorldKey: "w1", CharacterID: "c2"}),
			w1Exp:       true,
			w1Char2:     true,
			wantPreview: "card",
			check: func(t *testing.T, p views.WorldsPanel) {
				t.Helper()
				if len(p.Preview.Card.TriggerLinks) != 1 || p.Preview.Card.TriggerLinks[0].Name != "tr2" {
					t.Errorf("char TriggerLinks = %+v, want only tr2", p.Preview.Card.TriggerLinks)
				}
			},
		},
		{
			name:        "select_world_persona_wp2",
			sel:         selPtr(views.WorldsSelection{Kind: views.SelectWorldPersona, WorldKey: "w1", PersonaKey: "wp2"}),
			w1Exp:       true,
			w1Per2:      true,
			wantPreview: "card",
		},
		{
			name:        "select_trigger_tr2",
			sel:         selPtr(views.WorldsSelection{Kind: views.SelectTrigger, WorldKey: "w1", TriggerKey: "tr2"}),
			w1Exp:       true,
			w1Trig2:     true,
			wantPreview: "trigger",
			check: func(t *testing.T, p views.WorldsPanel) {
				t.Helper()
				if p.Preview.Trigger.Position != 2 {
					t.Errorf("trigger preview Position = %d, want 2", p.Preview.Trigger.Position)
				}
			},
		},
		{
			name:        "select_free_personas",
			sel:         selPtr(views.WorldsSelection{Kind: views.SelectFreePersonas}),
			freeExp:     true,
			freeSel:     true,
			wantPreview: "card_list",
		},
		{
			name:        "select_free_persona_fp2",
			sel:         selPtr(views.WorldsSelection{Kind: views.SelectFreePersona, PersonaKey: "fp2"}),
			freeExp:     true,
			freeLeaf2:   true,
			wantPreview: "card",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			p := views.BuildWorldsPanel(details, personas, nil, tc.sel)
			w1, w2 := p.Worlds[0], p.Worlds[1]
			if w1.Expanded != tc.w1Exp || w1.Selected != tc.w1Sel ||
				w1.CharactersSelected != tc.w1Chars || w1.PersonasSelected != tc.w1Pers || w1.TriggersSelected != tc.w1Trig {
				t.Errorf("w1 flags = %+v", w1)
			}
			if w1.Characters[0].Selected || w1.Characters[1].Selected != tc.w1Char2 || w2.Characters[0].Selected {
				t.Errorf("character leaf flags = w1:%+v w2:%+v", w1.Characters, w2.Characters)
			}
			if w1.Personas[0].Selected || w1.Personas[1].Selected != tc.w1Per2 || w2.Personas[0].Selected {
				t.Errorf("persona leaf flags = w1:%+v w2:%+v", w1.Personas, w2.Personas)
			}
			if w1.Triggers[0].Selected || w1.Triggers[1].Selected != tc.w1Trig2 || w1.Triggers[2].Selected {
				t.Errorf("trigger leaf flags = %+v", w1.Triggers)
			}
			if w2.Expanded != tc.w2Exp || w2.Selected != tc.w2Sel ||
				w2.CharactersSelected || w2.PersonasSelected || w2.TriggersSelected {
				t.Errorf("w2 flags = %+v", w2)
			}
			if p.FreeNode.Expanded != tc.freeExp || p.FreeNode.Selected != tc.freeSel ||
				p.FreeNode.Personas[0].Selected || p.FreeNode.Personas[1].Selected != tc.freeLeaf2 {
				t.Errorf("free node = %+v", p.FreeNode)
			}
			if got := previewVariant(p.Preview); got != tc.wantPreview {
				t.Errorf("preview variant = %q, want %q", got, tc.wantPreview)
			}
			if tc.check != nil {
				tc.check(t, p)
			}
		})
	}
}
