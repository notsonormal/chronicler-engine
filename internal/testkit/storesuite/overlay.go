package storesuite

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func overlayGroup() group { //nolint:dupl // a list of scenarios, as the other groups are
	return group{
		Name: "overlay",
		Scenarios: []scenario{
			{Name: "shipped_isolation_and_sorting", Run: testShippedIsolation},
			{Name: "world_copy_and_sections", Run: testWorldSections},
			{Name: "create_world_atomic_and_concurrent", Run: testCreateWorldAtomicAndConcurrent},
			{Name: "delete_world_and_tombstones", Run: testDeleteWorldAndTombstones},
			{Name: "character_and_persona_tombstones", Run: testCardTombstones},
			{Name: "presets_readonly_validation_and_inuse", Run: testPresets},
			{Name: "objective_check_preset_of_games_and_mode_defaults", Run: testObjectiveCheckPreset},
			{Name: "presets_concurrent_delete_and_reference", Run: testPresetDeleteRace},
			{Name: "missing_reads_record_kinds", Run: testMissingReadRecords},
			{Name: "import_world_atomic_and_rollback", Run: testImportWorldAtomic},
			{Name: "world_image_gc_and_protection", Run: testWorldImageGCAndProtection},
			{Name: "update_world_active_room_guard", Run: testUpdateWorldActiveRoomGuard},
		},
	}
}

func testShippedIsolation(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, _ storetest.Backend) {
		ws, err := env.Store.Worlds(ctx)
		storetest.WantOK(t, "Worlds", err)
		if len(ws) != 2 || ws[0].Key != "alpha" || ws[1].Key != "beta" {
			t.Fatalf("Worlds order = %+v, want [alpha, beta]", ws)
		}
		ws[0].Name = "MUTATED"
		ws[0].StoryFrame = "MUTATED"
		ws[0].WritingStyle = "MUTATED"
		ws[0].Scenarios[0].Characters[0] = "MUTATED"
		ws[0].Map.Regions[0].Rooms[0].Exits["north"] = "MUTATED"
		ws[0].Triggers[0].Loads.Characters[0] = "MUTATED"
		ws[0].Lorebook.Entries[0].Keys[0] = "MUTATED"

		w, err := env.Store.World(ctx, "alpha")
		storetest.WantOK(t, "World alpha", err)
		if w.Name != "Alpha Keep" || w.StoryFrame != "Raise the stakes." || w.WritingStyle != "Dry and plain." ||
			w.Scenarios[0].Characters[0] != "bram" || w.Map.Regions[0].Rooms[0].Exits["north"] != "hall" ||
			w.Triggers[0].Loads.Characters[0] != "aria" || w.Lorebook.Entries[0].Keys[0] != "bell" ||
			len(w.Triggers) != 2 || w.Triggers[1].Nudge != "Mention the bell." ||
			w.Triggers[1].Every == nil || *w.Triggers[1].Every != 3 {
			t.Fatalf("shipped world mutated or lost fields through returned copy: %+v", w)
		}

		chars, err := env.Store.Characters(ctx, "alpha")
		storetest.WantOK(t, "Characters alpha", err)
		if len(chars) != 2 || chars[0].ID != "aria" || chars[1].ID != "bram" {
			t.Fatalf("Characters order = %+v", chars)
		}
		chars[0].Inventory[0] = "MUTATED"
		chars[0].Relationships[0].Static = "MUTATED"
		c, err := env.Store.Character(ctx, "alpha", "aria")
		storetest.WantOK(t, "Character aria", err)
		if c.Inventory[0] != "lantern" || c.Relationships[0].Static != "Old rival" {
			t.Fatalf("shipped character mutated: %+v", c)
		}

		ps, err := env.Store.Personas(ctx)
		storetest.WantOK(t, "Personas", err)
		if len(ps) != 2 || ps[0].Key != "hero-alpha" || ps[1].Key != "traveler-free" {
			t.Fatalf("Personas order = %+v", ps)
		}
		ps[0].Inventory[0] = "MUTATED"
		p, err := env.Store.Persona(ctx, "hero-alpha")
		storetest.WantOK(t, "Persona hero-alpha", err)
		if p.Inventory[0] != "journal" {
			t.Fatalf("shipped persona mutated: %+v", p)
		}

		presets, err := env.Store.Presets(ctx)
		storetest.WantOK(t, "Presets", err)
		if len(presets) != 5 || presets[0].ID != "imp-default" || presets[4].ID != "sys-default" {
			t.Fatalf("Presets order = %+v", presets)
		}
		presets[0].AllowedModes[0] = "MUTATED"
		pr, err := env.Store.Preset(ctx, "imp-default")
		storetest.WantOK(t, "Preset imp-default", err)
		if pr.AllowedModes[0] != world.ModeNovel {
			t.Fatalf("shipped preset mutated: %+v", pr)
		}

		storetest.WantOK(t, "DeleteCharacter beta/aria", storetest.DeleteCharacter(ctx, env.Store, "beta", "aria"))
		empty, err := env.Store.Characters(ctx, "beta")
		storetest.WantOK(t, "Characters beta empty", err)
		if empty == nil || len(empty) != 0 {
			t.Fatalf("Characters beta = %#v, want non-nil empty slice", empty)
		}
	})
}

func noEdit(*world.Contents) error { return nil }

