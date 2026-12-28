package story_test

import (
	"errors"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

func TestValidateEditTextRefusesBlankInput(t *testing.T) {
	t.Parallel()
	for _, blank := range []string{"", " ", "\t\n\r "} {
		if err := story.ValidateEditText(blank); !errors.Is(err, story.ErrEmptyMessageText) {
			t.Errorf("ValidateEditText(%q) = %v, want ErrEmptyMessageText", blank, err)
		}
	}
	if err := story.ValidateEditText("spoken word"); err != nil {
		t.Errorf("ValidateEditText valid text = %v", err)
	}
}

func TestHasRetryAndIsNarrationKind(t *testing.T) {
	t.Parallel()
	cases := []struct {
		kind  story.MessageKind
		retry bool
		narr  bool
	}{
		{story.MessageOpeningNarration, true, true},
		{story.MessageNarration, true, true},
		{story.MessageEventNarration, true, true},
		{story.MessageImpersonateInput, true, false},
		{story.MessageTypedInput, false, false},
	}
	for _, tc := range cases {
		if got := story.HasRetry(tc.kind); got != tc.retry {
			t.Errorf("HasRetry(%q) = %v, want %v", tc.kind, got, tc.retry)
		}
		if got := story.IsNarrationKind(tc.kind); got != tc.narr {
			t.Errorf("IsNarrationKind(%q) = %v, want %v", tc.kind, got, tc.narr)
		}
	}
}

func TestStartStateOf(t *testing.T) {
	t.Parallel()
	s0 := story.SwipeState{CurrentRoomID: "r0", AddedRooms: map[ident.RoomID]story.AddedRoom{}, Encounters: map[ident.CharacterID]story.Encounter{}}
	s1 := story.SwipeState{CurrentRoomID: "r1", AddedRooms: map[ident.RoomID]story.AddedRoom{}, Encounters: map[ident.CharacterID]story.Encounter{}, CharactersPresent: []ident.CharacterID{"alec"}}
	s2 := story.SwipeState{
		CurrentRoomID: "added_loft", PlayerChosenRoom: true,
		AddedRooms: map[ident.RoomID]story.AddedRoom{"added_loft": {ID: "added_loft", Name: "Loft"}},
		Encounters: map[ident.CharacterID]story.Encounter{},
	}

	opening := []story.Message{{
		ID: 1, Kind: story.MessageOpeningNarration, ActiveSwipeIndex: 2,
		Swipes: []story.Swipe{{Index: 0, Authored: true, State: s0}, {Index: 1, Authored: true, State: s1}, {Index: 2, State: s2}},
	}}
	got, ok := story.StartStateOf(opening)
	if !ok || got.CurrentRoomID != "added_loft" || !got.PlayerChosenRoom || got.AddedRooms["added_loft"].Name != "Loft" {
		t.Fatalf("opening start state = %+v (ok=%v)", got, ok)
	}
	if len(got.CharactersPresent) != 1 || got.CharactersPresent[0] != "alec" {
		t.Fatalf("opening start state lost the second Scenario's characters: %+v", got.CharactersPresent)
	}

	// Mutating the returned copy must not affect the source SwipeState.
	got.CharactersPresent[0] = "changed"
	if opening[0].Swipes[1].State.CharactersPresent[0] != "alec" {
		t.Fatalf("StartStateOf aliased source CharactersPresent")
	}

	// For a later Message, StartStateOf uses the previous Message's active Swipe.
	two := []story.Message{
		{ID: 1, Kind: story.MessageOpeningNarration, ActiveSwipeIndex: 0, Swipes: []story.Swipe{{Index: 0, State: s0}}},
		{ID: 2, Kind: story.MessageNarration, ActiveSwipeIndex: 0, Swipes: []story.Swipe{{Index: 0, State: s1}}},
	}
	prev, ok := story.StartStateOf(two)
	if !ok || prev.CurrentRoomID != "r0" || len(prev.CharactersPresent) != 0 {
		t.Fatalf("later Message start state = %+v (ok=%v), want r0 with no characters", prev, ok)
	}
}
