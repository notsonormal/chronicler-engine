package memstore_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func TestOpenCloseAndIsolation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	shipped := storetest.DefaultShipped()
	shipped.Presets[0].IsDefault = false

	var commits int
	var st ports.Store
	var err error
	st, err = memstore.Open(ports.Options{
		Shipped: shipped,
		OnCommit: func() {
			commits++
			// OnCommit runs with the write lock released.
			if _, e := st.Worlds(ctx); e != nil {
				t.Errorf("read inside OnCommit failed: %v", e)
			}
		},
	})
	storetest.WantOK(t, "Open", err)

	pr, err := st.Preset(ctx, shipped.Presets[0].ID)
	storetest.WantOK(t, "Preset", err)
	if !pr.IsDefault {
		t.Fatal("expected shipped preset IsDefault=true")
	}

	shipped.Worlds[0].Name = "MutatedInput"
	w, err := st.World(ctx, "alpha")
	storetest.WantOK(t, "World", err)
	w.Name = "MutatedCopy"
	w2, err := st.World(ctx, "alpha")
	storetest.WantOK(t, "World again", err)
	if w2.Name == "MutatedInput" || w2.Name == "MutatedCopy" {
		t.Fatalf("world aliased caller mutation: %q", w2.Name)
	}

	img := storetest.MakeImage(world.ImagePNG, []byte("hello-bytes"))
	orig := bytes.Clone(img.Data)
	storetest.WantOK(t, "a card with its image", st.SavePersona(ctx,
		world.Persona{Key: "pictured", CardSheet: world.CardSheet{ProfileImage: world.UploadedImagePrefix + img.Hash}}, img))
	img.Data[0] = 'X'
	gotImg, err := st.Image(ctx, img.Hash)
	storetest.WantOK(t, "Image", err)
	gotImg.Data[1] = 'Y'
	gotImg2, err := st.Image(ctx, img.Hash)
	storetest.WantOK(t, "Image again", err)
	if !bytes.Equal(gotImg2.Data, orig) {
		t.Fatalf("image data aliased: got %q, want %q", gotImg2.Data, orig)
	}

	gid, err := st.CreateGame(ctx, story.NewGame{
		WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-panic", DisplayName: "Panic", Settings: storetest.SampleGameSettings(),
	})
	storetest.WantOK(t, "CreateGame", err)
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
	storetest.WantOK(t, "Story after panic", err)
	if len(msgs) != 1 {
		t.Fatalf("Story len after panic = %d, want 1", len(msgs))
	}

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

	storetest.WantOK(t, "Close 1", st.Close())
	storetest.WantOK(t, "Close 2", st.Close())
}

func TestConcurrentAccess(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st, err := memstore.Open(ports.Options{Shipped: storetest.DefaultShipped()})
	storetest.WantOK(t, "Open", err)
	gid, err := st.CreateGame(ctx, story.NewGame{
		WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-race", DisplayName: "Race", Settings: storetest.SampleGameSettings(),
	})
	storetest.WantOK(t, "CreateGame", err)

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
	storetest.WantOK(t, "Story", err)
	if len(story) != 1+8*20 {
		t.Fatalf("Story len = %d, want %d", len(story), 1+8*20)
	}
}

