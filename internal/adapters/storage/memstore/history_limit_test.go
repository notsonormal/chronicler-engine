package memstore_test

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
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
		return st.UpdateWorld(ctx, "alpha", func(c *world.Contents, h *world.History) error {
			before := c.Clone()
			c.World.Description = text
			h.Record(before, *c, clock.Now())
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
	storetest.WantOK(t, "PutImage", st.PutImage(ctx, img))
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