func testWorldSections(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, _ storetest.Backend) {
		shippedAlpha := storetest.ShippedWorldAlpha()
		storetest.WantOK(t, "UpdateWorld alpha", env.Store.UpdateWorld(ctx, "alpha", storetest.OnWorld(func(w *world.World) error {
			if w.Characters != nil {
				t.Errorf("the edit got the Characters: %+v", w.Characters)
			}
			w.Name = "Alpha Edited"
			w.StoryFrame = "Escalate gently."
			w.WritingStyle = "Plain, dry prose."
			return nil
		})))
		w, err := env.Store.World(ctx, "alpha")
		storetest.WantOK(t, "World alpha", err)
		if w.Name != "Alpha Edited" || w.StoryFrame != "Escalate gently." || w.WritingStyle != "Plain, dry prose." ||
			len(w.Triggers) != 2 || w.Triggers[1].Nudge != "Mention the bell." ||
			w.Triggers[1].Every == nil || *w.Triggers[1].Every != 3 ||
			len(w.Lorebook.Entries) != 1 || len(w.Objectives) != 2 {
			t.Fatalf("first UpdateWorld did not seed sections or fields: %+v", w)
		}

		newTrigs := []world.Trigger{{
			Key: "t-custom", CharacterID: "aria", Nudge: "Mention the bell.", Every: storetest.IntPtr(3),
		}}
		storetest.WantOK(t, "UpdateWorld Triggers", env.Store.UpdateWorld(ctx, "alpha", storetest.OnWorld(func(w *world.World) error {
			w.Triggers = newTrigs
			return nil
		})))
		newTrigs[0].Key = "changed after the save"
		storetest.WantOK(t, "UpdateWorld again", env.Store.UpdateWorld(ctx, "alpha", storetest.OnWorld(func(w *world.World) error {
			w.Name = "Alpha Edited Again"
			return nil
		})))
		w, err = env.Store.World(ctx, "alpha")
		storetest.WantOK(t, "World alpha again", err)
		if w.Name != "Alpha Edited Again" || w.StoryFrame != "Escalate gently." || w.WritingStyle != "Plain, dry prose." ||
			len(w.Triggers) != 1 || w.Triggers[0].Key != "t-custom" ||
			w.Triggers[0].Nudge != "Mention the bell." || w.Triggers[0].Every == nil || *w.Triggers[0].Every != 3 ||
			!reflect.DeepEqual(w.Lorebook, shippedAlpha.Lorebook) || !reflect.DeepEqual(w.Objectives, shippedAlpha.Clone().Objectives) {
			t.Fatalf("UpdateWorld lost sections or fields: %+v", w)
		}

		refused := errors.New("refused")
		env.Commits.Reset()
		if err := env.Store.UpdateWorld(ctx, "alpha", storetest.OnWorld(func(w *world.World) error {
			w.Name = "Half done"
			w.Triggers[0].Key = "half_done"
			w.Objectives = nil
			return refused
		})); err != refused { //nolint:errorlint // the error of the edit must come back unwrapped
			t.Fatalf("UpdateWorld returned %v, want the error of the edit itself", err)
		}
		storetest.WantErr(t, "UpdateWorld changes the key", env.Store.UpdateWorld(ctx, "alpha", storetest.OnWorld(func(w *world.World) error {
			w.Key = "beta"
			return nil
		})), errtext.ErrInvalidInput)
		storetest.AssertCommits(t, "refused edits", env.Commits, 0)
		after, err := env.Store.World(ctx, "alpha")
		storetest.WantOK(t, "World alpha after refused edits", err)
		if !reflect.DeepEqual(after, w) {
			t.Fatalf("a refused edit changed the World:\n%+v\nwant\n%+v", after, w)
		}

		const editors = 8
		errs := make([]error, editors)
		var wg sync.WaitGroup
		for i := range editors {
			wg.Go(func() {
				errs[i] = env.Store.UpdateWorld(ctx, "alpha", storetest.OnWorld(func(w *world.World) error {
					w.Description += "+"
					return nil
				}))
			})
		}
		wg.Wait()
		storetest.WantOK(t, "UpdateWorld at the same time", errors.Join(errs...))
		edited, err := env.Store.World(ctx, "alpha")
		storetest.WantOK(t, "World alpha after edits at the same time", err)
		if want := w.Description + strings.Repeat("+", editors); edited.Description != want {
			t.Fatalf("edits at the same time left %q, want %q", edited.Description, want)
		}

		shippedBeta := storetest.ShippedWorldBeta()
		storetest.WantOK(t, "UpdateWorld beta", env.Store.UpdateWorld(ctx, "beta", storetest.OnWorld(func(w *world.World) error {
			w.Triggers = []world.Trigger{{Key: "t-custom"}}
			return nil
		})))
		beta, err := env.Store.World(ctx, "beta")
		storetest.WantOK(t, "World beta", err)
		if beta.Name != "Beta Harbor" || beta.StoryFrame != shippedBeta.StoryFrame ||
			beta.WritingStyle != shippedBeta.WritingStyle || len(beta.Triggers) != 1 || beta.Triggers[0].Key != "t-custom" {
			t.Fatalf("UpdateWorld did not store the shipped meta: %+v", beta)
		}

		gammaMeta := world.WorldMeta{Key: "gamma", Name: "Gamma", StoryFrame: "Gamma frame.", WritingStyle: "Gamma style."}
		storetest.WantOK(t, "CreateWorld gamma", env.Store.CreateWorld(ctx, gammaMeta))
		gamma, err := env.Store.World(ctx, "gamma")
		storetest.WantOK(t, "World gamma", err)
		if gamma.Name != "Gamma" || gamma.StoryFrame != gammaMeta.StoryFrame || gamma.WritingStyle != gammaMeta.WritingStyle ||
			len(gamma.Triggers) != 0 || len(gamma.Lorebook.Entries) != 0 || len(gamma.Objectives) != 0 {
			t.Fatalf("new world sections not empty or fields lost: %+v", gamma)
		}

		storetest.WantReadErr(t, "UpdateWorld missing", env.Store.UpdateWorld(ctx, "nope", noEdit), failure.RecordWorld, errtext.ErrNotFound)
	})
}

func testCreateWorldAtomicAndConcurrent(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, _ storetest.Backend) {
		storetest.WantErr(t, "CreateWorld empty key", env.Store.CreateWorld(ctx, world.WorldMeta{}), errtext.ErrInvalidInput)

		storetest.WantErr(t, "CreateWorld shipped key", env.Store.CreateWorld(ctx, world.WorldMeta{Key: "alpha", Name: "Overwrite"}), errtext.ErrDuplicateName)
		alpha, err := env.Store.World(ctx, "alpha")
		storetest.WantOK(t, "World alpha intact", err)
		if alpha.Name != "Alpha Keep" {
			t.Fatalf("CreateWorld overwrote shipped world: %+v", alpha)
		}

		storetest.WantOK(t, "DeleteWorld alpha", env.Store.DeleteWorld(ctx, "alpha"))
		storetest.WantErr(t, "CreateWorld reserved", env.Store.CreateWorld(ctx, world.WorldMeta{Key: "alpha", Name: "Revived"}), errtext.ErrKeyReserved)

		storetest.WantOK(t, "CreateWorld user", env.Store.CreateWorld(ctx, world.WorldMeta{Key: "tmp-create", Name: "First"}))
		storetest.WantOK(t, "DeleteWorld user", env.Store.DeleteWorld(ctx, "tmp-create"))
		storetest.WantOK(t, "CreateWorld user reused", env.Store.CreateWorld(ctx, world.WorldMeta{Key: "tmp-create", Name: "Second"}))

		const workers = 16
		for round := range 10 {
			key := ident.WorldKey(fmt.Sprintf("race-world-%d", round))
			env.Commits.Reset()
			errs := make([]error, workers)
			start := make(chan struct{})
			var wg sync.WaitGroup
			wg.Add(workers)
			for i := range workers {
				go func(i int) {
					defer wg.Done()
					<-start
					errs[i] = env.Store.CreateWorld(ctx, world.WorldMeta{
						Key:          key,
						Name:         fmt.Sprintf("Winner-%d", i),
						Description:  fmt.Sprintf("Desc-%d", i),
						StoryFrame:   fmt.Sprintf("Frame-%d", i),
						WritingStyle: fmt.Sprintf("Style-%d", i),
					})
				}(i)
			}
			close(start)
			wg.Wait()

			winner := -1
			dups := 0
			for i, e := range errs {
				switch {
				case e == nil:
					if winner != -1 {
						t.Fatalf("round %d: multiple winners %d and %d", round, winner, i)
					}
					winner = i
				case errors.Is(e, errtext.ErrDuplicateName):
					dups++
				default:
					t.Fatalf("round %d worker %d unexpected error: %v", round, i, e)
				}
			}
			if winner < 0 || dups != workers-1 {
				t.Fatalf("round %d: winner=%d dups=%d, want 1 winner and %d duplicates", round, winner, dups, workers-1)
			}
			storetest.AssertCommits(t, fmt.Sprintf("round %d CreateWorld", round), env.Commits, 1)
			got, err := env.Store.World(ctx, key)
			storetest.WantOK(t, "World winner", err)
			wantName := fmt.Sprintf("Winner-%d", winner)
			wantDesc := fmt.Sprintf("Desc-%d", winner)
			wantFrame := fmt.Sprintf("Frame-%d", winner)
			wantStyle := fmt.Sprintf("Style-%d", winner)
			if got.Name != wantName || got.Description != wantDesc || got.StoryFrame != wantFrame || got.WritingStyle != wantStyle {
				t.Fatalf("round %d: stored world = %+v, want Name=%q Description=%q StoryFrame=%q WritingStyle=%q",
					round, got, wantName, wantDesc, wantFrame, wantStyle)
			}
		}
	})
}

