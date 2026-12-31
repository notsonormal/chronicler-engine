package quantifier

import (
	"encoding/json"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

type schemaNode struct {
	Type       any         `json:"type"`
	Enum       any         `json:"enum,omitempty"`
	Items      *schemaNode `json:"items,omitempty"`
	Properties any         `json:"properties,omitempty"`
	Required   []string    `json:"required,omitempty"`
	// A pointer, because strict schemas need an explicit false.
	AdditionalProperties *bool `json:"additionalProperties,omitempty"`
}

// The property structs keep the order of the prompt: a model that a schema holds writes its fields in
// the order of the schema, and a map would sort them.
type answerProperties struct {
	CharactersPresent schemaNode `json:"characters_present"`
	Movement          schemaNode `json:"movement"`
}

type movementProperties struct {
	Type               schemaNode `json:"type"`
	Destination        schemaNode `json:"destination"`
	NewRoomDescription schemaNode `json:"new_room_description"`
	NewRoomRegion      schemaNode `json:"new_room_region"`
	NewRoomJoins       schemaNode `json:"new_room_joins"`
	NewRoomDirection   schemaNode `json:"new_room_direction"`
}

func object(properties any, required ...string) schemaNode {
	closed := false
	return schemaNode{Type: "object", Properties: properties, Required: required, AdditionalProperties: &closed}
}

// AnswerSchema describes the answer that Read takes, with the known ids as the only Characters.
func AnswerSchema(known []ident.CharacterID) *ports.AnswerSchema {
	character := schemaNode{Type: "string"}
	if len(known) > 0 { // Providers refuse an empty enum.
		character.Enum = known
	}
	text := schemaNode{Type: []string{"string", "null"}}
	raw, err := json.Marshal(object(answerProperties{
		CharactersPresent: schemaNode{Type: "array", Items: &character},
		Movement: object(movementProperties{
			Type: text, Destination: text, NewRoomDescription: text,
			NewRoomRegion: text, NewRoomJoins: text, NewRoomDirection: text,
		}, "type", "destination", "new_room_description", "new_room_region", "new_room_joins", "new_room_direction"),
	}, "characters_present", "movement"))
	if err != nil {
		panic(err) // Only a type that JSON cannot hold fails, and the types above are fixed.
	}
	return &ports.AnswerSchema{Name: "room_report", Schema: raw}
}
