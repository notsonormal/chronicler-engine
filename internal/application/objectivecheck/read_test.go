package objectivecheck

import (
	"errors"
	"reflect"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func asked() []world.Objective {
	return []world.Objective{{Key: "free_cassie"}, {Key: "find_car"}}
}

// [docs/specs/objectives.md] SCENARIO: 14
func TestReadGivesTheObjectivesThatTheAnswerMarksDone(t *testing.T) {
	t.Parallel()
	ran := []story.CompletedObjective{{Key: "free_cassie", Quote: "Cassie ran out."}}
	const list = `[{"key": "free_cassie", "done": true, "quote": " Cassie ran out. "}, {"key": "find_car", "done": false, "quote": null}]`
	cases := []struct {
		name, answer string
		want         []story.CompletedObjective
	}{
		{"a plain list", list, ran},
		{"a code fence", "Sure:\n```json\n" + list + "\n```", ran},
		{"a list inside other text", "Here is what happened: " + list + " That is all.", ran},
		{"an empty list", `[]`, nil},
		{"a blank quote and no quote", `[{"key": "free_cassie", "done": true}, {"key": "find_car", "done": true, "quote": "   "}]`,
			[]story.CompletedObjective{{Key: "free_cassie"}, {Key: "find_car"}}},
		{"a quote that is no text", `[{"key": "free_cassie", "done": true, "quote": 7}]`, []story.CompletedObjective{{Key: "free_cassie"}}},
		{"done as text or a number", `[{"key": "free_cassie", "done": "true"}, {"key": "find_car", "done": 1}]`, nil},
		{"no done", `[{"key": "free_cassie"}]`, nil},
		{"a key that was not asked", `[{"key": "hallucinated", "done": true}]`, nil},
		{"a key that comes twice", `[{"key": "free_cassie", "done": true, "quote": "Cassie ran out."}, {"key": "free_cassie", "done": true, "quote": "Again."}]`, ran},
		{"an unknown field", `[{"key": "free_cassie", "done": true, "quote": "Cassie ran out.", "why": "x"}]`, ran},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := Read(tc.answer, false, "{}", asked())
			if err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("Read = (%+v, %v), want %+v", got, err, tc.want)
			}
		})
	}
}

// [docs/specs/objectives.md] SCENARIO: 14
func TestReadRefusesAWholeAnswerThatItCannotRead(t *testing.T) {
	t.Parallel()
	const good = `{"key": "free_cassie", "done": true}`
	cases := []struct {
		name, answer string
		cut          bool
		want         ports.ModelErrorKind
	}{
		{"cut off", "[" + good + "]", true, ports.ErrTooLong},
		{"only text", "Cassie seems free to me.", false, ports.ErrParse},
		{"no list", good, false, ports.ErrParse},
		{"an item that is no object", "[" + good + `, "find_car"]`, false, ports.ErrParse},
		{"an item without a key", "[" + good + `, {"done": true}]`, false, ports.ErrParse},
		{"a key that is no text", "[" + good + `, {"key": 3}]`, false, ports.ErrParse},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := Read(tc.answer, tc.cut, "{}", asked())
			var refused *ports.ModelError
			if !errors.As(err, &refused) || refused.Kind != tc.want || got != nil {
				t.Fatalf("Read = (%+v, %v), want a refusal of kind %v", got, err, tc.want)
			}
		})
	}
}