func testDeleteWorldAndTombstones(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, b storetest.Backend) {
		gid, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-alpha", DisplayName: "Alpha Run", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame", err)
		storetest.WantErr(t, "DeleteWorld in use", env.Store.DeleteWorld(ctx, "alpha"), errtext.ErrInUse)

		_, err = env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "beta", PersonaKey: "traveler-free", Name: "g-beta", DisplayName: "Beta Run", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame beta", err)
		storetest.WantOK(t, "DeleteGame g-alpha", env.Store.DeleteGame(ctx, gid))

		storetest.WantOK(t, "SaveCharacter aria", storetest.SaveCharacter(ctx, env.Store, world.Character{WorldKey: "alpha", ID: "aria", CardSheet: world.CardSheet{Name: "Aria v2"}}))
		storetest.WantOK(t, "SaveCharacter userc", storetest.SaveCharacter(ctx, env.Store, world.Character{WorldKey: "alpha", ID: "userc", CardSheet: world.CardSheet{Name: "User Char"}}))

		storetest.WantOK(t, "DeleteWorld alpha", env.Store.DeleteWorld(ctx, "alpha"))
		storetest.WantErr(t, "DeleteWorld alpha again", env.Store.DeleteWorld(ctx, "alpha"), errtext.ErrNotFound)

		if b.SQLite {
			env.Reopen(ctx, t)
		}

		storetest.WantReadErr(t, "World alpha", func() error { _, e := env.Store.World(ctx, "alpha"); return e }(), failure.RecordWorld, errtext.ErrNotFound)
		storetest.WantReadErr(t, "Characters alpha", func() error { _, e := env.Store.Characters(ctx, "alpha"); return e }(), failure.RecordWorld, errtext.ErrNotFound)
		storetest.WantReadErr(t, "Persona hero-alpha", func() error { _, e := env.Store.Persona(ctx, "hero-alpha"); return e }(), failure.RecordPersona, errtext.ErrNotFound)
		free, err := env.Store.Persona(ctx, "traveler-free")
		storetest.WantOK(t, "Free persona survives", err)
		if free.Key != "traveler-free" {
			t.Fatalf("free persona = %+v", free)
		}
		storetest.WantErr(t, "UpdateWorld reserved", env.Store.UpdateWorld(ctx, "alpha", noEdit), errtext.ErrKeyReserved)
		storetest.WantErr(t, "SavePersona hero-alpha reserved", storetest.SavePersona(ctx, env.Store, world.Persona{Key: "hero-alpha", WorldKey: "beta"}), errtext.ErrKeyReserved)
		storetest.WantErr(t, "SaveCharacter alpha/bram reserved", storetest.SaveCharacter(ctx, env.Store, world.Character{WorldKey: "alpha", ID: "bram"}), errtext.ErrKeyReserved)
		storetest.WantErr(t, "SaveCharacter new in tombstoned world", storetest.SaveCharacter(ctx, env.Store, world.Character{WorldKey: "alpha", ID: "new-char"}), errtext.ErrKeyReserved)
		storetest.WantErr(t, "SavePersona new in tombstoned world", storetest.SavePersona(ctx, env.Store, world.Persona{Key: "new-p", WorldKey: "alpha"}), errtext.ErrKeyReserved)
		betaAria, err := env.Store.Character(ctx, "beta", "aria")
		storetest.WantOK(t, "beta/aria unaffected", err)
		if betaAria.Name != "Aria of Beta" {
			t.Fatalf("beta/aria = %+v", betaAria)
		}

		storetest.WantOK(t, "CreateWorld tmp", env.Store.CreateWorld(ctx, world.WorldMeta{Key: "tmp-world", Name: "Tmp"}))
		storetest.WantOK(t, "DeleteWorld tmp", env.Store.DeleteWorld(ctx, "tmp-world"))
		storetest.WantOK(t, "CreateWorld tmp reused", env.Store.CreateWorld(ctx, world.WorldMeta{Key: "tmp-world", Name: "Tmp 2"}))
	})
}

func testCardTombstones(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, b storetest.Backend) {
		storetest.WantErr(t, "SaveCharacter empty", storetest.SaveCharacter(ctx, env.Store, world.Character{WorldKey: "alpha"}), errtext.ErrInvalidInput)
		storetest.WantErr(t, "SaveCharacter missing world", storetest.SaveCharacter(ctx, env.Store, world.Character{WorldKey: "missing", ID: "x"}), errtext.ErrNotFound)
		storetest.WantOK(t, "DeleteCharacter alpha/aria", storetest.DeleteCharacter(ctx, env.Store, "alpha", "aria"))
		storetest.WantErr(t, "DeleteCharacter again", storetest.DeleteCharacter(ctx, env.Store, "alpha", "aria"), errtext.ErrNotFound)
		if b.SQLite {
			env.Reopen(ctx, t)
		}
		storetest.WantErr(t, "SaveCharacter alpha/aria reserved", storetest.SaveCharacter(ctx, env.Store, world.Character{WorldKey: "alpha", ID: "aria"}), errtext.ErrKeyReserved)
		storetest.WantOK(t, "SaveCharacter beta/aria", storetest.SaveCharacter(ctx, env.Store, world.Character{WorldKey: "beta", ID: "aria", CardSheet: world.CardSheet{Name: "Updated"}}))

		storetest.WantOK(t, "SaveCharacter user", storetest.SaveCharacter(ctx, env.Store, world.Character{WorldKey: "alpha", ID: "u1", CardSheet: world.CardSheet{Name: "U1"}}))
		storetest.WantOK(t, "DeleteCharacter user", storetest.DeleteCharacter(ctx, env.Store, "alpha", "u1"))
		storetest.WantOK(t, "SaveCharacter user reused", storetest.SaveCharacter(ctx, env.Store, world.Character{WorldKey: "alpha", ID: "u1", CardSheet: world.CardSheet{Name: "U2"}}))

		storetest.WantErr(t, "SavePersona empty", storetest.SavePersona(ctx, env.Store, world.Persona{}), errtext.ErrInvalidInput)
		storetest.WantErr(t, "SavePersona missing world", storetest.SavePersona(ctx, env.Store, world.Persona{Key: "p1", WorldKey: "nope"}), errtext.ErrNotFound)
		_, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "beta", PersonaKey: "traveler-free", Name: "g-p", DisplayName: "P", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame", err)
		storetest.WantErr(t, "DeletePersona in use", storetest.DeletePersona(ctx, env.Store, "traveler-free"), errtext.ErrInUse)

		storetest.WantOK(t, "DeletePersona hero-alpha", storetest.DeletePersona(ctx, env.Store, "hero-alpha"))
		storetest.WantErr(t, "SavePersona hero-alpha reserved", storetest.SavePersona(ctx, env.Store, world.Persona{Key: "hero-alpha"}), errtext.ErrKeyReserved)
		storetest.WantErr(t, "DeletePersona missing", storetest.DeletePersona(ctx, env.Store, "no-such"), errtext.ErrNotFound)

		storetest.WantOK(t, "SavePersona u-p", storetest.SavePersona(ctx, env.Store, world.Persona{Key: "u-p", CardSheet: world.CardSheet{Name: "UP"}}))
		storetest.WantOK(t, "DeletePersona u-p", storetest.DeletePersona(ctx, env.Store, "u-p"))
		storetest.WantOK(t, "SavePersona u-p reused", storetest.SavePersona(ctx, env.Store, world.Persona{Key: "u-p", CardSheet: world.CardSheet{Name: "UP2"}}))
	})
}

