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

	// Group preview truncates descriptions at a word boundary with ellipsis.
	groupSel := views.WorldsSelection{Kind: views.SelectWorldGroup, WorldKey: "w_apple", Group: views.GroupCharacters}
	gp := views.BuildWorldsPanel(details, nil, nil, &groupSel)
	short := gp.Preview.CardList.Items[0].ShortDescription
	if !strings.HasSuffix(short, "…") || strings.Contains(short, "ENDING_TOKEN") {
		t.Fatalf("short description = %q", short)
	}

	// Character preview flags missing relationship target.
	charSel := views.WorldsSelection{Kind: views.SelectCharacter, WorldKey: "w_apple", CharacterID: "anna"}
	cp := views.BuildWorldsPanel(details, nil, nil, &charSel)
	if !cp.Preview.Card.Relationships[0].Missing {
		t.Fatalf("expected missing relationship flag: %+v", cp.Preview.Card.Relationships)
	}

	// Stale selection falls back safely.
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
	if got := views.Initials("  "); got != "?" {
		t.Fatalf("Initials empty = %q", got)
	}
	if got := views.PreviewURLFor("data/images/a.png"); got != "/data/images/a.png" {
		t.Fatalf("PreviewURLFor = %q", got)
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
