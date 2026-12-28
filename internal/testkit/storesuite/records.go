package storesuite

import (
	"bytes"
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
)

// recordsGroup returns scenarios covering S29 through S32 on both Memory and SQLite.
func recordsGroup() group {
	return group{
		Name: "records",
		Scenarios: []scenario{
			{Name: "memory_and_card_changes_filtering_and_order", Covers: "S29", Run: testMemoryAndCardChanges},
			{Name: "llm_messages_and_role_health", Covers: "S30", Run: testLLMMessages},
			{Name: "prune_preserves_newest_per_role", Covers: "S31", Run: testPruneLLMMessages},
			{Name: "images_validation_dedup_and_gc", Covers: "S32", Run: testImagesAndGC},
		},
	}
}

func testMemoryAndCardChanges(t *testing.T, design memstore.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *memstore.Env, _ memstore.Backend) {
		gid, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-rec", DisplayName: "Rec", Settings: memstore.SampleGameSettings(),
		})
		memstore.WantOK(t, "CreateGame", err)

		var msg1, msg2 ident.MessageID
		memstore.WantOK(t, "seed story", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			st, e := tx.Story()
			if e != nil {
				return e
			}
			msg1 = st[0].ID
			ids, e := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "two"}})
			if e != nil {
				return e
			}
			msg2 = ids[0]
			_, e = tx.AddSwipe(msg2, story.NewSwipe{Text: "two-alt"})
			return e
		}))

		gBefore, _ := env.Store.Game(ctx, gid)
		env.Clock.Advance(time.Minute)
		// Empty slice still validates (msgID, swipeIndex).
		memstore.WantErr(t, "SaveMemoryEntries bad swipe", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.SaveMemoryEntries(msg2, 9, nil)
			return e
		}), errtext.ErrNotFound)
		memstore.WantErr(t, "SaveCardChanges bad swipe", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.SaveCardChanges(msg2, 9, nil)
			return e
		}), errtext.ErrNotFound)
		memstore.WantOK(t, "empty slices valid target", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			m, e := tx.SaveMemoryEntries(msg2, 1, nil)
			if e != nil {
				return e
			}
			if m != nil {
				return fmt.Errorf("empty memory = %v, want nil", m)
			}
			c, e := tx.SaveCardChanges(msg2, 1, nil)
			if e != nil {
				return e
			}
			if c != nil {
				return fmt.Errorf("empty card changes = %v, want nil", c)
			}
			return nil
		}))

		// Save memories on inactive swipe 0 and active swipe 1 across msg1 and msg2.
		memstore.WantOK(t, "save memories and card changes", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			if _, e := tx.SaveMemoryEntries(msg2, 0, []story.NewMemoryEntry{{FirstMessageID: msg2, LastMessageID: msg2, WhatHappened: "hidden-inactive", Position: 0}}); e != nil {
				return e
			}
			if _, e := tx.SaveMemoryEntries(msg2, 1, []story.NewMemoryEntry{
				{FirstMessageID: msg2, LastMessageID: msg2, WhatHappened: "m2-p1", Position: 1},
				{FirstMessageID: msg2, LastMessageID: msg2, WhatHappened: "m2-p0", Position: 0},
			}); e != nil {
				return e
			}
			if _, e := tx.SaveMemoryEntries(msg1, 1, []story.NewMemoryEntry{{FirstMessageID: msg1, LastMessageID: msg1, WhatHappened: "m1-p5", Position: 5}}); e != nil {
				return e
			}
			if _, e := tx.SaveCardChanges(msg2, 0, []story.NewCardChange{{TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRole, NewText: "inactive"}}); e != nil {
				return e
			}
			if _, e := tx.SaveCardChanges(msg2, 1, []story.NewCardChange{{TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRole, NewText: "active-sw"}}); e != nil {
				return e
			}
			if _, e := tx.SaveManualCardChange(story.NewCardChange{SourceMessageID: 0, TargetKind: story.CardPersona, TargetID: "hero-alpha", Field: story.FieldSecrets, NewText: "manual-zero"}); e != nil {
				return e
			}
			_, e := tx.SaveManualCardChange(story.NewCardChange{SourceMessageID: msg2, TargetKind: story.CardPersona, TargetID: "hero-alpha", Field: story.FieldScenario, NewText: "manual-msg2"})
			return e
		}))

		gAfter, _ := env.Store.Game(ctx, gid)
		if !gAfter.UpdatedAt.Equal(gBefore.UpdatedAt) {
			t.Fatalf("memory/card writes bumped UpdatedAt")
		}
		mems, err := env.Store.MemoryEntries(ctx, gid)
		memstore.WantOK(t, "MemoryEntries", err)
		if len(mems) != 3 || mems[0].WhatHappened != "m1-p5" || mems[1].WhatHappened != "m2-p0" || mems[2].WhatHappened != "m2-p1" {
			t.Fatalf("MemoryEntries order/filter = %+v", mems)
		}
		ccs, err := env.Store.CardChanges(ctx, gid)
		memstore.WantOK(t, "CardChanges", err)
		if len(ccs) != 3 || ccs[0].Origin != story.OriginMemoryWriter || ccs[1].Origin != story.OriginPlayer || ccs[2].Origin != story.OriginPlayer {
			t.Fatalf("CardChanges = %+v", ccs)
		}

		// DeleteLast deletes swipe-owned card change on msg2, but both manual card changes survive.
		memstore.WantOK(t, "DeleteLast", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.DeleteLast()
		}))
		ccs, _ = env.Store.CardChanges(ctx, gid)
		if len(ccs) != 2 || ccs[0].NewText != "manual-zero" || ccs[1].NewText != "manual-msg2" {
			t.Fatalf("manual card changes did not survive DeleteLast: %+v", ccs)
		}
	})
}

