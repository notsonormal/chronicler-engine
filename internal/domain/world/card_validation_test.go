package world_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func TestCardKeyValidation(t *testing.T) {
	t.Parallel()
	valid := []string{"a", "aria", "aria_2", "a" + strings.Repeat("b", world.MaxCardKeyLen-1)}
	for _, k := range valid {
		if !world.IsValidCardKey(k) {
			t.Errorf("IsValidCardKey(%q) = false, want true", k)
		}
		if got, err := world.ValidateCardKey(k, "Character"); err != nil || got != k {
			t.Errorf("ValidateCardKey(%q) = (%q, %v)", k, got, err)
		}
	}
	invalid := []string{"", "Aria", "1aria", "aria-2", "aria:2", "a" + strings.Repeat("b", world.MaxCardKeyLen), "_aria"}
	for _, k := range invalid {
		if world.IsValidCardKey(k) {
			t.Errorf("IsValidCardKey(%q) = true, want false", k)
		}
		if _, err := world.ValidateCardKey(k, "Persona"); err == nil {
			t.Errorf("ValidateCardKey(%q) = nil, want error", k)
		}
	}
	if _, err := world.ValidateCardKey("", "Persona"); err == nil || !strings.Contains(err.Error(), "Persona key cannot be empty.") {
		t.Fatalf("empty key err = %v", err)
	}
}

func TestPrepareCardSheetValidatesNameAndUniqueness(t *testing.T) {
	t.Parallel()
	existing := []world.NamedCard{{Key: "aria", Name: "Aria Vale"}}

	_, err := world.PrepareCardSheet("", world.CardSheet{Name: "   "}, existing, "Character", world.CardScopePhrase("Keep"))
	var prep *world.CardPrepareError
	if !errors.As(err, &prep) || prep.Kind != world.CardPrepareInvalid {
		t.Fatalf("empty name err = %v, want CardPrepareInvalid", err)
	}

	_, err = world.PrepareCardSheet("", world.CardSheet{Name: "  aria vale "}, existing, "Character", world.CardScopePhrase("Keep"))
	if !errors.As(err, &prep) || prep.Kind != world.CardPrepareAlreadyExists || !strings.Contains(prep.Message, "in Keep") {
		t.Fatalf("dup name err = %v, want CardPrepareAlreadyExists in Keep", err)
	}

	got, err := world.PrepareCardSheet("aria", world.CardSheet{Name: "  Aria Vale  "}, existing, "Character", world.CardScopePhrase("Keep"))
	if err != nil || got.Name != "Aria Vale" {
		t.Fatalf("same-card update = (%+v, %v)", got, err)
	}

	_, err = world.PrepareCardSheet("", world.CardSheet{Name: "ARIA VALE"}, existing, "Persona", world.CardScopePhrase(""))
	if !errors.As(err, &prep) || !strings.Contains(prep.Message, "among Free Personas") {
		t.Fatalf("free persona scope err = %v", err)
	}
}

func TestCleanInventoryAndRelationshipsValidation(t *testing.T) {
	t.Parallel()
	inv := world.CleanInventory("  lantern \n\n key \r\n\n")
	if !reflect.DeepEqual(inv, []string{"lantern", "key"}) {
		t.Fatalf("CleanInventory = %#v", inv)
	}
	if rels, err := world.ParseRelationshipsJSON("   "); err != nil || len(rels) != 0 {
		t.Fatalf("blank rels = (%#v, %v)", rels, err)
	}
	if _, err := world.ParseRelationshipsJSON("{bad"); err == nil {
		t.Fatal("expected error for malformed relationships JSON")
	}
	if _, err := world.ParseRelationshipsJSON("{}"); err == nil {
		t.Fatal("expected error for non-array relationships JSON")
	}

	cleaned, err := world.ValidateAndCleanRelationships("aria", []world.Relationship{
		{With: "   ", Static: "  "},
		{With: " bram ", Static: " Old rival "},
		{WithPersona: true, Static: " Trusts the traveler "},
	})
	want := []world.Relationship{
		{With: "bram", Static: "Old rival"},
		{WithPersona: true, Static: "Trusts the traveler"},
	}
	if err != nil || !reflect.DeepEqual(cleaned, want) {
		t.Fatalf("ValidateAndCleanRelationships = (%#v, %v), want %#v", cleaned, err, want)
	}
	cases := []struct {
		name string
		rels []world.Relationship
		want string
	}{
		{"missing target", []world.Relationship{{With: "", Static: "Friend"}}, "Choose a Character"},
		{"missing text", []world.Relationship{{With: "bram", Static: " "}}, "needs a description"},
		{"self", []world.Relationship{{With: "aria", Static: "Me"}}, "herself"},
		{"dup", []world.Relationship{{With: "bram", Static: "A"}, {With: "bram", Static: "B"}}, "Duplicate"},
		{"persona with char", []world.Relationship{{WithPersona: true, With: "bram", Static: "Both"}}, "cannot also name a Character"},
		{"persona missing text", []world.Relationship{{WithPersona: true, Static: " "}}, "Persona needs a description"},
		{"persona dup", []world.Relationship{{WithPersona: true, Static: "A"}, {WithPersona: true, Static: "B"}}, "Duplicate relationship with the Persona"},
	}
	for _, tc := range cases {
		if _, err := world.ValidateAndCleanRelationships("aria", tc.rels); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err = %v, want substring %q", tc.name, err, tc.want)
		}
	}
}

