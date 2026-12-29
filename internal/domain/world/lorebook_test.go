package world_test

import (
	"slices"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func keyedLorebookForKeys(loreKeys ...string) world.Lorebook {
	entries := make([]world.LoreEntry, len(loreKeys))
	for i, key := range loreKeys {
		entries[i] = world.LoreEntry{
			Key:  ident.LoreKey("e" + string(rune('0'+i))),
			Name: "Entry " + string(rune('0'+i)),
			Mode: world.LoadKeyed,
			Keys: []string{key},
		}
	}
	return world.Lorebook{Entries: entries}
}

func matchesSingleKey(text, key string) bool {
	matches := keyedLorebookForKeys(key).MatchingKeyedEntries(nil, text)
	return slices.Contains(matches, world.LoreEntryKey("e0"))
}

func TestBoundaryScanMatchesPunctuationAndApostrophes(t *testing.T) {
	t.Parallel()
	cases := []struct {
		text string
		key  string
		want bool
	}{
		{"R.O.S.A. complex", "R.O.S.A.", true},
		{"At R.O.S.A.'s gate", "R.O.S.A.", true},
		{"Look at R.O.S.A.", "R.O.S.A.", true},
		{"R.O.S.A.complex", "R.O.S.A.", false},
		{"xR.O.S.A.", "R.O.S.A.", false},
		{"R.O.S.A.2", "R.O.S.A.", false},
		{"Laurie's notebook", "Laurie", true},
		{"Laurie\u2019s notebook", "Laurie", true},
		{"(LAURIE!)", "Laurie", true},
		{"Laurieanne arrived", "Laurie", false},
		{"McLaurie", "Laurie", false},
		{"arcade and search", "arc", false},
		{"arc2 and 2arc", "arc", false},
		{"arcade and arc", "arc", true},
		{"The   R.O.S.A.\n\t complex waits.", "r.o.s.a.   complex", true},
		{"At the café!", "Café", true},
		{"Drink caféine", "Café", false},
		{"Anything here", "   ", false},
		{"Anything here", "", false},
	}
	for _, tc := range cases {
		if got := matchesSingleKey(tc.text, tc.key); got != tc.want {
			t.Errorf("match(%q, %q) = %v, want %v", tc.text, tc.key, got, tc.want)
		}
	}
}

func TestCharacterModeDefaultsAndKeyedKeys(t *testing.T) {
	t.Parallel()
	lorebook := world.Lorebook{
		CharacterModes: []world.CharacterLoadRule{
			{CharacterID: "katryn", Mode: world.LoadKeyed},
			{CharacterID: "octal", Mode: world.LoadKeyed, Keys: []string{"Octal", " ", "the boss"}},
			{CharacterID: "laurie", Mode: world.LoadAlwaysOn},
		},
	}
	if lorebook.CharacterMode("cassie") != world.LoadAlwaysOn || lorebook.IsCharacterKeyed("cassie") {
		t.Fatal("unconfigured Character should default to always-on")
	}
	if lorebook.CharacterMode("laurie") != world.LoadAlwaysOn {
		t.Fatal("laurie should be always-on")
	}
	if !lorebook.IsCharacterKeyed("katryn") {
		t.Fatal("katryn should be keyed")
	}
	if got := lorebook.CharacterKeys("katryn", "Katryn Vance"); !slices.Equal(got, []string{"Katryn", "Katryn Vance"}) {
		t.Fatalf("katryn default keys = %v", got)
	}
	if got := lorebook.CharacterKeys("katryn", "Katryn"); !slices.Equal(got, []string{"Katryn"}) {
		t.Fatalf("single-word name keys = %v", got)
	}
	if got := lorebook.CharacterKeys("octal", "Octal"); !slices.Equal(got, []string{"Octal", "the boss"}) {
		t.Fatalf("octal configured keys = %v", got)
	}
	if got := lorebook.CharacterTags("octal", "Octal"); !slices.Equal(got, []string{"the boss"}) {
		t.Fatalf("octal tags = %v", got)
	}
	if got := lorebook.CharacterTags("katryn", "Katryn Vance"); len(got) != 0 {
		t.Fatalf("a Character without configured keys has tags %v", got)
	}
	chars := []world.Character{{ID: "katryn", CardSheet: world.CardSheet{Name: "Katryn Vance"}}}
	if got := lorebook.MatchingKeyedEntries(chars, "Ask Katryn about it."); !slices.Equal(got, []world.LoadedEntryKey{world.CharacterEntryKey("katryn")}) {
		t.Fatalf("expected katryn match, got %v", got)
	}
	if got := lorebook.MatchingKeyedEntries(chars, "Ask Katrynna about it."); len(got) != 0 {
		t.Fatalf("expected no substring match, got %v", got)
	}
}

func TestPartitionEntriesAndUnpromptedEntries(t *testing.T) {
	t.Parallel()
	lorebook := world.Lorebook{
		CharacterModes: []world.CharacterLoadRule{
			{CharacterID: "laurie", Mode: world.LoadAlwaysOn},
			{CharacterID: "katryn", Mode: world.LoadKeyed},
			{CharacterID: "octal", Mode: world.LoadKeyed, Keys: []string{"the boss"}},
		},
		Entries: []world.LoreEntry{
			{Key: "plot", Name: "Plot Outline", Text: "Outline", Mode: world.LoadAlwaysOn, Keys: []string{"outline"}},
			{Key: "rosa_complex", Name: "R.O.S.A. Complex", Text: "Base", Mode: world.LoadKeyed, Keys: []string{"R.O.S.A. complex"}},
			{Key: "rosa_org", Name: "R.O.S.A.", Text: "Org", Mode: world.LoadAlwaysOn},
			{Key: "vault", Name: "Obsidian Vault", Text: "Beneath", Mode: world.LoadKeyed, Keys: []string{"arc"}},
		},
	}
	alwaysOn, keyed := lorebook.PartitionEntries()
	if len(alwaysOn) != 2 || alwaysOn[0].Key != "plot" || alwaysOn[1].Key != "rosa_org" {
		t.Fatalf("alwaysOn = %+v", alwaysOn)
	}
	if len(keyed) != 2 || keyed[0].Key != "rosa_complex" || keyed[1].Key != "vault" {
		t.Fatalf("keyed = %+v", keyed)
	}
	chars := []world.Character{
		{ID: "laurie", CardSheet: world.CardSheet{Name: "Laurie Hayes"}},
		{ID: "katryn", CardSheet: world.CardSheet{Name: "Katryn Vance"}},
		{ID: "octal", CardSheet: world.CardSheet{Name: "Octal"}},
	}
	prompted := map[world.LoadedEntryKey]bool{world.CharacterEntryKey("katryn"): true}
	text := "Laurie reads the outline near the arcade, Katryn mentions the boss inside R.O.S.A. complex, and the boss leaves."
	got := lorebook.UnpromptedEntries(chars, text, prompted)
	want := []world.UnpromptedEntry{
		{Kind: world.EntryCharacter, Key: "octal", Name: "Octal"},
		{Kind: world.EntryLore, Key: "rosa_complex", Name: "R.O.S.A. Complex"},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("UnpromptedEntries = %+v, want %+v", got, want)
	}
	if empty := lorebook.UnpromptedEntries(chars, "   ", prompted); len(empty) != 0 {
		t.Fatalf("blank text matched %+v", empty)
	}
}
