package memstore_test

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
	"github.com/notsonormal/chronicler-engine/internal/testkit/testimages"
)

func TestTheStorageLimitTakesHistoryOldestFirstAndARefusedEditTakesNone(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	clock := storetest.NewClock(storetest.BaseTime())
	commits := storetest.NewCommits()
	shipped, err := memstore.PrepareShipped(storetest.DefaultShipped())
	storetest.WantOK(t, "PrepareShipped", err)
	st, err := memstore.OpenWithConfig(memstore.Config{
		Options: ports.Options{Clock: clock.Now, OnCommit: commits.Inc}, Shipped: shipped, MaxBytes: 20 * 1024,
	})
	storetest.WantOK(t, "OpenWithConfig", err)
	describe := func(text string) error {
		clock.Advance(2 * time.Hour) // each edit is its own version
		return st.UpdateWorld(ctx, "alpha", func(c *world.Contents) error {
			c.World.Description = text
			return nil
		})
	}
	history := func() world.History {
		_, h, err := st.WorldHistory(ctx, "alpha")
		storetest.WantOK(t, "WorldHistory", err)
		return h
	}

	// Only the history names this image after the second edit.
	img := storetest.MakeImage(world.ImagePNG, []byte("portrait"))
	storetest.WantOK(t, "PutImage", storetest.PutImage(ctx, st, img))
	storetest.WantOK(t, "an edit with the image", describe("![]("+world.UploadedImagePrefix+img.Hash+")"))
	storetest.WantOK(t, "an edit without it", describe("plain"))

	const edits = 60
	var stepsOnly bool
	for i := range edits {
		storetest.WantOK(t, "edit", describe(strings.Repeat(string(rune('a'+i%26)), 1024)))
		h := history()
		// A step goes only once no version is left.
		if len(h.Undo) < min(i+3, world.UndoStepsKept) {
			if len(h.Older) != 0 {
				t.Fatalf("edit %d: %d steps left while %d versions are kept", i, len(h.Undo), len(h.Older))
			}
			stepsOnly = true
		}
		// The oldest versions go first, so those that stay are the latest ones.
		for n, v := range h.Older {
			if v.Number != h.Newest-len(h.Older)+n {
				t.Fatalf("edit %d: versions %v, newest %d", i, h.Versions(), h.Newest)
			}
		}
	}
	h := history()
	if !stepsOnly || len(h.Undo) == 0 {
		t.Fatalf("the limit left %d steps and %d versions", len(h.Undo), len(h.Older))
	}
	_, err = st.Image(ctx, img.Hash)
	storetest.WantErr(t, "the image that only the dropped history named", err, errtext.ErrNotFound)

	commits.Reset()
	storetest.WantErr(t, "an edit that does not fit even without history",
		describe(strings.Repeat("z", 40*1024)), errtext.ErrStorageLimit)
	storetest.AssertCommits(t, "a refused edit", commits, 0)
	if !reflect.DeepEqual(history(), h) {
		t.Fatalf("a refused edit changed the history: %+v", history().Versions())
	}
}

func TestAtTheLimitTheOldestLLMMessagesGoBeforeAnyHistory(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	shipped, err := memstore.PrepareShipped(storetest.DefaultShipped())
	storetest.WantOK(t, "PrepareShipped", err)
	st, err := memstore.OpenWithConfig(memstore.Config{Shipped: shipped, MaxBytes: 40 * 1024})
	storetest.WantOK(t, "OpenWithConfig", err)
	describe := func(text string) {
		t.Helper()
		storetest.WantOK(t, "edit", st.UpdateWorld(ctx, "alpha", func(c *world.Contents) error {
			c.World.Description = text
			return nil
		}))
	}
	for i := range 5 {
		describe(strings.Repeat("h", 100+i))
	}
	for range 60 {
		_, err := st.RecordCall(ctx, story.LLMMessage{
			Role: failure.Narrator, Kind: story.CallNarration, Model: "m", RawRequest: bytes.Repeat([]byte("r"), 1024),
		})
		storetest.WantOK(t, "RecordCall", err)
	}
	// The log fills the limit now.
	logged, err := st.ListAllLLMMessages(ctx)
	storetest.WantOK(t, "ListAllLLMMessages", err)
	describe(strings.Repeat("w", 8*1024))
	_, history, err := st.WorldHistory(ctx, "alpha")
	storetest.WantOK(t, "WorldHistory", err)
	if len(history.Undo) != 6 {
		t.Fatalf("%d Undo steps, want all 6", len(history.Undo))
	}
	left, err := st.ListAllLLMMessages(ctx)
	storetest.WantOK(t, "ListAllLLMMessages", err)
	if len(left) == 0 || len(left) >= len(logged) || left[len(left)-1].ID != logged[len(logged)-1].ID {
		t.Fatalf("%d of %d LLM messages are left", len(left), len(logged))
	}
}

