package quantifier_test

import (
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
	if got := string(quantifier.AnswerSchema(known).Schema); got != want(`{"type":"string","enum":["ann","bob"]}`) {
		t.Errorf("%s", got)
	}
	if got := string(quantifier.AnswerSchema(nil).Schema); got != want(`{"type":"string"}`) {
		t.Errorf("a World with no Characters: %s", got)
	}
}

// A strict schema makes the model write each field, so an answer with no move comes back full of nulls.
func TestAnAnswerInTheSchemaWithNoMoveIsReadAsNoMove(t *testing.T) {
	t.Parallel()
	r, err := quantifier.Read(`{"characters_present":["ann"],"movement":{"type":null,"destination":null,`+
		`"new_room_description":null,"new_room_region":null,"new_room_joins":null,"new_room_direction":null}}`, false, "", known)
	if err != nil || len(r.Present) != 1 || r.Destination != "" || r.NewRoomDescription != "" {
		t.Fatalf("%+v %v", r, err)
	}
}
