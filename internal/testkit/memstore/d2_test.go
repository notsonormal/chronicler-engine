package memstore_test

import (
	"bytes"
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
)

func TestOpenCloseAndIsolation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	shipped := memstore.DefaultShipped()
	shipped.Presets[0].IsDefault = false

	var commits int
	var st ports.Store
	var err error
	st, err = memstore.Open(ports.Options{
		Shipped: shipped,
		OnCommit: func() {
			commits++
			// Confirm the write lock is already released before OnCommit runs.
			if _, e := st.Worlds(ctx); e != nil {
				t.Errorf("read inside OnCommit failed: %v", e)
			}
		},
	})
	memstore.WantOK(t, "Open", err)

	// Shipped presets must be normalized to IsDefault=true even when input sets false.
	pr, err := st.Preset(ctx, shipped.Presets[0].ID)
	memstore.WantOK(t, "Preset", err)
	if !pr.IsDefault {
		t.Fatal("expected shipped preset IsDefault=true")
	}

	// Mutating shipped input or returned World must not alias store state.
	shipped.Worlds[0].Name = "MutatedInput"
	w, err := st.World(ctx, "alpha")
	memstore.WantOK(t, "World", err)
	w.Name = "MutatedCopy"
	w2, err := st.World(ctx, "alpha")
	memstore.WantOK(t, "World again", err)
	if w2.Name == "MutatedInput" || w2.Name == "MutatedCopy" {
		t.Fatalf("world aliased caller mutation: %q", w2.Name)
	}

	// PutImage and Image must deep-copy byte slices.
	img := memstore.MakeImage(world.ImagePNG, []byte("hello-bytes"))
	orig := bytes.Clone(img.Data)
	memstore.WantOK(t, "PutImage", st.PutImage(ctx, img))
	img.Data[0] = 'X'
	gotImg, err := st.Image(ctx, img.Hash)
	memstore.WantOK(t, "Image", err)
	gotImg.Data[1] = 'Y'
	gotImg2, err := st.Image(ctx, img.Hash)
	memstore.WantOK(t, "Image again", err)
	if !bytes.Equal(gotImg2.Data, orig) {
		t.Fatalf("image data aliased: got %q, want %q", gotImg2.Data, orig)
	}

	// Panic inside Update must roll back state and ID counters, unlock store, and skip OnCommit.
	gid, err := st.CreateGame(ctx, story.NewGame{
		WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-panic", DisplayName: "Panic", Settings: memstore.SampleGameSettings(),
	})
	memstore.WantOK(t, "CreateGame", err)
	beforeCommits := commits

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		_ = st.Update(ctx, gid, func(tx ports.GameTx) error {
			if _, e := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "ghost"}}); e != nil {
				return e
			}
			panic("boom")
		})
	}()
	if recovered != "boom" {
		t.Fatalf("recovered = %v, want boom", recovered)
	}
	if commits != beforeCommits {
		t.Fatalf("OnCommit fired on panic: got %d, want %d", commits, beforeCommits)
	}
	msgs, err := st.Story(ctx, gid)
	memstore.WantOK(t, "Story after panic", err)
	if len(msgs) != 1 {
		t.Fatalf("Story len after panic = %d, want 1", len(msgs))
	}

	// Error rollback also leaves store untouched and fires zero OnCommit callbacks.
	sentinel := errors.New("abort")
	err = st.Update(ctx, gid, func(tx ports.GameTx) error {
		if _, e := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "abort"}}); e != nil {
			return e
		}
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("Update err = %v, want %v", err, sentinel)
	}
	if commits != beforeCommits {
		t.Fatalf("OnCommit fired on rollback: got %d, want %d", commits, beforeCommits)
	}

	// Close is idempotent.
	memstore.WantOK(t, "Close 1", st.Close())
	memstore.WantOK(t, "Close 2", st.Close())
}

func TestConcurrentAccess(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st, err := memstore.Open(ports.Options{Shipped: memstore.DefaultShipped()})
	memstore.WantOK(t, "Open", err)
	gid, err := st.CreateGame(ctx, story.NewGame{
		WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-race", DisplayName: "Race", Settings: memstore.SampleGameSettings(),
	})
	memstore.WantOK(t, "CreateGame", err)

	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 20 {
				if e := st.Update(ctx, gid, func(tx ports.GameTx) error {
					_, err := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "line"}})
					return err
				}); e != nil {
					t.Errorf("Update: %v", e)
				}
				if _, e := st.GameRecords(ctx, gid); e != nil {
					t.Errorf("GameRecords: %v", e)
				}
			}
		}()
	}
	wg.Wait()
	story, err := st.Story(ctx, gid)
	memstore.WantOK(t, "Story", err)
	if len(story) != 1+8*20 {
		t.Fatalf("Story len = %d, want %d", len(story), 1+8*20)
	}
}