func testPresets(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, _ storetest.Backend) {
		storetest.WantErr(t, "SavePreset IsDefault with invalid fields", env.Store.SavePreset(ctx, preset.Preset{IsDefault: true}), errtext.ErrReadOnly)
		storetest.WantErr(t, "SavePreset shipped ID with IsDefault false", env.Store.SavePreset(ctx, preset.Preset{ID: "sys-default", IsDefault: false}), errtext.ErrReadOnly)
		storetest.WantErr(t, "DeletePreset shipped", env.Store.DeletePreset(ctx, "sys-default"), errtext.ErrReadOnly)

		storetest.WantErr(t, "empty ID", env.Store.SavePreset(ctx, preset.Preset{Type: preset.System, AllowedModes: []world.NarratorMode{world.ModeNovel}}), errtext.ErrInvalidInput)
		storetest.WantErr(t, "bad Kind", env.Store.SavePreset(ctx, preset.Preset{ID: "c1", Type: "bad", AllowedModes: []world.NarratorMode{world.ModeNovel}}), errtext.ErrInvalidInput)
		storetest.WantErr(t, "empty AllowedModes", env.Store.SavePreset(ctx, preset.Preset{ID: "c1", Type: preset.System}), errtext.ErrInvalidInput)
		storetest.WantErr(t, "bad AllowedModes elem", env.Store.SavePreset(ctx, preset.Preset{ID: "c1", Type: preset.System, AllowedModes: []world.NarratorMode{"bad"}}), errtext.ErrInvalidInput)
		storetest.WantErr(t, "bad ResponseLength", env.Store.SavePreset(ctx, preset.Preset{ID: "c1", Type: preset.System, AllowedModes: []world.NarratorMode{world.ModeNovel}, ResponseLength: "huge"}), errtext.ErrInvalidInput)
		storetest.WantErr(t, "DeletePreset missing", env.Store.DeletePreset(ctx, "missing"), errtext.ErrNotFound)

		temp := 0.35
		topP := 0.9
		custom := preset.Preset{
			ID: "custom-sys", Name: "Custom", Type: preset.System,
			AllowedModes: []world.NarratorMode{world.ModeNovel}, ResponseLength: preset.LengthShort, SpeakerMarkup: true,
			Parameters: preset.GenerationParameters{
				Temperature: &temp,
				TopP:        &topP,
				Custom:      map[string]any{"top_k": float64(40)},
			},
		}
		storetest.WantOK(t, "SavePreset custom", env.Store.SavePreset(ctx, custom))
		gotCustom, err := env.Store.Preset(ctx, "custom-sys")
		storetest.WantOK(t, "Preset custom-sys", err)
		if !reflect.DeepEqual(gotCustom.Parameters, custom.Parameters) || !gotCustom.SpeakerMarkup {
			t.Fatalf("Preset round-trip = %+v, want %+v", gotCustom, custom)
		}
		storetest.WantErr(t, "custom params engine key", env.Store.SavePreset(ctx, preset.Preset{
			ID: "bad-param", Name: "BadParam", Type: preset.System,
			AllowedModes: []world.NarratorMode{world.ModeNovel},
			Parameters:   preset.GenerationParameters{Custom: map[string]any{"max_tokens": float64(100)}},
		}), errtext.ErrInvalidInput)

		narrowed := custom
		narrowed.AllowedModes = []world.NarratorMode{world.ModeInteractiveFiction}
		storetest.WantOK(t, "CreateWorld custom system preset", env.Store.CreateWorld(ctx, world.WorldMeta{
			Key: "custom_preset_world", Name: "Custom Preset World", NarratorMode: world.ModeNovel, SystemPreset: "custom-sys",
		}))
		storetest.WantErr(t, "SavePreset drop World mode", env.Store.SavePreset(ctx, narrowed), errtext.ErrInUse)
		wrongMode := preset.Preset{
			ID: "custom-wrong-mode", Name: "Custom Wrong Mode", Type: preset.System,
			AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction}, Instructions: "Old text.",
		}
		storetest.WantOK(t, "SavePreset wrong mode preset", env.Store.SavePreset(ctx, wrongMode))
		storetest.WantOK(t, "CreateWorld with wrong mode preset", env.Store.CreateWorld(ctx, world.WorldMeta{
			Key: "wrong_mode_world", Name: "Wrong Mode World", NarratorMode: world.ModeNovel, SystemPreset: "custom-wrong-mode",
		}))
		wrongModeText := wrongMode
		wrongModeText.Instructions = "Changed text."
		storetest.WantOK(t, "SavePreset text of wrong mode World preset", env.Store.SavePreset(ctx, wrongModeText))
		storetest.WantOK(t, "DeletePreset wrong mode World", env.Store.DeleteWorld(ctx, "wrong_mode_world"))
		storetest.WantOK(t, "DeletePreset wrong mode preset", env.Store.DeletePreset(ctx, "custom-wrong-mode"))
		var inUse *ports.PresetInUseError
		if err := env.Store.DeletePreset(ctx, "custom-sys"); !errors.Is(err, errtext.ErrInUse) || !errors.As(err, &inUse) || inUse.ModeDefault || inUse.GameCount != 0 || inUse.WorldCount != 1 {
			t.Fatalf("DeletePreset in 1 World = %v, want WorldCount=1 PresetInUseError", err)
		}
		storetest.WantOK(t, "CreateWorld second custom system preset", env.Store.CreateWorld(ctx, world.WorldMeta{
			Key: "custom_preset_world_2", Name: "Custom Preset World 2", NarratorMode: world.ModeNovel, SystemPreset: "custom-sys",
		}))
		if err := env.Store.DeletePreset(ctx, "custom-sys"); !errors.Is(err, errtext.ErrInUse) || !errors.As(err, &inUse) || inUse.WorldCount != 2 {
			t.Fatalf("DeletePreset in 2 Worlds = %v, want WorldCount=2 PresetInUseError", err)
		}
		storetest.WantOK(t, "DeletePreset World user", env.Store.DeleteWorld(ctx, "custom_preset_world"))
		storetest.WantOK(t, "DeletePreset World user 2", env.Store.DeleteWorld(ctx, "custom_preset_world_2"))

		storetest.WantOK(t, "SetModeDefault custom", env.Store.SetModeDefault(ctx, world.ModeNovel, "custom-sys"))
		if err := env.Store.DeletePreset(ctx, "custom-sys"); !errors.Is(err, errtext.ErrInUse) || !errors.As(err, &inUse) || !inUse.ModeDefault {
			t.Fatalf("DeletePreset in ModeDefault = %v, want ModeDefault PresetInUseError", err)
		}
		storetest.WantErr(t, "SavePreset drop mode default", env.Store.SavePreset(ctx, narrowed), errtext.ErrInUse)
		storetest.WantOK(t, "restore ModeDefault", env.Store.SetModeDefault(ctx, world.ModeNovel, "sys-default"))

		gs := storetest.SampleGameSettings()
		gs.NarratorMode = world.ModeNovel
		gs.Presets.System = "custom-sys"
		gid, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-pre", DisplayName: "Pre", Settings: gs,
		})
		storetest.WantOK(t, "CreateGame", err)
		storetest.WantErr(t, "SavePreset drop game mode", env.Store.SavePreset(ctx, narrowed), errtext.ErrInUse)
		if err := env.Store.DeletePreset(ctx, "custom-sys"); !errors.Is(err, errtext.ErrInUse) || !errors.As(err, &inUse) || inUse.ModeDefault || inUse.GameCount != 1 {
			t.Fatalf("DeletePreset in 1 Game = %v, want GameCount=1 PresetInUseError", err)
		}
		gid2, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-pre-2", DisplayName: "Pre 2", Settings: gs,
		})
		storetest.WantOK(t, "CreateGame 2", err)
		if err := env.Store.DeletePreset(ctx, "custom-sys"); !errors.Is(err, errtext.ErrInUse) || !errors.As(err, &inUse) || inUse.GameCount != 2 {
			t.Fatalf("DeletePreset in 2 Games = %v, want GameCount=2 PresetInUseError", err)
		}
		storetest.WantOK(t, "SetModeDefault with games", env.Store.SetModeDefault(ctx, world.ModeNovel, "custom-sys"))
		if err := env.Store.DeletePreset(ctx, "custom-sys"); !errors.As(err, &inUse) || !inUse.ModeDefault {
			t.Fatalf("DeletePreset mode+games = %v, want ModeDefault precedence", err)
		}
		storetest.WantOK(t, "restore ModeDefault 2", env.Store.SetModeDefault(ctx, world.ModeNovel, "sys-default"))

		storetest.WantErr(t, "duplicate name same type", env.Store.SavePreset(ctx, preset.Preset{
			ID: "dup-sys", Name: "  custom  ", Type: preset.System, AllowedModes: []world.NarratorMode{world.ModeNovel},
		}), errtext.ErrDuplicateName)
		storetest.WantOK(t, "same name other type", env.Store.SavePreset(ctx, preset.Preset{
			ID: "same-name-quant", Name: "Custom", Type: preset.Quantifier, AllowedModes: []world.NarratorMode{world.ModeNovel},
		}))
		self := custom
		self.Instructions = "Updated"
		storetest.WantOK(t, "self rename kept", env.Store.SavePreset(ctx, self))
		wrongType := custom
		wrongType.Type = preset.Options
		storetest.WantErr(t, "change preset type", env.Store.SavePreset(ctx, wrongType), errtext.ErrInvalidInput)

		zero := 0
		two := 2
		storetest.WantErr(t, "non-system ResponseLength", env.Store.SavePreset(ctx, preset.Preset{
			ID: "q-len", Name: "QLen", Type: preset.Quantifier, AllowedModes: []world.NarratorMode{world.ModeNovel}, ResponseLength: preset.LengthShort,
		}), errtext.ErrInvalidInput)
		storetest.WantErr(t, "non-system SpeakerMarkup", env.Store.SavePreset(ctx, preset.Preset{
			ID: "q-sm", Name: "QSM", Type: preset.Quantifier, AllowedModes: []world.NarratorMode{world.ModeNovel}, SpeakerMarkup: true,
		}), errtext.ErrInvalidInput)
		storetest.WantErr(t, "zero OptionCount", env.Store.SavePreset(ctx, preset.Preset{
			ID: "o-zero", Name: "OZero", Type: preset.Options, AllowedModes: []world.NarratorMode{world.ModeNovel}, OptionCount: &zero,
		}), errtext.ErrInvalidInput)
		storetest.WantErr(t, "non-options OptionCount", env.Store.SavePreset(ctx, preset.Preset{
			ID: "s-opt", Name: "SOpt", Type: preset.System, AllowedModes: []world.NarratorMode{world.ModeNovel}, OptionCount: &two,
		}), errtext.ErrInvalidInput)

		badGS := storetest.SampleGameSettings()
		badGS.Presets.System = "missing-preset"
		_, err = env.Store.CreateGame(ctx, story.NewGame{WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-miss", DisplayName: "Miss", Settings: badGS})
		storetest.WantErr(t, "CreateGame missing preset", err, errtext.ErrNotFound)
		badGS = storetest.SampleGameSettings()
		badGS.Presets.System = "quant-default"
		_, err = env.Store.CreateGame(ctx, story.NewGame{WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-type", DisplayName: "Type", Settings: badGS})
		storetest.WantErr(t, "CreateGame wrong preset type", err, errtext.ErrInvalidInput)
		badGS = storetest.SampleGameSettings()
		badGS.NarratorMode = world.ModeInteractiveFiction
		badGS.Presets.System = "custom-sys"
		_, err = env.Store.CreateGame(ctx, story.NewGame{WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-mode", DisplayName: "Mode", Settings: badGS})
		storetest.WantErr(t, "CreateGame disallowed mode", err, errtext.ErrPresetModeNotAllowed)

		gs.Presets.System = "sys-default"
		storetest.WantOK(t, "UpdateGameSettings 1", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.UpdateGameSettings("Pre", gs)
		}))
		storetest.WantOK(t, "UpdateGameSettings 2", env.Store.Update(ctx, gid2, func(tx ports.GameTx) error {
			return tx.UpdateGameSettings("Pre 2", gs)
		}))
		storetest.WantOK(t, "DeletePreset custom", env.Store.DeletePreset(ctx, "custom-sys"))
		presets, err := env.Store.Presets(ctx)
		storetest.WantOK(t, "Presets", err)
		if slices.ContainsFunc(presets, func(p preset.Preset) bool { return p.ID == "custom-sys" }) {
			t.Fatalf("deleted preset still visible: %+v", presets)
		}
	})

	for _, b := range storetest.BothBackends() {
		t.Run("shipped_is_default_normalized/"+b.Name, func(t *testing.T) {
			shipped := storetest.DefaultShipped()
			shipped.Presets = append(shipped.Presets, preset.Preset{
				ID:           "shipped-false-flag",
				Name:         "Shipped False Flag",
				Type:         preset.Options,
				AllowedModes: []world.NarratorMode{world.ModeNovel},
				IsDefault:    false,
			})
			env := storetest.OpenEnv(ctx, t, design, b, shipped)
			got, err := env.Store.Preset(ctx, "shipped-false-flag")
			storetest.WantOK(t, "Preset shipped-false-flag", err)
			if !got.IsDefault {
				t.Fatalf("shipped preset IsDefault = false, want true")
			}
			storetest.WantErr(t, "SavePreset shipped-false-flag", env.Store.SavePreset(ctx, preset.Preset{
				ID: "shipped-false-flag", Type: preset.Options, AllowedModes: []world.NarratorMode{world.ModeNovel},
			}), errtext.ErrReadOnly)
			storetest.WantErr(t, "DeletePreset shipped-false-flag", env.Store.DeletePreset(ctx, "shipped-false-flag"), errtext.ErrReadOnly)
		})
	}
}

func testObjectiveCheckPreset(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, _ storetest.Backend) {
		custom := preset.Preset{
			ID: "custom-oc", Name: "Custom", Type: preset.ObjectiveCheck, Instructions: "Check.",
			AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction},
		}
		storetest.WantOK(t, "SavePreset", env.Store.SavePreset(ctx, custom))
		got, err := env.Store.Preset(ctx, "custom-oc")
		storetest.WantOK(t, "Preset", err)
		if got.Type != preset.ObjectiveCheck || got.Instructions != "Check." {
			t.Fatalf("stored preset = %+v", got)
		}

		gs := storetest.SampleGameSettings()
		gs.NarratorMode = world.ModeNovel
		gs.Presets.ObjectiveCheck = "quant-default"
		newGame := story.NewGame{WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-oc", DisplayName: "OC", Settings: gs}
		_, err = env.Store.CreateGame(ctx, newGame)
		storetest.WantErr(t, "CreateGame wrong preset type", err, errtext.ErrInvalidInput)
		newGame.Settings.Presets.ObjectiveCheck = "custom-oc"
		id, err := env.Store.CreateGame(ctx, newGame)
		storetest.WantOK(t, "CreateGame", err)
		game, err := env.Store.Game(ctx, id)
		storetest.WantOK(t, "Game", err)
		if game.Settings.Presets != newGame.Settings.Presets {
			t.Fatalf("Game presets = %+v, want %+v", game.Settings.Presets, newGame.Settings.Presets)
		}

		var inUse *ports.PresetInUseError
		if err := env.Store.DeletePreset(ctx, "custom-oc"); !errors.As(err, &inUse) || inUse.GameCount != 1 {
			t.Fatalf("DeletePreset of a Game's preset = %v, want GameCount=1", err)
		}
		narrowed := custom
		narrowed.AllowedModes = []world.NarratorMode{world.ModeInteractiveFiction}
		storetest.WantErr(t, "drop the mode of a Game", env.Store.SavePreset(ctx, narrowed), errtext.ErrInUse)

		changed := newGame.Settings
		changed.Presets.ObjectiveCheck = "quant-default"
		storetest.WantErr(t, "UpdateGameSettings wrong type", env.Store.Update(ctx, id, func(tx ports.GameTx) error {
			return tx.UpdateGameSettings("OC", changed)
		}), errtext.ErrInvalidInput)
		changed.Presets.ObjectiveCheck = "obj-default"
		storetest.WantOK(t, "UpdateGameSettings", env.Store.Update(ctx, id, func(tx ports.GameTx) error {
			return tx.UpdateGameSettings("OC", changed)
		}))
		game, err = env.Store.Game(ctx, id)
		storetest.WantOK(t, "Game after the change", err)
		if game.Settings.Presets.ObjectiveCheck != "obj-default" {
			t.Fatalf("Game presets = %+v", game.Settings.Presets)
		}

		storetest.WantOK(t, "SetModeDefault", env.Store.SetModeDefault(ctx, world.ModeNovel, "custom-oc"))
		if err := env.Store.DeletePreset(ctx, "custom-oc"); !errors.As(err, &inUse) || !inUse.ModeDefault {
			t.Fatalf("DeletePreset of a mode default = %v", err)
		}
		storetest.WantErr(t, "drop the mode of a mode default", env.Store.SavePreset(ctx, narrowed), errtext.ErrInUse)
		storetest.WantOK(t, "restore the mode default", env.Store.SetModeDefault(ctx, world.ModeNovel, "obj-default"))
		storetest.WantOK(t, "DeletePreset", env.Store.DeletePreset(ctx, "custom-oc"))
	})
}

