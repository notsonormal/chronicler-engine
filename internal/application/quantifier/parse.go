package quantifier

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/calls"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
)

type Result struct {
	Characters  []ident.CharacterID
	Destination string
	NewRoom     string
	Region      rules.AddedRoomRegion
	Joins       string
	Direction   string
}

type answerJSON struct {
	CharactersPresent *[]string `json:"characters_present"`
	NPCsInRoom        *[]string `json:"npcs_in_room"`
	Movement          *struct {
		Destination        *string `json:"destination"`
		NewRoomDescription *string `json:"new_room_description"`
		// Raw, so that a slip in an optional field never costs the Characters or the movement.
		NewRoomRegion    json.RawMessage `json:"new_room_region"`
		NewRoomJoins     json.RawMessage `json:"new_room_joins"`
		NewRoomDirection json.RawMessage `json:"new_room_direction"`
	} `json:"movement"`
}

func addedRoomRegion(raw json.RawMessage) rules.AddedRoomRegion {
	if string(raw) == "null" {
		return rules.AddedRoomRegion{Outside: true}
	}
	return rules.AddedRoomRegion{Named: ident.RegionID(optionalText(raw))}
}

func optionalText(raw json.RawMessage) string {
	var text string
	if json.Unmarshal(raw, &text) != nil {
		return ""
	}
	return strings.TrimSpace(text)
}

func parseJSON(response string) (answerJSON, error) {
	var candidates []string
	candidates = append(candidates, response)
	if fenced, ok := calls.JSONFence(response); ok {
		candidates = append(candidates, fenced)
	}
	if object, ok := calls.JSONObjectIn(response); ok {
		candidates = append(candidates, object)
	}
	var last error
	for _, text := range candidates {
		var parsed answerJSON
		if err := json.Unmarshal([]byte(text), &parsed); err != nil {
			last = err
			continue
		}
		return parsed, nil
	}
	return answerJSON{}, last
}

// Read refuses an answer without a list of Characters. An empty list says that nobody is there, so a
// missing one must never be read as an empty one: that would clear the Characters present.
func Read(answer string, stoppedAtLimit bool, rawResponse string, known []ident.CharacterID) (Result, error) {
	if stoppedAtLimit {
		return Result{}, &ports.ModelError{Kind: ports.ErrTooLong, RawResponse: rawResponse}
	}
	refused := func(detail string) (Result, error) {
		return Result{}, &ports.ModelError{
			Kind: ports.ErrParse, ExpectedFormat: ports.ParseFormatRoomReport, RawResponse: rawResponse, Detail: detail,
		}
	}
	parsed, err := parseJSON(strings.TrimSpace(answer))
	if err != nil {
		return refused(err.Error())
	}
	ids := parsed.CharactersPresent
	if ids == nil {
		ids = parsed.NPCsInRoom
	}
	if ids == nil {
		return refused("the answer has no characters_present list")
	}
	var result Result
	for _, raw := range *ids {
		id := ident.CharacterID(raw)
		if slices.Contains(known, id) && !slices.Contains(result.Characters, id) {
			result.Characters = append(result.Characters, id)
		}
	}
	if m := parsed.Movement; m != nil {
		if m.Destination != nil {
			result.Destination = *m.Destination
		}
		if m.NewRoomDescription != nil {
			result.NewRoom = *m.NewRoomDescription
		}
		result.Region = addedRoomRegion(m.NewRoomRegion)
		result.Joins, result.Direction = optionalText(m.NewRoomJoins), optionalText(m.NewRoomDirection)
	}
	return result, nil
}
