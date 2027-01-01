package catalogue_test

import (
	"fmt"
	"slices"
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
	worlds := catalogue.NewWorlds(store)
	triggers := catalogue.NewTriggers(worlds)

	const editors = 8
	bells := make([]ident.TriggerKey, editors)
	for i := range editors {
		key, err := triggers.Add(ctx, "alpha", world.NewTrigger{Kind: world.TriggerEvent, Name: "Bell", Text: "The bell rings."})
		storetest.WantOK(t, "Add", err)
		bells[i] = key
	}

	for round := range 50 {
		name := fmt.Sprintf("Round %d", round)
		start := make(chan struct{})
		errs := make([]error, editors+1)
		var wg sync.WaitGroup
		for i := range editors {
			wg.Go(func() {
				<-start
				errs[i] = triggers.Edit(ctx, "alpha", bells[i], world.TriggerEdit{Name: &name})
			})
		}
		wg.Go(func() {
			<-start
			errs[editors] = rename(ctx, worlds, "alpha", name)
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
			if slices.Contains(bells, tr.Key) && tr.Narration.Name != name {
				t.Fatalf("%s: the edit of Trigger %q is lost, it is still called %q", name, tr.Key, tr.Narration.Name)
			}
		}
	}
}