func TestMemoryCapEnforcementAndSharedShipped(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	shipped := storetest.DefaultShipped()
	cache, err := memstore.PrepareShipped(shipped)
	storetest.WantOK(t, "PrepareShipped", err)
	shipped.Worlds[0].Name = "MutatedAfterPrepare"

	commits := storetest.NewCommits()
	st, err := memstore.OpenWithConfig(memstore.Config{
		Options:  ports.Options{OnCommit: commits.Inc},
		Shipped:  cache,
		MaxBytes: 16 * 1024,
	})
	storetest.WantOK(t, "OpenWithConfig", err)

	w, err := st.World(ctx, "alpha")
	storetest.WantOK(t, "World from cache", err)
	if w.Name == "MutatedAfterPrepare" {
		t.Fatalf("PrepareShipped aliased caller mutation")
	}

	gid, err := st.CreateGame(ctx, story.NewGame{
		WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-cap", DisplayName: "Cap", Settings: storetest.SampleGameSettings(),
	})
	storetest.WantOK(t, "CreateGame", err)
	commits.Reset()

	save := func(img world.Image) error {
		return st.SavePersona(ctx,
			world.Persona{Key: "pictured", CardSheet: world.CardSheet{ProfileImage: world.UploadedImagePrefix + img.Hash}}, img)
	}
	bigImg := storetest.MakeImage(world.ImagePNG, bytes.Repeat([]byte{0x42}, 20*1024))
	err = save(bigImg)
	storetest.WantErr(t, "an image over cap", err, errtext.ErrStorageLimit)
	storetest.AssertCommits(t, "an image over cap", commits, 0)

	smallImg := storetest.MakeImage(world.ImagePNG, bytes.Repeat([]byte{0x11}, 4*1024))
	storetest.WantOK(t, "an image under cap", save(smallImg))
	storetest.AssertCommits(t, "an image under cap", commits, 1)

	hugeText := string(bytes.Repeat([]byte("a"), 20*1024))
	err = st.UpdateWorld(ctx, "alpha", storetest.OnWorld(func(w *world.World) error {
		w.Description = hugeText
		return nil
	}))
	storetest.WantErr(t, "UpdateWorld over cap", err, errtext.ErrStorageLimit)
	storetest.AssertCommits(t, "UpdateWorld over cap", commits, 0)
	err = storetest.SaveCharacter(ctx, st, world.Character{
		WorldKey: "alpha", ID: "huge", CardSheet: world.CardSheet{Description: strings.Repeat("x", 32*1024)},
	})
	storetest.WantErr(t, "a card over cap", err, errtext.ErrStorageLimit)
	storetest.AssertCommits(t, "a card over cap", commits, 0)

	err = st.Update(ctx, gid, func(tx ports.GameTx) error {
		_, err := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: hugeText}})
		return err
	})
	storetest.WantErr(t, "Update over cap", err, errtext.ErrStorageLimit)
	storetest.AssertCommits(t, "Update over cap", commits, 0)

	msgs, err := st.Story(ctx, gid)
	storetest.WantOK(t, "Story after rejected update", err)
	if len(msgs) != 1 {
		t.Fatalf("Story len = %d, want 1 after rollback", len(msgs))
	}

	storetest.WantOK(t, "DeletePersona", st.DeletePersona(ctx, "pictured"))
	storetest.WantOK(t, "the same image after its delete", save(smallImg))

	commits.Reset()
	bigWorldImg := storetest.MakeImage(world.ImagePNG, bytes.Repeat([]byte{0x55}, 20*1024))
	err = st.ImportWorld(ctx, ports.WorldImport{
		World: world.World{
			WorldMeta: world.WorldMeta{
				Key:              "too_big_world",
				Name:             "Too Big",
				DefaultRoomImage: world.UploadedImagePrefix + bigWorldImg.Hash,
				NarratorMode:     world.ModeNovel,
				Perspective:      world.PerspectiveThird,
				Tense:            world.TensePast,
			},
		},
		Images: []world.Image{bigWorldImg},
	})
	storetest.WantErr(t, "ImportWorld over cap", err, errtext.ErrStorageLimit)
	storetest.AssertCommits(t, "ImportWorld over cap", commits, 0)
	if _, werr := st.World(ctx, "too_big_world"); !errors.Is(werr, errtext.ErrNotFound) {
		t.Fatalf("ImportWorld left partial world: %v", werr)
	}

	_, err = st.ImportGame(ctx, ports.GameImport{
		ReuseWorld: true,
		Game: story.Game{
			WorldKey:    "alpha",
			PersonaKey:  "hero-alpha",
			Name:        "too_big_import",
			DisplayName: "Too Big Import",
			Settings:    storetest.SampleGameSettings(),
		},
		Messages: []ports.ImportedMessage{{
			SourceID: 1,
			Kind:     story.MessageOpeningNarration,
			Swipes: []ports.ImportedSwipe{{
				Swipe: story.NewSwipe{
					Text:  string(bytes.Repeat([]byte("z"), 20*1024)),
					State: story.SwipeState{CurrentRoomID: "yard"},
				},
			}},
		}},
	})
	storetest.WantErr(t, "ImportGame over cap", err, errtext.ErrStorageLimit)
	storetest.AssertCommits(t, "ImportGame over cap", commits, 0)

	_, err = st.RecordCall(ctx, story.LLMMessage{
		GameID:     storetest.GameIDPtr(gid),
		Role:       failure.Narrator,
		Kind:       story.CallNarration,
		RawRequest: bytes.Repeat([]byte("r"), 20*1024),
	})
	storetest.WantErr(t, "RecordCall over cap", err, errtext.ErrStorageLimit)
	storetest.AssertCommits(t, "RecordCall over cap", commits, 0)

	tightSt, err := memstore.OpenWithConfig(memstore.Config{
		Shipped:  cache,
		MaxBytes: 10 * 1024,
	})
	storetest.WantOK(t, "Open tight store", err)
	betaID, err := tightSt.CreateGame(ctx, story.NewGame{
		WorldKey: "beta", PersonaKey: "traveler-free", Name: "g-tight", DisplayName: "Tight", Settings: storetest.SampleGameSettings(),
	})
	storetest.WantOK(t, "CreateGame beta", err)
	for range 20 {
		if _, rerr := tightSt.RecordCall(ctx, story.LLMMessage{
			Role: failure.Narrator, Kind: story.CallNarration, Model: "m",
			RawRequest: bytes.Repeat([]byte("r"), 1024),
		}); errors.Is(rerr, errtext.ErrStorageLimit) {
			break
		}
	}
	// A name as long as the limit does not fit, also without the whole LLM message log, and the
	// refused reset leaves the log as it was.
	logged, err := tightSt.ListAllLLMMessages(ctx)
	storetest.WantOK(t, "ListAllLLMMessages", err)
	_, err = tightSt.ResetGame(ctx, betaID, strings.Repeat("n", 16*1024))
	storetest.WantErr(t, "ResetGame over cap", err, errtext.ErrStorageLimit)
	if after, err := tightSt.ListAllLLMMessages(ctx); err != nil || len(after) != len(logged) {
		t.Fatalf("the refused reset left %d LLM messages of %d (%v)", len(after), len(logged), err)
	}
	if _, gerr := tightSt.Game(ctx, betaID); gerr != nil {
		t.Fatalf("ResetGame dropped original game on ErrStorageLimit: %v", gerr)
	}
}
