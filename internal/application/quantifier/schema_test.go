package quantifier_test

import (
	"encoding/json"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/quantifier"
)

func TestTheAnswerSchemaNamesTheKnownCharactersAndKeepsTheOrderOfThePrompt(t *testing.T) {
	t.Parallel()
	const movement = `{"type":"object","properties":{` +
		`"type":{"type":["string","null"]},"destination":{"type":["string","null"]},` +
		`"new_room_description":{"type":["string","null"]},"new_room_region":{"type":["string","null"]},` +
		`"new_room_joins":{"type":["string","null"]},"new_room_direction":{"type":["string","null"]}},` +
		`"required":["type","destination","new_room_description","new_room_region","new_room_joins","new_room_direction"],` +
		`"additionalProperties":false}`
	want := func(character string) string {
		return `{"type":"object","properties":{"characters_present":{"type":"array","items":` + character +
			`},"movement":` + movement + `},"required":["characters_present","movement"],"additionalProperties":false}`
	}
	got, err := json.Marshal(quantifier.AnswerSchema(known).Schema)
	if err != nil || string(got) != want(`{"type":"string","enum":["ann","bob"]}`) {
		t.Errorf("%v\n%s", err, got)
	}
	got, err = json.Marshal(quantifier.AnswerSchema(nil).Schema)
	if err != nil || string(got) != want(`{"type":"string"}`) {
		t.Errorf("a World with no Characters: %v\n%s", err, got)
	}
}

// A strict schema makes the model write each field, so a turn with no move comes back full of nulls.
func TestAnAnswerInTheSchemaWithNoMoveIsReadAsNoMove(t *testing.T) {
	t.Parallel()
	r, err := quantifier.Read(`{"characters_present":["ann"],"movement":{"type":null,"destination":null,`+
		`"new_room_description":null,"new_room_region":null,"new_room_joins":null,"new_room_direction":null}}`, false, "", known)
	if err != nil || len(r.Characters) != 1 || r.Destination != "" || r.NewRoom != "" {
		t.Fatalf("%+v %v", r, err)
	}
}