func TestMapAndScenariosJSON(t *testing.T) {
	t.Parallel()
	m, err := world.ParseMapJSON(`{"overworld":{"id":"overworld","name":"Overworld","regions":[]}}`)
	if err != nil || m.ID != "overworld" || m.Name != "Overworld" || len(m.Regions) != 0 {
		t.Fatalf("ParseMapJSON = (%+v, %v)", m, err)
	}
	for _, bad := range []string{"", "null", "[]", `{}`, `{"overworld":null}`, `{"overworld":{"id":"a"}}`, `{"overworld":{"id":"a","name":"A","regions":null}}`} {
		if _, err := world.ParseMapJSON(bad); err == nil || !strings.HasPrefix(err.Error(), "Invalid map JSON") {
			t.Errorf("ParseMapJSON(%q) = %v, want Invalid map JSON", bad, err)
		}
	}
	formattedMap, err := world.FormatMapJSON(world.Map{ID: "ow", Name: "OW"})
	if err != nil || !strings.Contains(formattedMap, `"overworld"`) || !strings.Contains(formattedMap, `"regions": []`) {
		t.Fatalf("FormatMapJSON = (%q, %v)", formattedMap, err)
	}

	scns, err := world.ParseScenariosJSON(`[{"id":"s1","name":"Start","description":"D"}]`)
	if err != nil || len(scns) != 1 || scns[0].StartingRoomID != "start" || scns[0].Characters == nil {
		t.Fatalf("ParseScenariosJSON = (%+v, %v)", scns, err)
	}
	for _, bad := range []string{"", "null", "{}", "{not json"} {
		if _, err := world.ParseScenariosJSON(bad); err == nil || !strings.HasPrefix(err.Error(), "Invalid scenarios JSON") {
			t.Errorf("ParseScenariosJSON(%q) = %v, want Invalid scenarios JSON", bad, err)
		}
	}
	if emptyScns, err := world.FormatScenariosJSON(nil); err != nil || emptyScns != "[]" {
		t.Fatalf("FormatScenariosJSON(nil) = (%q, %v), want []", emptyScns, err)
	}
	if got := (world.Trigger{Key: ident.TriggerKey("k")}).DisplayName(); got != "K" {
		t.Fatalf("DisplayName fallback = %q", got)
	}
	if got := (world.Trigger{Key: "k", Narration: &world.TriggerNarration{Name: "Boom"}}).DisplayName(); got != "Boom" {
		t.Fatalf("DisplayName = %q", got)
	}
}

func TestSortByNameThenKeyIsCaseInsensitive(t *testing.T) {
	t.Parallel()
	items := []world.NamedCard{
		{Key: "z", Name: "Test World"},
		{Key: "b", Name: "Mist Harbour"},
		{Key: "a", Name: "apple Orchard"},
		{Key: "a1", Name: "Alpha"},
		{Key: "a0", Name: "alpha"},
	}
	world.SortByNameThenKey(items, func(c world.NamedCard) (string, string) { return c.Name, c.Key })
	got := make([]string, len(items))
	for i, it := range items {
		got[i] = it.Key
	}
	want := []string{"a0", "a1", "a", "b", "z"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("sorted keys = %v, want %v", got, want)
	}
}
