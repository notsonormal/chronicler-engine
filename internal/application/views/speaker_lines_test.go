package views_test

import (
	"context"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func TestSpeakerLinesSharedBetweenStoryLogAndStoryHistory(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	f := newHistoryFixture(t, func(s *ports.Shipped) {
		s.Presets = append(s.Presets,
			preset.Preset{
				ID:            "sys_on",
				Name:          "Speaker On",
				Type:          preset.System,
				AllowedModes:  []world.NarratorMode{world.ModeNovel},
				SpeakerMarkup: true,
			},
			preset.Preset{
				ID:            "sys_off",
				Name:          "Speaker Off",
				Type:          preset.System,
				AllowedModes:  []world.NarratorMode{world.ModeNovel},
				SpeakerMarkup: false,
			},
		)
		bundle := s.DefaultSettings.ModeDefaults[world.ModeNovel]
		bundle.System = "sys_on"
		s.DefaultSettings.ModeDefaults[world.ModeNovel] = bundle
		s.Worlds[0].SystemPreset = "sys_off"
		s.Worlds[0].Scenarios[0].Text = "Ann: \"Opening line.\""
		s.Characters = append(s.Characters, world.Character{
			ID:       "cora",
			WorldKey: "tower",
			CardSheet: world.CardSheet{
				Name:         "Cora",
				ProfileImage: "/images/cora.png",
			},
		})
		for i := range s.Personas {
			if s.Personas[i].Key == "amy" {
				s.Personas[i].HeadshotImage = "data/images/amy_head.png"
			}
		}
	})

	if err := f.store.Update(ctx, f.game, func(tx ports.GameTx) error {
		g, err := tx.Game()
		if err != nil {
			return err
		}
		g.Settings.Presets.System = "sys_on"
		if err := tx.UpdateGameSettings(g.DisplayName, g.Settings); err != nil {
			return err
		}
		st := story.SwipeState{CurrentRoomID: "roof"}
		_, err = tx.SaveText(
			story.NewMessage{Kind: story.MessageTypedInput, Swipe: story.NewSwipe{Text: "Ann: \"Input stays plain.\"", State: st}},
			story.NewMessage{
				Kind: story.MessageNarration,
				Swipe: story.NewSwipe{
					Text:  "Ann: \"Hello.\"\nAnn: `Inner check.`\nBob: \"No portrait.\"\nCora: \"Profile portrait.\"\nAmy: \"Glad to be here.\"",
					State: st,
				},
			},
		)
		return err
	}); err != nil {
		t.Fatal(err)
	}

	logView, err := f.reader.StoryLog(ctx, f.game, 0)
	if err != nil {
		t.Fatal(err)
	}
	histView, err := f.reader.StoryHistory(ctx, f.game, 1)
	if err != nil {
		t.Fatal(err)
	}

	if len(logView.Entries) != 3 || len(histView.Entries) != 3 {
		t.Fatalf("entries log=%d hist=%d, want 3 each", len(logView.Entries), len(histView.Entries))
	}
	// Opening follows worldPreset (sys_off), Input stays false.
	if len(logView.Entries[0].SpeakerParts) != 0 || len(histView.Entries[0].SpeakerParts) != 0 {
		t.Fatalf("opening should not parse when world preset disables speaker markup")
	}
	if len(logView.Entries[1].SpeakerParts) != 0 || len(histView.Entries[1].SpeakerParts) != 0 {
		t.Fatalf("input must never parse as speaker lines")
	}

	logParts := logView.Entries[2].SpeakerParts
	histParts := histView.Entries[2].SpeakerParts
	if len(logParts) != 4 || len(histParts) != 4 {
		t.Fatalf("narration parts log=%d hist=%d, want 4", len(logParts), len(histParts))
	}
	for i := range logParts {
		if logParts[i].SpeakerName != histParts[i].SpeakerName ||
			logParts[i].ImageURL != histParts[i].ImageURL ||
			logParts[i].Color != histParts[i].Color ||
			len(logParts[i].Lines) != len(histParts[i].Lines) {
			t.Errorf("part %d mismatch between log %+v and hist %+v", i, logParts[i], histParts[i])
		}
	}
	if logParts[0].ImageURL != "/data/images/ann.png" {
		t.Errorf("Ann ImageURL = %q, want /data/images/ann.png", logParts[0].ImageURL)
	}
	if logParts[1].ImageURL != "" {
		t.Errorf("Bob ImageURL = %q, want empty", logParts[1].ImageURL)
	}
	if logParts[2].ImageURL != "/images/cora.png" {
		t.Errorf("Cora ImageURL = %q, want /images/cora.png", logParts[2].ImageURL)
	}
	if logParts[3].ImageURL != "/data/images/amy_head.png" {
		t.Errorf("Persona ImageURL = %q, want /data/images/amy_head.png", logParts[3].ImageURL)
	}
	seenColors := map[string]bool{}
	for _, p := range logParts {
		if p.Color == "" {
			t.Errorf("speaker %q got empty color", p.SpeakerName)
		}
		if seenColors[p.Color] {
			t.Errorf("duplicate palette color %q", p.Color)
		}
		seenColors[p.Color] = true
	}

	// Missing preset IDs degrade gracefully without error.
	if err := memstore.SetLegacyGamePresets(f.store, f.game, world.ModeNovel, settings.ModePresetBundle{
		System:         ident.PresetID("missing_preset"),
		Quantifier:     "quantifier_default",
		ObjectiveCheck: "objective_check_default",
		Impersonate:    "impersonate_default",
		Options:        "options_default",
	}); err != nil {
		t.Fatal(err)
	}
	logAfter, err := f.reader.StoryLog(ctx, f.game, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(logAfter.Entries[2].SpeakerParts) != 0 {
		t.Fatalf("expected nil SpeakerParts when preset missing, got %+v", logAfter.Entries[2].SpeakerParts)
	}
}
