package importcheck_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/importcheck"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func baseValidGameImport() ports.GameImport {
	return ports.GameImport{
		ReuseWorld: true,
		Game: story.Game{
			WorldKey:    "w1",
			PersonaKey:  "p1",
			Name:        "g1",
			DisplayName: "Game 1",
			Settings: story.GameSettings{
				NarratorMode: world.ModeNovel,
				Perspective:  world.PerspectiveThird,
				Tense:        world.TensePast,
			},
		},
		Messages: []ports.ImportedMessage{{
			SourceID: 1,
			Kind:     story.MessageOpeningNarration,
			Swipes:   []ports.ImportedSwipe{{Swipe: story.NewSwipe{Text: "Opening."}}},
		}},
	}
}

func TestGameImportValidateHistoryCutsAndPlayerChanges(t *testing.T) {
	t.Parallel()

	valid := baseValidGameImport()
	valid.Messages[0].Swipes[0].HistoryCuts = []ports.ImportedHistoryCut{{
		Cut: story.NewHistoryCutRecord{
			FirstLeftMessageID: 1,
			LastLeftMessageID:  1,
		},
	}}
	valid.PlayerChanges = []story.PlayerChange{{
		TargetKind: story.CardPersona,
		Field:      story.FieldSecrets,
		NewText:    "Secret.",
	}}
	if err := importcheck.ValidateGameImport(valid); err != nil {
		t.Fatalf("valid ValidateGameImport() = %v", err)
	}

	cases := []struct {
		name   string
		mutate func(*ports.GameImport)
		want   string
	}{
		{
			name: "history cut non-positive first_left_message_id",
			mutate: func(imp *ports.GameImport) {
				imp.Messages[0].Swipes[0].HistoryCuts = []ports.ImportedHistoryCut{{
					Cut: story.NewHistoryCutRecord{FirstLeftMessageID: 0, LastLeftMessageID: 1},
				}}
			},
			want: "positive first_left_message_id",
		},
		{
			name: "history cut last precedes first",
			mutate: func(imp *ports.GameImport) {
				imp.Messages[0].Swipes[0].HistoryCuts = []ports.ImportedHistoryCut{{
					Cut: story.NewHistoryCutRecord{FirstLeftMessageID: 2, LastLeftMessageID: 1},
				}}
			},
			want: "precedes",
		},
		{
			name: "history cut unknown first_left_message_id",
			mutate: func(imp *ports.GameImport) {
				imp.Messages[0].Swipes[0].HistoryCuts = []ports.ImportedHistoryCut{{
					Cut: story.NewHistoryCutRecord{FirstLeftMessageID: 99, LastLeftMessageID: 99},
				}}
			},
			want: "unknown first_left_message_id",
		},
		{
			name: "history cut unknown last_left_message_id",
			mutate: func(imp *ports.GameImport) {
				imp.Messages[0].Swipes[0].HistoryCuts = []ports.ImportedHistoryCut{{
					Cut: story.NewHistoryCutRecord{FirstLeftMessageID: 1, LastLeftMessageID: 99},
				}}
			},
			want: "unknown last_left_message_id",
		},
		{
			name: "invalid player change",
			mutate: func(imp *ports.GameImport) {
				imp.PlayerChanges = []story.PlayerChange{{
					TargetKind: story.CardPersona,
					TargetID:   "should-be-empty",
					Field:      story.FieldSecrets,
				}}
			},
			want: "empty target id",
		},
		{
			name: "duplicate player change slot",
			mutate: func(imp *ports.GameImport) {
				imp.PlayerChanges = []story.PlayerChange{
					{TargetKind: story.CardPersona, Field: story.FieldSecrets, NewText: "A"},
					{TargetKind: story.CardPersona, Field: story.FieldSecrets, NewText: "B"},
				}
			},
			want: "duplicate player change",
		},
		{
			name: "unknown nudges setting",
			mutate: func(imp *ports.GameImport) {
				imp.Game.Settings.Nudges = "bogus"
			},
			want: "Unknown nudges setting",
		},
		{
			name: "unknown events setting",
			mutate: func(imp *ports.GameImport) {
				imp.Game.Settings.Events = "bogus"
			},
			want: "Unknown events setting",
		},
		{
			name: "invalid free persona colour",
			mutate: func(imp *ports.GameImport) {
				imp.FreePersona = &world.Persona{
					Key:       "p1",
					CardSheet: world.CardSheet{Name: "Hero", Colour: "red"},
				}
			},
			want: "hex",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			imp := baseValidGameImport()
			tc.mutate(&imp)
			err := importcheck.ValidateGameImport(imp)
			if !errors.Is(err, errtext.ErrInvalidInput) {
				t.Fatalf("err = %v, want ErrInvalidInput", err)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %q, want substring %q", err.Error(), tc.want)
			}
		})
	}
}

func TestWorldImportRejectsInvalidCardColour(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		imp  ports.WorldImport
	}{
		{
			name: "character bad colour",
			imp: ports.WorldImport{
				World:      world.World{WorldMeta: world.WorldMeta{Key: "w1"}},
				Characters: []world.Character{{WorldKey: "w1", ID: "c1", CardSheet: world.CardSheet{Name: "C1", Colour: "#fff"}}},
			},
		},
		{
			name: "persona bad colour",
			imp: ports.WorldImport{
				World:    world.World{WorldMeta: world.WorldMeta{Key: "w1"}},
				Personas: []world.Persona{{WorldKey: "w1", Key: "p1", CardSheet: world.CardSheet{Name: "P1", Colour: "#zzzzzz"}}},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := importcheck.ValidateWorldImport(tc.imp)
			if !errors.Is(err, errtext.ErrInvalidInput) {
				t.Fatalf("err = %v, want ErrInvalidInput", err)
			}
		})
	}
}
