package catalogue_test

import (
	"reflect"
	"slices"
	"sync"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/shippeddata"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

// sameAsStored names every field of tr with the value that it has.
func sameAsStored(tr world.Trigger) []world.TriggerEdit {
	name := tr.Name
	if tr.Narration != nil {
		name = tr.Narration.Name
	}
	meeting := world.MeetingCondition{Character: tr.CharacterID}
	if tr.Requirement != nil {
		meeting.Operator, meeting.Count = tr.Requirement.Operator, tr.Requirement.Threshold
	}
	after, every := 0, 0
	if tr.After != nil {
		after = *tr.After
	}
	if tr.Every != nil {
		every = *tr.Every
	}
	edits := []world.TriggerEdit{{
		Name: &name, Text: new(tr.Text()), Objective: &tr.Objective, After: &after, Place: new(tr.Place()),
		Meeting: &meeting, Repeat: &tr.Repeat, Every: &every,
	}}
	for _, lore := range tr.Loads.Lore {
		edits = append(edits, world.TriggerEdit{AddLore: lore})
	}
	for _, id := range tr.Loads.Characters {
		edits = append(edits, world.TriggerEdit{AddCharacter: id})
	}
	return edits
}

func TestEveryFieldOfEveryShippedTriggerSentBackUnchangedLeavesTheWorldAsItWas(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	store := openTestStore(t, shippeddata.LoadShipped(t, "../../../data"))
	triggers := catalogue.NewTriggers(catalogue.NewWorlds(store, storetest.NewClock(storetest.Now)))
	worlds, err := store.Worlds(ctx)
	storetest.WantOK(t, "Worlds", err)

	sent := 0
	for _, listed := range worlds {
		before, err := store.World(ctx, listed.Key)
		storetest.WantOK(t, "World", err)
		for _, tr := range before.Triggers {
			for _, edit := range sameAsStored(tr) {
				storetest.WantOK(t, string(tr.Key), triggers.Edit(ctx, listed.Key, tr.Key, edit))
				sent++
			}
			storetest.WantOK(t, string(tr.Key), triggers.Switch(ctx, listed.Key, tr.Key, tr.Kind()))
		}
		after, err := store.World(ctx, listed.Key)
		storetest.WantOK(t, "World", err)
		if !reflect.DeepEqual(after, before) {
			t.Errorf("%s changed", listed.Key)
		}
	}
	if sent == 0 {
		t.Fatal("no shipped World has a Trigger")
	}
}

func TestTwoQuickEditsOfTheListsOfATriggerAreBothKept(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	shipped := storetest.DefaultShipped()
	shipped.Worlds[0].Lorebook.Entries = []world.LoreEntry{
		{Key: "one", Name: "One", Text: "1", Mode: world.LoadKeyed, Keys: []string{"one"}},
		{Key: "two", Name: "Two", Text: "2", Mode: world.LoadKeyed, Keys: []string{"two"}},
	}
	store := openTestStore(t, shipped)
	worlds := catalogue.NewWorlds(store, storetest.NewClock(storetest.Now))
	triggers := catalogue.NewTriggers(worlds)
	worldKey := shipped.Worlds[0].Key
	key, err := triggers.Add(ctx, worldKey, world.NewTrigger{Kind: world.TriggerEvent, Name: "Bell", Text: "It rings."})
	storetest.WantOK(t, "Add", err)

	edits := []world.TriggerEdit{{AddLore: "one"}, {AddLore: "two"}}
	errs := make([]error, len(edits))
	var wg sync.WaitGroup
	for i, edit := range edits {
		wg.Go(func() { errs[i] = triggers.Edit(ctx, worldKey, key, edit) })
	}
	wg.Wait()
	for _, err := range errs {
		storetest.WantOK(t, "Edit", err)
	}

	stored, err := store.World(ctx, worldKey)
	storetest.WantOK(t, "World", err)
	i := slices.IndexFunc(stored.Triggers, func(tr world.Trigger) bool { return tr.Key == key })
	got := slices.Sorted(slices.Values(stored.Triggers[i].Loads.Lore))
	if !slices.Equal(got, []ident.LoreKey{"one", "two"}) {
		t.Fatalf("lore = %v", got)
	}
	_, _, err = worlds.Undo(ctx, worldKey)
	storetest.WantOK(t, "Undo takes back the last edit", err)
}