func testPresetDeleteRace(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, _ storetest.Backend) {
		baseID, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-base", DisplayName: "Base", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame base", err)

		for i := range 30 {
			pid := ident.PresetID(fmt.Sprintf("race-sys-%d", i))
			storetest.WantOK(t, "SavePreset race", env.Store.SavePreset(ctx, preset.Preset{
				ID: pid, Name: fmt.Sprintf("Race %d", i), Type: preset.System,
				AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction},
			}))

			var wg sync.WaitGroup
			start := make(chan struct{})
			gs := storetest.SampleGameSettings()
			gs.Presets.System = pid
			var createErr, updateErr, delErr error
			wg.Add(3)
			go func() {
				defer wg.Done()
				<-start
				_, createErr = env.Store.CreateGame(ctx, story.NewGame{
					WorldKey: "alpha", PersonaKey: "hero-alpha",
					Name: fmt.Sprintf("g-race-preset-%d", i), DisplayName: "Race", Settings: gs,
				})
			}()
			go func() {
				defer wg.Done()
				<-start
				updateErr = env.Store.Update(ctx, baseID, func(tx ports.GameTx) error {
					return tx.UpdateGameSettings("Base", gs)
				})
			}()
			go func() {
				defer wg.Done()
				<-start
				delErr = env.Store.DeletePreset(ctx, pid)
			}()
			close(start)
			wg.Wait()

			switch {
			case delErr == nil:
				if createErr == nil || updateErr == nil {
					t.Fatalf("iter %d: DeletePreset succeeded alongside createErr=%v updateErr=%v", i, createErr, updateErr)
				}
				ids, err := env.Store.ListAllGameIDs(ctx)
				storetest.WantOK(t, "ListAllGameIDs", err)
				for _, gid := range ids {
					g, err := env.Store.Game(ctx, gid)
					storetest.WantOK(t, "Game", err)
					if g.Settings.Presets.System == pid {
						t.Fatalf("iter %d: dangling preset %q on game %d", i, pid, gid)
					}
				}
			case !errors.Is(delErr, errtext.ErrInUse):
				t.Fatalf("iter %d: DeletePreset unexpected error: %v", i, delErr)
			case createErr != nil && updateErr != nil:
				t.Fatalf("iter %d: DeletePreset returned ErrInUse while both CreateGame (%v) and UpdateGameSettings (%v) failed", i, createErr, updateErr)
			}
			storetest.WantOK(t, "reset base game", env.Store.Update(ctx, baseID, func(tx ports.GameTx) error {
				return tx.UpdateGameSettings("Base", storetest.SampleGameSettings())
			}))
		}
	})
}