// With a 40 KiB limit, an edit with an upload and a text that is too long is refused and drops
// nothing.
func TestARefusedEditWithAnUploadLeavesNoImageAndTheWholeHistory(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	clock := storetest.NewClock(storetest.BaseTime())
	shipped, err := memstore.PrepareShipped(storetest.DefaultShipped())
	storetest.WantOK(t, "PrepareShipped", err)
	st, err := memstore.OpenWithConfig(memstore.Config{
		Options: ports.Options{Clock: clock.Now}, Shipped: shipped, MaxBytes: 40 * 1024,
	})
	storetest.WantOK(t, "OpenWithConfig", err)
	for i := range 12 {
		clock.Advance(2 * time.Hour)
		storetest.WantOK(t, "edit", st.UpdateWorld(ctx, "alpha", func(c *world.Contents) error {
			c.World.Description = strings.Repeat(string(rune('a'+i)), 2048)
			return nil
		}))
	}
	_, before, err := st.WorldHistory(ctx, "alpha")
	storetest.WantOK(t, "WorldHistory", err)
	characters := catalogue.NewCharacters(catalogue.NewWorlds(st))
	card, err := st.Character(ctx, "alpha", "aria")
	storetest.WantOK(t, "Character", err)
	card.Description = strings.Repeat("x", 40*1024)
	_, err = characters.Update(ctx, "alpha", "aria", card, catalogue.PortraitUploads{
		Headshot: &catalogue.PortraitUpload{Data: testimages.PNG("headshot")},
	})
	storetest.WantErr(t, "Update", err, errtext.ErrStorageLimit)
	_, after, err := st.WorldHistory(ctx, "alpha")
	storetest.WantOK(t, "WorldHistory", err)
	if !reflect.DeepEqual(after, before) {
		t.Fatalf("the refused edit changed the history: %d steps of %d", len(after.Undo), len(before.Undo))
	}
	hashes, err := st.ListImageHashes(ctx)
	storetest.WantOK(t, "ListImageHashes", err)
	if len(hashes) != 0 {
		t.Fatalf("the refused edit left images %v", hashes)
	}
}

func TestARestoreLeavesOutTheHistoryOfAWorldThatIsGone(t *testing.T) {
	t.Parallel()
	shipped, err := memstore.PrepareShipped(storetest.DefaultShipped())
	storetest.WantOK(t, "PrepareShipped", err)
	st, err := memstore.OpenWithConfig(memstore.Config{Shipped: shipped})
	storetest.WantOK(t, "OpenWithConfig", err)
	mem, ok := st.(*memstore.Store)
	if !ok {
		t.Fatalf("the store is a %T", st)
	}
	snap, _ := mem.Snapshot()
	name := world.CardSheet{Name: "Old"}
	snap.Histories = map[ident.WorldKey]world.History{"gone": {
		Newest: 1, LastStep: 1,
		Undo: []world.Step{{ID: 1, Back: world.Patch{Characters: map[ident.CharacterID]*world.CardSheet{"aria": &name}}}},
	}}
	restored, err := memstore.OpenFromSnapshot(memstore.Config{Shipped: shipped}, snap)
	storetest.WantOK(t, "OpenFromSnapshot", err)
	storetest.WantOK(t, "CreateWorld", storetest.CreateWorld(t.Context(), restored, world.WorldMeta{Key: "gone", Name: "New"}))
	has, _, err := restored.HistorySteps(t.Context(), "gone")
	storetest.WantOK(t, "HistorySteps", err)
	if has {
		t.Fatal("the new World has the Undo of the old one")
	}
}

// An edit that cannot fit is refused without dropping the history row by row: with this many
// versions that would take minutes.
func TestAnEditThatCannotFitIsRefusedSoonAlsoWithALongHistory(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	clock := storetest.NewClock(storetest.BaseTime())
	shipped, err := memstore.PrepareShipped(storetest.DefaultShipped())
	storetest.WantOK(t, "PrepareShipped", err)
	st, err := memstore.OpenWithConfig(memstore.Config{
		Options: ports.Options{Clock: clock.Now}, Shipped: shipped, MaxBytes: 4 << 20,
	})
	storetest.WantOK(t, "OpenWithConfig", err)
	describe := func(text string) error {
		clock.Advance(2 * time.Hour)
		return st.UpdateWorld(ctx, "alpha", func(c *world.Contents) error {
			c.World.Description = text
			return nil
		})
	}
	const versions = 2000
	for i := range versions {
		storetest.WantOK(t, "edit", describe(strings.Repeat(string(rune('a'+i%26)), 1024)))
	}
	start := time.Now()
	storetest.WantErr(t, "an edit that never fits", describe(strings.Repeat("z", 5<<20)), errtext.ErrStorageLimit)
	if took := time.Since(start); took > 20*time.Second {
		t.Fatalf("the refusal took %s", took)
	}
	_, history, err := st.WorldHistory(ctx, "alpha")
	storetest.WantOK(t, "WorldHistory", err)
	if len(history.Older) != versions {
		t.Fatalf("%d versions are left, want %d", len(history.Older), versions)
	}
}
