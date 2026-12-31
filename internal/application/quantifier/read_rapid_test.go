package quantifier_test

import (
	"encoding/json"
	"slices"
	"testing"

	"pgregory.net/rapid"

	"github.com/notsonormal/chronicler-engine/internal/application/quantifier"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

// An answer either names who is there or is refused. A reading that no list backs would clear the
// Characters present.
func TestEveryReadingComesFromAListOfCharactersInTheAnswer(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		names := rapid.SliceOfN(rapid.SampledFrom([]string{"ann", "bob", "Ann", "guard", ""}), 0, 5)
		answer := map[string]any{}
		var listed []string
		hasList := false
		if rapid.Bool().Draw(t, "names the Characters") {
			listed, hasList = names.Draw(t, "listed"), true
			answer["characters_present"] = listed
		}
		if rapid.Bool().Draw(t, "moves") {
			answer["movement"] = map[string]any{"destination": rapid.String().Draw(t, "destination")}
		}
		if rapid.Bool().Draw(t, "says more") {
			answer["note"] = rapid.SampledFrom([]string{"ann", "bob left", "{}"}).Draw(t, "note")
		}
		raw, err := json.Marshal(answer)
		if err != nil {
			t.Fatal(err)
		}
		before := rapid.SampledFrom([]string{"", "ann and bob are here. ", "```json\n"}).Draw(t, "before")
		after := map[bool]string{true: "\n```"}[before == "```json\n"]

		r, err := quantifier.Read(before+string(raw)+after, false, "", known)
		if hasList != (err == nil) {
			t.Fatalf("list in the answer: %v, error: %v", hasList, err)
		}
		if err != nil {
			return
		}
		for _, id := range known {
			if got, want := slices.Contains(r.Characters, id), slices.Contains(listed, string(id)); got != want {
				t.Fatalf("%s present = %v, want %v from %v", id, got, want, listed)
			}
		}
		if slices.ContainsFunc(r.Characters, func(id ident.CharacterID) bool { return !slices.Contains(known, id) }) {
			t.Fatalf("an unknown Character is present: %v", r.Characters)
		}
	})
}