func testMissingReadRecords(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, _ storetest.Backend) {
		var err error
		_, err = env.Store.World(ctx, "nope")
		storetest.WantReadErr(t, "World", err, failure.RecordWorld, errtext.ErrNotFound)
		_, err = env.Store.Characters(ctx, "nope")
		storetest.WantReadErr(t, "Characters", err, failure.RecordWorld, errtext.ErrNotFound)
		_, err = env.Store.Character(ctx, "alpha", "nope")
		storetest.WantReadErr(t, "Character", err, failure.RecordCharacter, errtext.ErrNotFound)
		_, err = env.Store.Persona(ctx, "nope")
		storetest.WantReadErr(t, "Persona", err, failure.RecordPersona, errtext.ErrNotFound)
		_, err = env.Store.Preset(ctx, "nope")
		storetest.WantReadErr(t, "Preset", err, failure.RecordPreset, errtext.ErrNotFound)
		_, err = env.Store.Game(ctx, 999)
		storetest.WantReadErr(t, "Game", err, failure.RecordGame, errtext.ErrNotFound)
		_, err = env.Store.Story(ctx, 999)
		storetest.WantReadErr(t, "Story", err, failure.RecordGame, errtext.ErrNotFound)
		_, err = env.Store.Dock(ctx, 999)
		storetest.WantReadErr(t, "Dock", err, failure.RecordGame, errtext.ErrNotFound)
		_, err = env.Store.RewriteChats(ctx, 999)
		storetest.WantReadErr(t, "RewriteChats", err, failure.RecordGame, errtext.ErrNotFound)
		_, err = env.Store.MemoryEntries(ctx, 999)
		storetest.WantReadErr(t, "MemoryEntries", err, failure.RecordGame, errtext.ErrNotFound)
		_, err = env.Store.CardChanges(ctx, 999)
		storetest.WantReadErr(t, "CardChanges", err, failure.RecordGame, errtext.ErrNotFound)
		_, err = env.Store.PlayerChanges(ctx, 999)
		storetest.WantReadErr(t, "PlayerChanges", err, failure.RecordGame, errtext.ErrNotFound)
		_, err = env.Store.GameRecords(ctx, 999)
		storetest.WantReadErr(t, "GameRecords", err, failure.RecordGame, errtext.ErrNotFound)
	})
}

func testImportWorldAtomic(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, _ storetest.Backend) {
		img := storetest.MakeImage(world.ImagePNG, []byte("\x89PNG\r\n\x1a\nimport-test"))
		afterVal := 2
		everyVal := 3
		w := world.World{
			WorldMeta: world.WorldMeta{
				Key:              "imported",
				Name:             "Imported World",
				Description:      "Imported desc",
				StoryFrame:       "Frame",
				WritingStyle:     "Style",
				SystemPreset:     "sys-default",
				DefaultRoomImage: world.UploadedImagePrefix + img.Hash,
				NarratorMode:     world.ModeInteractiveFiction,
				Perspective:      world.PerspectiveSecond,
				Tense:            world.TensePresent,
				OptionsAlwaysOn:  true,
				Map: world.Map{
					ID:   "overworld",
					Name: "Overworld",
					Regions: []world.Region{{
						ID:               "r1",
						Name:             "R1",
						Hidden:           true,
						TravelRoom:       "start",
						TravelDirections: map[ident.RegionID]string{"r2": "east"},
						Rooms: []world.Room{{
							ID:                    "start",
							Name:                  "Start",
							Description:           "Room desc",
							Exits:                 map[string]ident.RoomID{"north": "hall"},
							NavigationDescription: "Go north",
							Items:                 []string{"key"},
							ImagePath:             world.UploadedImagePrefix + img.Hash,
							RegionID:              "r1",
							Hidden:                true,
						}},
					}},
				},
				Scenarios: []world.Scenario{{
					ID:             "s1",
					Name:           "S1",
					Description:    "SD",
					StartingRoomID: "start",
					Text:           "Open.",
					StartPremise:   "Premise.",
					Characters:     []ident.CharacterID{"c1"},
					FiredTriggers:  []ident.TriggerKey{"t1"},
					Objectives:     []ident.ObjectiveKey{"o1"},
				}},
				DefaultScenarioID: "s1",
			},
			Triggers: []world.Trigger{
				{
					Key:         "t1",
					CharacterID: "c1",
					Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 1},
					Narration:   &world.TriggerNarration{Name: "N", Direction: "D"},
					Repeat:      true,
					RoomID:      "start",
					Loads:       world.TriggerLoads{Characters: []ident.CharacterID{"c1"}, Lore: []ident.LoreKey{"l1"}},
					Objective:   "o1",
					After:       &afterVal,
				},
				{
					Key:      "t2",
					Name:     "Hurry",
					RegionID: "r1",
					Loads:    world.TriggerLoads{Characters: []ident.CharacterID{}, Lore: []ident.LoreKey{}},
					Nudge:    "Keep moving.",
					Every:    &everyVal,
				},
			},
			Lorebook: world.Lorebook{
				CharacterModes: []world.CharacterLoadRule{{CharacterID: "c1", Mode: world.LoadKeyed, Keys: []string{"k"}}},
				Entries:        []world.LoreEntry{{Key: "l1", Name: "L1", Text: "Text", Mode: world.LoadAlwaysOn, Keys: []string{"lore"}}},
			},
			Objectives: []world.Objective{
				{
					Key: "o1", Name: "A name",
					Direction: "Do",
					DoneWhen:  "Done",
					Place:     "r1",
					Shows:     []ident.RoomID{"start"},
					Needs:     []ident.ObjectiveKey{"o0"},
					Material:  []ident.LoreKey{"l1"},
				},
				{
					Key:       "o2",
					Direction: "Then",
					DoneBy:    "t1",
					Shows:     []ident.RoomID{},
					Needs:     []ident.ObjectiveKey{"o1"},
					Material:  []ident.LoreKey{"l1"},
				},
			},
		}
		ch := world.Character{
			WorldKey: "imported",
			ID:       "c1",
			CardSheet: world.CardSheet{
				Name:            "Char 1",
				Description:     "Desc",
				Personality:     "Sharp",
				Scenario:        "At the gate",
				Secrets:         "Keeps the spare key",
				ExampleDialogue: `"Who goes there?"`,
				Inventory:       []string{"lantern"},
				Relationships:   []world.Relationship{{With: "c2", Static: "Partner"}, {WithPersona: true, Static: "Trusts traveler"}},
				ProfileImage:    world.UploadedImagePrefix + img.Hash,
				HeadshotImage:   world.UploadedImagePrefix + img.Hash,
				Colour:          "#ff9ecb",
			},
		}
		per := world.Persona{
			Key:      "p1",
			WorldKey: "imported",
			CardSheet: world.CardSheet{
				Name:            "Persona 1",
				Description:     "Traveler",
				Personality:     "Curious",
				Scenario:        "Just arrived",
				Secrets:         "Carries a sealed letter",
				ExampleDialogue: `"Good evening."`,
				Inventory:       []string{"compass"},
				Relationships:   []world.Relationship{{With: "c1", Static: "Acquaintance"}},
				ProfileImage:    world.UploadedImagePrefix + img.Hash,
				HeadshotImage:   world.UploadedImagePrefix + img.Hash,
				Colour:          "#7fd9ff",
			},
		}

		assertFieldUnionPopulated(t, w, ch, per)

		badChar := ch
		badChar.HeadshotImage = world.UploadedImagePrefix + strings.Repeat("0", 64)
		err := env.Store.ImportWorld(ctx, ports.WorldImport{
			World:      w,
			Characters: []world.Character{badChar},
			Personas:   []world.Persona{per},
			Images:     []world.Image{img},
		})
		storetest.WantErr(t, "ImportWorld missing image", err, ports.ErrUnknownImage)
		if _, gerr := env.Store.World(ctx, "imported"); !errors.Is(gerr, errtext.ErrNotFound) {
			t.Fatalf("failed ImportWorld left World behind: %v", gerr)
		}
		if _, gerr := env.Store.Persona(ctx, "p1"); !errors.Is(gerr, errtext.ErrNotFound) {
			t.Fatalf("failed ImportWorld left Persona behind: %v", gerr)
		}
		if _, gerr := env.Store.Image(ctx, img.Hash); !errors.Is(gerr, errtext.ErrNotFound) {
			t.Fatalf("failed ImportWorld left Image behind: %v", gerr)
		}

		badWorld := w.Clone()
		badWorld.DefaultRoomImage = world.UploadedImagePrefix + strings.Repeat("f", 64)
		err = env.Store.ImportWorld(ctx, ports.WorldImport{
			World:      badWorld,
			Characters: []world.Character{ch},
			Personas:   []world.Persona{per},
			Images:     []world.Image{img},
		})
		storetest.WantErr(t, "ImportWorld missing world image", err, ports.ErrUnknownImage)
		if _, gerr := env.Store.World(ctx, "imported"); !errors.Is(gerr, errtext.ErrNotFound) {
			t.Fatalf("failed world-image ImportWorld left World behind: %v", gerr)
		}

		badPer := per
		badPer.Key = "hero-alpha"
		err = env.Store.ImportWorld(ctx, ports.WorldImport{
			World:      w,
			Characters: []world.Character{ch},
			Personas:   []world.Persona{badPer},
			Images:     []world.Image{img},
		})
		storetest.WantErr(t, "ImportWorld colliding persona", err, errtext.ErrDuplicateName)
		if _, gerr := env.Store.World(ctx, "imported"); !errors.Is(gerr, errtext.ErrNotFound) {
			t.Fatalf("persona-collision ImportWorld left World behind: %v", gerr)
		}

		storetest.WantOK(t, "ImportWorld valid", env.Store.ImportWorld(ctx, ports.WorldImport{
			World:      w,
			Characters: []world.Character{ch},
			Personas:   []world.Persona{per},
			Images:     []world.Image{img},
		}))
		gotW, err := env.Store.World(ctx, "imported")
		storetest.WantOK(t, "World imported", err)
		if !reflect.DeepEqual(gotW, w) {
			t.Fatalf("imported World mismatch:\n got: %+v\nwant: %+v", gotW, w)
		}
		gotChars, err := env.Store.Characters(ctx, "imported")
		storetest.WantOK(t, "Characters imported", err)
		if len(gotChars) != 1 || !reflect.DeepEqual(gotChars[0], ch) {
			t.Fatalf("imported Characters mismatch:\n got: %+v\nwant: %+v", gotChars, ch)
		}
		gotPer, err := env.Store.Persona(ctx, "p1")
		storetest.WantOK(t, "Persona p1", err)
		if !reflect.DeepEqual(gotPer, per) {
			t.Fatalf("imported Persona mismatch:\n got: %+v\nwant: %+v", gotPer, per)
		}
		gotImg, err := env.Store.Image(ctx, img.Hash)
		storetest.WantOK(t, "Image imported", err)
		if !reflect.DeepEqual(gotImg, img) {
			t.Fatalf("imported Image mismatch")
		}

		err = env.Store.ImportWorld(ctx, ports.WorldImport{World: w})
		storetest.WantErr(t, "ImportWorld duplicate world", err, errtext.ErrDuplicateName)
	})
}