func testLLMMessages(t *testing.T, design memstore.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *memstore.Env, b memstore.Backend) {
		memstore.WantErr(t, "bad role", func() error {
			_, e := env.Store.RecordCall(ctx, story.LLMMessage{Role: "bad", Kind: story.CallNarration})
			return e
		}(), errtext.ErrInvalidInput)
		memstore.WantErr(t, "bad kind", func() error {
			_, e := env.Store.RecordCall(ctx, story.LLMMessage{Role: failure.Narrator, Kind: "bad"})
			return e
		}(), errtext.ErrInvalidInput)
		memstore.WantErr(t, "negative duration_ms", func() error {
			_, e := env.Store.RecordCall(ctx, story.LLMMessage{Role: failure.Narrator, Kind: story.CallNarration, DurationMS: -1})
			return e
		}(), errtext.ErrInvalidInput)
		memstore.WantErr(t, "missing gameID", func() error {
			_, e := env.Store.RecordCall(ctx, story.LLMMessage{GameID: memstore.GameIDPtr(999), Role: failure.Narrator, Kind: story.CallNarration})
			return e
		}(), errtext.ErrNotFound)

		gid, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "beta", PersonaKey: "traveler-free", Name: "g-llm", DisplayName: "LLM", Settings: memstore.SampleGameSettings(),
		})
		memstore.WantOK(t, "CreateGame", err)

		est := time.FixedZone("EST", -5*3600)
		rawAt := time.Date(2026, 5, 1, 8, 0, 0, 555666777, est)
		id1, err := env.Store.RecordCall(ctx, story.LLMMessage{
			GameID: nil, Role: failure.Trigger, Kind: story.CallQuantifier, At: rawAt, DurationMS: 6420,
			RawRequest: []byte("not-json{{{"), RawResponse: []byte("bad-json"), Error: "timeout",
		})
		memstore.WantOK(t, "RecordCall nil game", err)
		id2, err := env.Store.RecordCall(ctx, story.LLMMessage{
			GameID: memstore.GameIDPtr(gid), Role: failure.Narrator, Kind: story.CallNarration, ParsedText: "ok",
		})
		memstore.WantOK(t, "RecordCall game", err)

		// RecordCall never touches Game.Failure.
		g, _ := env.Store.Game(ctx, gid)
		if g.Failure != nil {
			t.Fatalf("RecordCall modified Game.Failure: %+v", g.Failure)
		}
		if b.SQLite {
			env.Reopen(ctx, t)
		}
		all, err := env.Store.ListLLMMessages(ctx, nil, 0)
		memstore.WantOK(t, "ListLLMMessages nil", err)
		if len(all) != 2 || all[0].ID != id2 || all[1].ID != id1 || string(all[1].RawRequest) != "not-json{{{" ||
			!all[1].At.Equal(rawAt) || all[1].At.Location() != time.UTC || all[1].DurationMS != 6420 || all[0].DurationMS != 0 {
			t.Fatalf("ListLLMMessages nil = %+v", all)
		}
		gotOne, err := env.Store.LLMMessage(ctx, id1)
		memstore.WantOK(t, "LLMMessage id1", err)
		if gotOne.ID != id1 || string(gotOne.RawRequest) != "not-json{{{" || !gotOne.At.Equal(rawAt) || gotOne.DurationMS != 6420 {
			t.Fatalf("LLMMessage(id1) = %+v", gotOne)
		}
		_, err = env.Store.LLMMessage(ctx, id2+999)
		memstore.WantErr(t, "LLMMessage missing", err, errtext.ErrNotFound)
		asc, err := env.Store.ListAllLLMMessages(ctx)
		memstore.WantOK(t, "ListAllLLMMessages", err)
		if len(asc) != 2 || asc[0].ID != id1 || asc[1].ID != id2 {
			t.Fatalf("ListAllLLMMessages order = %+v", asc)
		}
		missing, err := env.Store.ListLLMMessages(ctx, memstore.GameIDPtr(999), 10)
		memstore.WantOK(t, "ListLLMMessages missing game", err)
		if missing == nil || len(missing) != 0 {
			t.Fatalf("missing gameFilter = %#v, want non-nil empty slice", missing)
		}
		newest, err := env.Store.NewestPerRole(ctx)
		memstore.WantOK(t, "NewestPerRole", err)
		if len(newest) != 2 || newest[failure.Trigger].ID != id1 || newest[failure.Narrator].ID != id2 {
			t.Fatalf("NewestPerRole = %+v", newest)
		}
		check, err := env.Store.RecordCall(ctx, story.LLMMessage{Role: failure.ObjectiveCheck, Kind: story.CallObjectiveCheck})
		memstore.WantOK(t, "RecordCall Objective check", err)
		newest, err = env.Store.NewestPerRole(ctx)
		memstore.WantOK(t, "NewestPerRole with the Objective check", err)
		if got := newest[failure.ObjectiveCheck]; got.ID != check || got.Kind != story.CallObjectiveCheck {
			t.Fatalf("NewestPerRole Objective check = %+v", got)
		}
	})
}

