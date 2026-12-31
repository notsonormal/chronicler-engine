package sqlite

import (
	"reflect"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

func TestDecodeSwipeStateToleratesLegacyCurrentlyMeetingAndOmitsItOnEncode(t *testing.T) {
	t.Parallel()
	legacy := `{
		"current_room_id":"living_room",
		"added_rooms":{},
		"player_chosen_room":false,
		"characters_present":["aria"],
		"encounters":{"aria":{"times_met":3,"currently_meeting":true},"bram":{"times_met":1,"currently_meeting":false}},
		"fired_triggers":[],
		"loaded_entries":{"characters":{},"lore":{}},
		"objectives":{}
	}`
	got, err := decodeSwipeState(legacy)
	if err != nil {
		t.Fatalf("decodeSwipeState(legacy): %v", err)
	}
	wantEncounters := map[ident.CharacterID]story.Encounter{
		"aria": {TimesMet: 3},
		"bram": {TimesMet: 1},
	}
	if !reflect.DeepEqual(got.Encounters, wantEncounters) {
		t.Fatalf("Encounters = %+v, want %+v", got.Encounters, wantEncounters)
	}

	encoded, err := encodeSwipeState(got)
	if err != nil {
		t.Fatalf("encodeSwipeState: %v", err)
	}
	if strings.Contains(encoded, "currently_meeting") {
		t.Fatalf("re-encoded SwipeState still contains currently_meeting: %s", encoded)
	}
}