func assertFieldUnionPopulated(t *testing.T, w world.World, ch world.Character, per world.Persona) {
	t.Helper()
	nonZero := map[string]bool{}
	var walk func(prefix string, v reflect.Value)
	walk = func(prefix string, v reflect.Value) {
		for v.Kind() == reflect.Pointer {
			if v.IsNil() {
				return
			}
			v = v.Elem()
		}
		if v.Kind() == reflect.Struct {
			if prefix != "" {
				nonZero[prefix] = true
			}
			typ := v.Type()
			for i := 0; i < v.NumField(); i++ {
				sf := typ.Field(i)
				if !sf.IsExported() {
					continue
				}
				if sf.Anonymous {
					walk(prefix, v.Field(i))
					continue
				}
				walk(prefix+"."+sf.Name, v.Field(i))
			}
			return
		}
		if v.Kind() == reflect.Slice {
			if v.Len() > 0 {
				nonZero[prefix] = true
			}
			for i := 0; i < v.Len(); i++ {
				walk(prefix+"[]", v.Index(i))
			}
			return
		}
		if v.Kind() == reflect.Map {
			if v.Len() > 0 {
				nonZero[prefix] = true
			}
			for _, k := range v.MapKeys() {
				walk(prefix+"[key]", k)
				walk(prefix+"[val]", v.MapIndex(k))
			}
			return
		}
		if !v.IsZero() {
			nonZero[prefix] = true
		}
	}
	walk("World", reflect.ValueOf(w))
	walk("Character", reflect.ValueOf(ch))
	walk("Persona", reflect.ValueOf(per))

	var checkType func(prefix string, typ reflect.Type)
	checkType = func(prefix string, typ reflect.Type) {
		for typ.Kind() == reflect.Pointer {
			typ = typ.Elem()
		}
		if typ.Kind() == reflect.Struct {
			for i := 0; i < typ.NumField(); i++ {
				sf := typ.Field(i)
				if !sf.IsExported() {
					continue
				}
				if sf.Anonymous {
					checkType(prefix, sf.Type)
					continue
				}
				fieldPath := prefix + "." + sf.Name
				if fieldPath == "World.Characters" || fieldPath == "Persona.Relationships[].WithPersona" {
					continue
				}
				if !nonZero[fieldPath] {
					t.Errorf("%s is zero across the storesuite ImportWorld fixture", fieldPath)
				}
				checkType(fieldPath, sf.Type)
			}
			return
		}
		if typ.Kind() == reflect.Slice {
			checkType(prefix+"[]", typ.Elem())
			return
		}
		if typ.Kind() == reflect.Map {
			checkType(prefix+"[key]", typ.Key())
			checkType(prefix+"[val]", typ.Elem())
		}
	}
	checkType("World", reflect.TypeOf(w))
	checkType("Character", reflect.TypeOf(ch))
	checkType("Persona", reflect.TypeOf(per))
}