func testPruneLLMMessages(t *testing.T, design memstore.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *memstore.Env, _ memstore.Backend) {
		_, err := env.Store.PruneLLMMessages(ctx, -1)
		memstore.WantErr(t, "negative keepPerGame", err, errtext.ErrInvalidInput)

		g1, err := env.Store.CreateGame(ctx, story.NewGame{WorldKey: "beta", PersonaKey: "traveler-free", Name: "g-pr1", DisplayName: "P1", Settings: memstore.SampleGameSettings()})
		memstore.WantOK(t, "g1", err)
		g2, err := env.Store.CreateGame(ctx, story.NewGame{WorldKey: "beta", PersonaKey: "traveler-free", Name: "g-pr2", DisplayName: "P2", Settings: memstore.SampleGameSettings()})
		memstore.WantOK(t, "g2", err)

		// RoleNarrator newest is on g1 (id3); RoleOptions only exists on nil game (id2).
		_, err = env.Store.RecordCall(ctx, story.LLMMessage{GameID: memstore.GameIDPtr(g1), Role: failure.Narrator, Kind: story.CallNarration})
		memstore.WantOK(t, "id1", err)
		id2, err := env.Store.RecordCall(ctx, story.LLMMessage{GameID: nil, Role: failure.Options, Kind: story.CallOptions})
		memstore.WantOK(t, "id2", err)
		id3, err := env.Store.RecordCall(ctx, story.LLMMessage{GameID: memstore.GameIDPtr(g2), Role: failure.Narrator, Kind: story.CallNarration})
		memstore.WantOK(t, "id3", err)

		deleted, err := env.Store.PruneLLMMessages(ctx, 0)
		memstore.WantOK(t, "PruneLLMMessages(0)", err)
		if deleted != 1 {
			t.Fatalf("deleted = %d, want 1", deleted)
		}
		env.Commits.Reset()
		deleted, err = env.Store.PruneLLMMessages(ctx, 0)
		memstore.WantOK(t, "PruneLLMMessages noop", err)
		if deleted != 0 {
			t.Fatalf("noop deleted = %d, want 0", deleted)
		}
		memstore.AssertCommits(t, "prune 0 rows", env.Commits, 0)

		rem, err := env.Store.ListAllLLMMessages(ctx)
		memstore.WantOK(t, "ListAllLLMMessages", err)
		if len(rem) != 2 || rem[0].ID != id2 || rem[1].ID != id3 {
			t.Fatalf("remaining after prune(0) = %+v, want [%d, %d]", rem, id2, id3)
		}
	})
}

