package catalogue_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func TestEditsOfOneWorldAtTheSameTimeAreAllStored(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	store := openTestStore(t, storetest.DefaultShipped())
	worlds := catalogue.NewWorlds(store, storetest.NewClock(storetest.Now))
	triggers := catalogue.NewTriggers(worlds)

	const editors = 8
	for i := range editors {
		tr := world.Trigger{
			Key: ident.TriggerKey(fmt.Sprintf("bell_%d", i)), CharacterID: "aria",
			Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 1},
			Narration:   &world.TriggerNarration{Name: "Bell", Direction: "The bell rings."},
		}
		storetest.WantOK(t, "Create", triggers.Create(ctx, "alpha", tr))
	}

	for round := range 50 {
		name := fmt.Sprintf("Round %d", round)
		start := make(chan struct{})
		errs := make([]error, editors+1)
		var wg sync.WaitGroup
		for i := range editors {
			wg.Go(func() {
				<-start
				errs[i] = triggers.Update(ctx, "alpha", ident.TriggerKey(fmt.Sprintf("bell_%d", i)), catalogue.TriggerEdit{
					CharacterID: "aria", Operator: world.OperatorGte, Threshold: 1, Name: name, Direction: "The bell rings.",
				})
			})
		}
		wg.Go(func() {
			<-start
			errs[editors] = worlds.Update(ctx, "alpha", world.WorldMeta{Name: name})
		})
		close(start)
		wg.Wait()
		for _, err := range errs {
			storetest.WantOK(t, name, err)
		}

		w, err := store.World(ctx, "alpha")
		storetest.WantOK(t, "World", err)
		if w.Name != name {
			t.Fatalf("%s: the World is still called %q", name, w.Name)
		}
		for _, tr := range w.Triggers {
			if len(tr.Key) > 5 && tr.Key[:5] == "bell_" && tr.Narration.Name != name {
				t.Fatalf("%s: the edit of Trigger %q is lost, it is still called %q", name, tr.Key, tr.Narration.Name)
			}
		}
	}
}