func testWorldImageGCAndProtection(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, _ storetest.Backend) {
		imgDef := storetest.MakeImage(world.ImagePNG, []byte("\x89PNG\r\n\x1a\ndefault-room"))
		imgRoom := storetest.MakeImage(world.ImagePNG, []byte("\x89PNG\r\n\x1a\nroom-only"))
		imgDesc := storetest.MakeImage(world.ImagePNG, []byte("\x89PNG\r\n\x1a\ndesc-md"))
		imgScen := storetest.MakeImage(world.ImagePNG, []byte("\x89PNG\r\n\x1a\nscen-md"))
		imgShared := storetest.MakeImage(world.ImagePNG, []byte("\x89PNG\r\n\x1a\nshared-room-char"))

		w := world.World{
			WorldMeta: world.WorldMeta{
				Key:              "img_world",
				Name:             "Image World",
				Description:      "See ![D](" + world.UploadedImagePrefix + imgDesc.Hash + ")",
				DefaultRoomImage: world.UploadedImagePrefix + imgDef.Hash,
				NarratorMode:     world.ModeNovel,
				Perspective:      world.PerspectiveThird,
				Tense:            world.TensePast,
				Map: world.Map{
					ID:   "ow",
					Name: "OW",
					Regions: []world.Region{{
						ID: "r1", Name: "R1",
						Rooms: []world.Room{
							{ID: "rm1", Name: "RM1", ImagePath: world.UploadedImagePrefix + imgRoom.Hash},
							{ID: "rm2", Name: "RM2", ImagePath: world.UploadedImagePrefix + imgShared.Hash},
						},
					}},
				},
				Scenarios: []world.Scenario{{
					ID:             "s1",
					Name:           "S1",
					StartingRoomID: "rm1",
					Text:           "Start ![S](" + world.UploadedImagePrefix + imgScen.Hash + ")",
					Characters:     []ident.CharacterID{"c1"},
				}},
			},
		}
		ch := world.Character{
			WorldKey: "img_world",
			ID:       "c1",
			CardSheet: world.CardSheet{
				Name:          "Char",
				ProfileImage:  world.UploadedImagePrefix + imgShared.Hash,
				Inventory:     []string{},
				Relationships: []world.Relationship{},
			},
		}
		storetest.WantOK(t, "ImportWorld", env.Store.ImportWorld(ctx, ports.WorldImport{
			World:      w,
			Characters: []world.Character{ch},
			Images:     []world.Image{imgDef, imgRoom, imgDesc, imgScen, imgShared},
		}))

		for _, img := range []world.Image{imgDef, imgRoom, imgDesc, imgScen, imgShared} {
			if _, err := env.Store.Image(ctx, img.Hash); err != nil {
				t.Fatalf("World-referenced image %s is missing: %v", img.Hash, err)
			}
		}

		storetest.WantOK(t, "DeleteCharacter", storetest.DeleteCharacter(ctx, env.Store, "img_world", "c1"))
		if _, err := env.Store.Image(ctx, imgShared.Hash); err != nil {
			t.Fatalf("DeleteCharacter deleted image still referenced by World room: %v", err)
		}

		storetest.WantOK(t, "UpdateWorld drops imgDef", env.Store.UpdateWorld(ctx, "img_world", storetest.OnWorld(func(w *world.World) error {
			w.DefaultRoomImage = ""
			return nil
		})))
		if _, err := env.Store.Image(ctx, imgDef.Hash); err != nil {
			t.Fatalf("UpdateWorld dropped a DefaultRoomImage that the history names: %v", err)
		}
		if _, err := env.Store.Image(ctx, imgRoom.Hash); err != nil {
			t.Fatalf("UpdateWorld dropped still-referenced room image: %v", err)
		}

		storetest.WantOK(t, "DeleteWorld", env.Store.DeleteWorld(ctx, "img_world"))
		for _, img := range []world.Image{imgDef, imgRoom, imgDesc, imgScen, imgShared} {
			if _, err := env.Store.Image(ctx, img.Hash); !errors.Is(err, errtext.ErrNotFound) {
				t.Fatalf("DeleteWorld left World image %s behind: %v", img.Hash, err)
			}
		}
	})
}

func testUpdateWorldActiveRoomGuard(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, _ storetest.Backend) {
		gs := storetest.SampleGameSettings()
		g1, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-yard", DisplayName: "Courtyard Run", Settings: gs,
		})
		storetest.WantOK(t, "CreateGame", err)

		alphaBefore, err := env.Store.World(ctx, "alpha")
		storetest.WantOK(t, "World alpha", err)

		env.Commits.Reset()
		err = env.Store.UpdateWorld(ctx, "alpha", storetest.OnWorld(func(w *world.World) error {
			w.Map.Regions[0].Rooms = []world.Room{{ID: "hall", Name: "Entry Hall"}}
			return nil
		}))
		storetest.WantErr(t, "remove yard with game in yard", err, errtext.ErrInUse)
		if !strings.Contains(err.Error(), "Courtyard") || !strings.Contains(err.Error(), "yard") || !strings.Contains(err.Error(), "Courtyard Run") {
			t.Fatalf("error %q should name removed Room and Game", err)
		}
		storetest.AssertCommits(t, "refused UpdateWorld", env.Commits, 0)
		alphaAfter, err := env.Store.World(ctx, "alpha")
		storetest.WantOK(t, "World alpha after refusal", err)
		if !reflect.DeepEqual(alphaAfter, alphaBefore) {
			t.Fatalf("World changed after refused UpdateWorld")
		}

		storetest.WantOK(t, "add message with inactive yard swipe and active hall swipe", env.Store.Update(ctx, g1, func(tx ports.GameTx) error {
			ids, e := tx.SaveText(story.NewMessage{
				Kind:  story.MessageNarration,
				Swipe: story.NewSwipe{Text: "Still in courtyard.", State: story.SwipeState{CurrentRoomID: "yard"}},
			})
			if e != nil {
				return e
			}
			_, e = tx.AddSwipe(ids[0], story.NewSwipe{
				Text:  "Entered the hall.",
				State: story.SwipeState{CurrentRoomID: "hall"},
			})
			return e
		}))
		storetest.WantOK(t, "remove yard while only inactive swipe references yard", env.Store.UpdateWorld(ctx, "alpha", storetest.OnWorld(func(w *world.World) error {
			w.Map.Regions[0].Rooms = []world.Room{{ID: "hall", Name: "Entry Hall"}}
			return nil
		})))

		storetest.WantOK(t, "move game to added room", env.Store.Update(ctx, g1, func(tx ports.GameTx) error {
			_, e := tx.SaveText(story.NewMessage{
				Kind: story.MessageNarration,
				Swipe: story.NewSwipe{
					Text: "Stepped into the alley.",
					State: story.SwipeState{
						CurrentRoomID: "added_alley",
						AddedRooms: map[ident.RoomID]story.AddedRoom{
							"added_alley": {ID: "added_alley", Name: "Back Alley"},
						},
					},
				},
			})
			return e
		}))
		storetest.WantOK(t, "remove hall with game in added room", env.Store.UpdateWorld(ctx, "alpha", storetest.OnWorld(func(w *world.World) error {
			w.Map.Regions[0].Rooms = []world.Room{{ID: "garden", Name: "Garden"}}
			return nil
		})))

		storetest.WantOK(t, "move game into garden", env.Store.Update(ctx, g1, func(tx ports.GameTx) error {
			_, e := tx.SaveText(story.NewMessage{
				Kind:  story.MessageNarration,
				Swipe: story.NewSwipe{Text: "Into garden.", State: story.SwipeState{CurrentRoomID: "garden"}},
			})
			return e
		}))
		var wg sync.WaitGroup
		wg.Add(2)
		start := make(chan struct{})
		var updateWorldErr, moveErr error
		go func() {
			defer wg.Done()
			<-start
			updateWorldErr = env.Store.UpdateWorld(ctx, "alpha", storetest.OnWorld(func(w *world.World) error {
				w.Map.Regions[0].Rooms = []world.Room{{ID: "cellar", Name: "Cellar"}}
				return nil
			}))
		}()
		go func() {
			defer wg.Done()
			<-start
			moveErr = env.Store.Update(ctx, g1, func(tx ports.GameTx) error {
				_, e := tx.SaveText(story.NewMessage{
					Kind: story.MessageNarration,
					Swipe: story.NewSwipe{
						Text: "Back to alley.",
						State: story.SwipeState{
							CurrentRoomID: "added_alley",
							AddedRooms: map[ident.RoomID]story.AddedRoom{
								"added_alley": {ID: "added_alley", Name: "Back Alley"},
							},
						},
					},
				})
				return e
			})
		}()
		close(start)
		wg.Wait()
		storetest.WantOK(t, "concurrent move", moveErr)
		finalWorld, err := env.Store.World(ctx, "alpha")
		storetest.WantOK(t, "final World", err)
		_, gardenPresent := finalWorld.Map.Room("garden")
		switch {
		case updateWorldErr == nil:
			if gardenPresent {
				t.Fatalf("UpdateWorld succeeded but garden is still in map")
			}
		case errors.Is(updateWorldErr, errtext.ErrInUse):
			if !gardenPresent {
				t.Fatalf("UpdateWorld refused with ErrInUse but garden was removed")
			}
		default:
			t.Fatalf("unexpected UpdateWorld error: %v", updateWorldErr)
		}
	})
}