func testImagesAndGC(t *testing.T, design memstore.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *memstore.Env, b memstore.Backend) {
		memstore.WantErr(t, "empty data", env.Store.PutImage(ctx, world.Image{Hash: memstore.HashBytes(nil), MIMEType: world.ImagePNG}), errtext.ErrInvalidInput)
		memstore.WantErr(t, "bad mime", env.Store.PutImage(ctx, memstore.MakeImage("image/gif", []byte("gif"))), errtext.ErrInvalidInput)
		badHash := memstore.MakeImage(world.ImagePNG, []byte("abc"))
		badHash.Hash = strings.ToUpper(badHash.Hash)
		memstore.WantErr(t, "uppercase hash", env.Store.PutImage(ctx, badHash), errtext.ErrInvalidInput)
		wrongHash := memstore.MakeImage(world.ImagePNG, []byte("abc"))
		wrongHash.Hash = memstore.HashBytes([]byte("xyz"))
		memstore.WantErr(t, "wrong hash", env.Store.PutImage(ctx, wrongHash), errtext.ErrInvalidInput)

		img1 := memstore.MakeImage(world.ImagePNG, []byte("portrait-one"))
		img2 := memstore.MakeImage(world.ImageJPEG, []byte("portrait-two"))
		imgUnref := memstore.MakeImage(world.ImageWebP, []byte("uploaded-concurrently"))

		env.Commits.Reset()
		memstore.WantOK(t, "PutImage img1", env.Store.PutImage(ctx, img1))
		memstore.AssertCommits(t, "PutImage new", env.Commits, 1)
		// Mutate caller slice to verify deep copy on Memory.
		img1.Data[0] = 'X'
		got, err := env.Store.Image(ctx, img1.Hash)
		memstore.WantOK(t, "Image img1", err)
		if !bytes.Equal(got.Data, []byte("portrait-one")) {
			t.Fatalf("PutImage did not copy data")
		}
		got.Data[0] = 'Y'
		got2, _ := env.Store.Image(ctx, img1.Hash)
		if !bytes.Equal(got2.Data, []byte("portrait-one")) {
			t.Fatalf("Image did not copy data")
		}
		// Duplicate PutImage is idempotent no-op with 0 OnCommit.
		dup := memstore.MakeImage(world.ImagePNG, []byte("portrait-one"))
		env.Commits.Reset()
		memstore.WantOK(t, "PutImage dup", env.Store.PutImage(ctx, dup))
		memstore.AssertCommits(t, "PutImage dup", env.Commits, 0)

		memstore.WantOK(t, "PutImage img2", env.Store.PutImage(ctx, img2))
		memstore.WantOK(t, "PutImage unref", env.Store.PutImage(ctx, imgUnref))
		hashes, err := env.Store.ListImageHashes(ctx)
		memstore.WantOK(t, "ListImageHashes initial", err)
		if !slices.Equal(hashes, []string{img1.Hash, img2.Hash, imgUnref.Hash}) {
			t.Fatalf("ListImageHashes initial = %v, want [%s %s %s]", hashes, img1.Hash, img2.Hash, imgUnref.Hash)
		}

		// Unknown image rejected on Character and Persona save; static paths untouched.
		memstore.WantErr(t, "Char unknown image", env.Store.SaveCharacter(ctx, world.Character{
			WorldKey: "alpha", ID: "aria", CardSheet: world.CardSheet{Name: "Aria", ProfileImage: world.UploadedImagePrefix + memstore.HashBytes([]byte("missing"))},
		}), ports.ErrUnknownImage)
		memstore.WantErr(t, "Persona unknown image", env.Store.SavePersona(ctx, world.Persona{
			Key: "hero-alpha", WorldKey: "alpha", CardSheet: world.CardSheet{Name: "Rowan", HeadshotImage: world.UploadedImagePrefix + memstore.HashBytes([]byte("missing"))},
		}), ports.ErrUnknownImage)

		// Both aria and hero-alpha reference img1; aria also has img2 as headshot.
		memstore.WantOK(t, "SaveCharacter aria imgs", env.Store.SaveCharacter(ctx, world.Character{
			WorldKey: "alpha", ID: "aria", CardSheet: world.CardSheet{Name: "Aria", ProfileImage: world.UploadedImagePrefix + img1.Hash, HeadshotImage: world.UploadedImagePrefix + img2.Hash},
		}))
		memstore.WantOK(t, "SavePersona hero-alpha img1", env.Store.SavePersona(ctx, world.Persona{
			Key: "hero-alpha", WorldKey: "alpha", CardSheet: world.CardSheet{Name: "Rowan", ProfileImage: world.UploadedImagePrefix + img1.Hash},
		}))
		// Removing img2 from aria GCs img2, leaves img1 (still used by hero-alpha) and imgUnref.
		memstore.WantOK(t, "Update aria drop img2", env.Store.SaveCharacter(ctx, world.Character{
			WorldKey: "alpha", ID: "aria", CardSheet: world.CardSheet{Name: "Aria", ProfileImage: world.UploadedImagePrefix + img1.Hash},
		}))
		_, err = env.Store.Image(ctx, img2.Hash)
		memstore.WantErr(t, "img2 GC'd", err, errtext.ErrNotFound)
		_, err = env.Store.Image(ctx, img1.Hash)
		memstore.WantOK(t, "img1 kept", err)
		_, err = env.Store.Image(ctx, imgUnref.Hash)
		memstore.WantOK(t, "imgUnref not swept", err)

		// DeleteWorld alpha removes aria and hero-alpha, GC'ing img1, still keeping imgUnref.
		memstore.WantOK(t, "DeleteWorld alpha", env.Store.DeleteWorld(ctx, "alpha"))
		if b.SQLite {
			env.Reopen(ctx, t)
		}
		_, err = env.Store.Image(ctx, img1.Hash)
		memstore.WantErr(t, "img1 GC'd after world delete", err, errtext.ErrNotFound)
		_, err = env.Store.Image(ctx, imgUnref.Hash)
		memstore.WantOK(t, "imgUnref still kept", err)

		// DeleteCharacter and DeletePersona also GC unreferenced portraits.
		imgChar := memstore.MakeImage(world.ImagePNG, []byte("beta-char-portrait"))
		imgPers := memstore.MakeImage(world.ImagePNG, []byte("free-persona-portrait"))
		memstore.WantOK(t, "PutImage char", env.Store.PutImage(ctx, imgChar))
		memstore.WantOK(t, "PutImage pers", env.Store.PutImage(ctx, imgPers))
		memstore.WantOK(t, "SaveCharacter beta/aria img", env.Store.SaveCharacter(ctx, world.Character{
			WorldKey: "beta", ID: "aria", CardSheet: world.CardSheet{Name: "Aria", ProfileImage: world.UploadedImagePrefix + imgChar.Hash},
		}))
		memstore.WantOK(t, "SavePersona free img", env.Store.SavePersona(ctx, world.Persona{
			Key: "traveler-free", CardSheet: world.CardSheet{Name: "Morgan", HeadshotImage: world.UploadedImagePrefix + imgPers.Hash},
		}))
		memstore.WantOK(t, "DeleteCharacter beta/aria", env.Store.DeleteCharacter(ctx, "beta", "aria"))
		memstore.WantOK(t, "DeletePersona traveler-free", env.Store.DeletePersona(ctx, "traveler-free"))
		_, err = env.Store.Image(ctx, imgChar.Hash)
		memstore.WantErr(t, "imgChar GC'd after DeleteCharacter", err, errtext.ErrNotFound)
		_, err = env.Store.Image(ctx, imgPers.Hash)
		memstore.WantErr(t, "imgPers GC'd after DeletePersona", err, errtext.ErrNotFound)
		_, err = env.Store.Image(ctx, imgUnref.Hash)
		memstore.WantOK(t, "imgUnref survived card deletes", err)
		hashes, err = env.Store.ListImageHashes(ctx)
		memstore.WantOK(t, "ListImageHashes final", err)
		if !slices.Equal(hashes, []string{imgUnref.Hash}) {
			t.Fatalf("ListImageHashes final = %v, want [%s]", hashes, imgUnref.Hash)
		}

		// DeleteImage removes an unreferenced image and is a no-op for missing hashes.
		env.Commits.Reset()
		memstore.WantOK(t, "DeleteImage missing", env.Store.DeleteImage(ctx, memstore.HashBytes([]byte("absent"))))
		memstore.AssertCommits(t, "DeleteImage missing", env.Commits, 0)
		memstore.WantOK(t, "DeleteImage unref", env.Store.DeleteImage(ctx, imgUnref.Hash))
		memstore.AssertCommits(t, "DeleteImage unref", env.Commits, 1)
		_, err = env.Store.Image(ctx, imgUnref.Hash)
		memstore.WantErr(t, "imgUnref deleted", err, errtext.ErrNotFound)
		hashes, err = env.Store.ListImageHashes(ctx)
		memstore.WantOK(t, "ListImageHashes empty", err)
		if len(hashes) != 0 {
			t.Fatalf("ListImageHashes empty = %v, want []", hashes)
		}
	})
}
