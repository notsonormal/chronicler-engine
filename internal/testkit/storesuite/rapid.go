package storesuite

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/notsonormal/chronicler-engine/internal/application/calls"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

var sentinels = []error{
	errtext.ErrNotFound,
	errtext.ErrInUse,
	errtext.ErrReadOnly,
	errtext.ErrKeyReserved,
	errtext.ErrDuplicateName,
	ports.ErrNotLastMessage,
	ports.ErrCannotDeleteOpening,
	errtext.ErrDraftUsed,
	ports.ErrInvalidDraftIndex,
	ports.ErrUnknownImage,
	ports.ErrMissingSettings,
	ports.ErrSchemaTooNew,
	ports.ErrDatabaseLocked,
	ports.ErrPersonaMismatch,
	errtext.ErrPresetModeNotAllowed,
	errtext.ErrInvalidInput,
}

func Rapid(t *testing.T, design storetest.Design) {
	t.Helper()
	t.Run("CardEdits", func(t *testing.T) { randomCardEdits(t, design) })
	t.Run("EditsUndone", func(t *testing.T) { randomEditsUndone(t, design) })
	t.Run("Differential", func(t *testing.T) {
		rapid.Check(t, func(rt *rapid.T) {
			if design.OpenSQLite == nil || design.OpenMemory == nil {
				rt.Fatal("design constructors must not be nil")
			}
			dir, err := os.MkdirTemp("", "storesuite-rapid-*")
			if err != nil {
				rt.Fatalf("mkdtemp: %v", err)
			}
			defer func() { _ = os.RemoveAll(dir) }()

			clock := storetest.NewClock(storetest.BaseTime())
			sqlC := storetest.NewCommits()
			memC := storetest.NewCommits()
			shipped := storetest.DefaultShipped()
			ctx := context.Background()

			sq, err := design.OpenSQLite(ctx, filepath.Join(dir, "diff.db"), ports.Options{
				Shipped: shipped, OnCommit: sqlC.Inc, Clock: clock.Now,
			})
			if err != nil {
				rt.Fatalf("OpenSQLite: %v", err)
			}
			defer func() { _ = sq.Close() }()

			mem, err := design.OpenMemory(ports.Options{
				Shipped: shipped, OnCommit: memC.Inc, Clock: clock.Now,
			})
			if err != nil {
				rt.Fatalf("OpenMemory: %v", err)
			}
			defer func() { _ = mem.Close() }()

			if gotS, gotM := sqlC.Reset(), memC.Reset(); gotS != 0 || gotM != 0 {
				rt.Fatalf("open commits sqlite=%d memory=%d, want 0/0", gotS, gotM)
			}

			d := &diffRunner{
				rt: rt, ctx: ctx, sq: sq, mem: mem, sqlC: sqlC, memC: memC, clock: clock,
				worlds:   []ident.WorldKey{"alpha", "beta", "gamma"},
				personas: []ident.PersonaKey{"hero-alpha", "traveler-free", "p-custom"},
				presets:  []ident.PresetID{"sys-default", "p-custom-sys"},
				imgs: []world.Image{
					storetest.MakeImage(world.ImagePNG, []byte("rapid-img-1")),
					storetest.MakeImage(world.ImageJPEG, []byte("rapid-img-2")),
				},
			}
			steps := rapid.IntRange(8, 22).Draw(rt, "steps")
			for i := range steps {
				d.step(i)
				if i%4 == 3 {
					d.assertFullParity(fmt.Sprintf("step-%d", i))
				}
			}
			d.assertFullParity("final")
		})
	})
}

type diffRunner struct {
	rt      *rapid.T
	ctx     context.Context
	sq, mem ports.Store
	sqlC    *storetest.Commits
	memC    *storetest.Commits
	clock   *storetest.Clock

	seq      int
	worlds   []ident.WorldKey
	personas []ident.PersonaKey
	presets  []ident.PresetID
	imgs     []world.Image
	games    []ident.GameID
	msgs     []ident.MessageID
	reqs     []ident.RequestID
	reqMsgs  []ident.MessageID
	drafts   []ident.DraftID
}

func (d *diffRunner) nextSeq() int {
	d.seq++
	return d.seq
}

func (d *diffRunner) step(idx int) {
	d.clock.Advance(time.Millisecond)
	op := rapid.IntRange(0, 20).Draw(d.rt, fmt.Sprintf("op-%d", idx))
	label := fmt.Sprintf("step %d op %d", idx, op)

	var errS, errM error
	switch op {
	case 0:
		wk := d.pickWorld(idx)
		name := fmt.Sprintf("World-%d", d.nextSeq())
		if rapid.Bool().Draw(d.rt, fmt.Sprintf("wnew-%d", idx)) {
			meta := world.WorldMeta{Key: wk, Name: name}
			errS = storetest.CreateWorld(d.ctx, d.sq, meta)
			errM = storetest.CreateWorld(d.ctx, d.mem, meta)
			break
		}
		refuse := rapid.IntRange(0, 3).Draw(d.rt, fmt.Sprintf("wref-%d", idx)) == 0
		edit := func(w *world.World) error {
			w.Name = name
			w.Triggers = append(w.Triggers, world.Trigger{Key: ident.TriggerKey(name)})
			w.Objectives = append(w.Objectives, world.Objective{Key: ident.ObjectiveKey(name), Direction: "Go on."})
			w.Lorebook.Entries = append(w.Lorebook.Entries, world.LoreEntry{Key: ident.LoreKey(name), Mode: world.LoadAlwaysOn})
			if refuse {
				return errtext.ErrInvalidInput
			}
			return nil
		}
		errS = d.sq.UpdateWorld(d.ctx, wk, storetest.OnWorld(edit))
		errM = d.mem.UpdateWorld(d.ctx, wk, storetest.OnWorld(edit))
	case 1:
		wk := d.pickWorld(idx)
		errS = d.sq.DeleteWorld(d.ctx, wk)
		errM = d.mem.DeleteWorld(d.ctx, wk)
	case 2:
		wk := d.pickWorld(idx)
		c := world.Character{WorldKey: wk, ID: "aria", CardSheet: world.CardSheet{Name: fmt.Sprintf("Aria-%d", d.nextSeq())}}
		errS = storetest.SaveCharacter(d.ctx, d.sq, c)
		errM = storetest.SaveCharacter(d.ctx, d.mem, c)
	case 3:
		pk := d.pickPersona(idx)
		p := world.Persona{Key: pk, CardSheet: world.CardSheet{Name: fmt.Sprintf("P-%d", d.nextSeq())}}
		if rapid.Bool().Draw(d.rt, fmt.Sprintf("pimg-%d", idx)) {
			p.ProfileImage = world.UploadedImagePrefix + d.imgs[0].Hash
		}
		errS = d.sq.SavePersona(d.ctx, p)
		errM = d.mem.SavePersona(d.ctx, p)
	case 4:
		if rapid.Bool().Draw(d.rt, fmt.Sprintf("pdel-%d", idx)) {
			pid := d.pickPreset(idx)
			errS = d.sq.DeletePreset(d.ctx, pid)
			errM = d.mem.DeletePreset(d.ctx, pid)
		} else {
			pr := preset.Preset{
				ID: "p-custom-sys", Name: fmt.Sprintf("CP-%d", d.nextSeq()), Type: preset.System,
				AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction},
			}
			errS = d.sq.SavePreset(d.ctx, pr)
			errM = d.mem.SavePreset(d.ctx, pr)
		}
	case 5:
		if rapid.Bool().Draw(d.rt, fmt.Sprintf("cdel-%d", idx)) {
			errS = d.sq.DeleteConnection(d.ctx, "conn-aux")
			errM = d.mem.DeleteConnection(d.ctx, "conn-aux")
		} else {
			s := storetest.DefaultSettings()
			s.Connections[0].Name = fmt.Sprintf("Main-%d", d.nextSeq())
			s.StopStoringPrompts = rapid.Bool().Draw(d.rt, fmt.Sprintf("stop-prompts-%d", idx))
			errS = d.sq.SaveSettings(d.ctx, s)
			errM = d.mem.SaveSettings(d.ctx, s)
		}
	case 6:
		n := d.nextSeq()
		ng := story.NewGame{
			WorldKey: d.pickWorld(idx), PersonaKey: d.pickPersona(idx),
			Name: fmt.Sprintf("g-%d", n), DisplayName: fmt.Sprintf("Game %d", n),
			Settings: storetest.SampleGameSettings(),
		}
		var gS, gM ident.GameID
		gS, errS = d.sq.CreateGame(d.ctx, ng)
		gM, errM = d.mem.CreateGame(d.ctx, ng)
		d.assertSameResult(label, errS, errM)
		if gS != gM {
			d.rt.Fatalf("%s: GameID sqlite=%d memory=%d", label, gS, gM)
		}
		if errS == nil {
			d.games = append(d.games, gS)
		}
		return
	case 7:
		text := fmt.Sprintf("t-%d", d.nextSeq())
		var idsS, idsM []ident.MessageID
		gid := d.pickGame(idx)
		errS = d.sq.Update(d.ctx, gid, func(tx ports.GameTx) error {
			var e error
			idsS, e = tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: text}})
			return e
		})
		errM = d.mem.Update(d.ctx, gid, func(tx ports.GameTx) error {
			var e error
			idsM, e = tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: text}})
			return e
		})
		if errS == nil && errM == nil && len(idsS) > 0 && reflect.DeepEqual(idsS, idsM) {
			d.recordMsg(idsS[0])
		}
		if errS == nil && errM == nil && !reflect.DeepEqual(idsS, idsM) {
			d.rt.Fatalf("%s: SaveText IDs sqlite=%v memory=%v", label, idsS, idsM)
		}
	case 8:
		msgID := d.pickMsg(idx)
		text := fmt.Sprintf("sw-%d", d.nextSeq())
		errS, errM = d.updatePair(idx, func(tx ports.GameTx) error {
			_, e := tx.AddSwipe(msgID, story.NewSwipe{Text: text})
			return e
		})
	case 9:
		msgID := d.pickMsg(idx)
		swIdx := rapid.IntRange(0, 2).Draw(d.rt, fmt.Sprintf("swi-%d", idx))
		errS, errM = d.updatePair(idx, func(tx ports.GameTx) error {
			return tx.SwitchSwipe(msgID, swIdx)
		})
	case 10:
		msgID := d.pickMsg(idx)
		text := fmt.Sprintf("edit-%d", d.nextSeq())
		errS, errM = d.updatePair(idx, func(tx ports.GameTx) error {
			if e := tx.EditMessage(msgID, text); e != nil {
				return e
			}
			return tx.SaveSwipeState(msgID, storetest.SampleSwipeState("yard"))
		})
	case 11:
		errS, errM = d.updatePair(idx, func(tx ports.GameTx) error {
			return tx.DeleteLast()
		})
	case 12:
		gid := d.pickGame(idx)
		msgID := d.pickMsg(idx)
		var rS, rM ident.RequestID
		var dS, dM ident.DraftID
		errS = d.sq.Update(d.ctx, gid, func(tx ports.GameTx) error {
			var e error
			rS, e = tx.AddChatRequest(msgID, "req")
			if e != nil {
				return e
			}
			dS, e = tx.StoreDraft(msgID, rS, "draft", nil)
			return e
		})
		errM = d.mem.Update(d.ctx, gid, func(tx ports.GameTx) error {
			var e error
			rM, e = tx.AddChatRequest(msgID, "req")
			if e != nil {
				return e
			}
			dM, e = tx.StoreDraft(msgID, rM, "draft", nil)
			return e
		})
		if errS == nil && errM == nil {
			if rS != rM || dS != dM {
				d.rt.Fatalf("%s: rewrite IDs sqlite=(%d,%d) memory=(%d,%d)", label, rS, dS, rM, dM)
			}
			d.reqs = append(d.reqs, rS)
			d.reqMsgs = append(d.reqMsgs, msgID)
			d.drafts = append(d.drafts, dS)
		}
	case 13:
		msgID, draftID := d.pickMsg(idx), d.pickDraft(idx)
		errS, errM = d.updatePair(idx, func(tx ports.GameTx) error {
			_, e := tx.UseDraft(msgID, draftID)
			return e
		})
	case 20:
		if len(d.reqs) == 0 {
			return
		}
		k := rapid.IntRange(0, len(d.reqs)-1).Draw(d.rt, fmt.Sprintf("req-%d", idx))
		msgID, reqID := d.reqMsgs[k], d.reqs[k]
		errS, errM = d.updatePair(idx, func(tx ports.GameTx) error {
			return tx.RemoveChatRequest(msgID, reqID)
		})
	case 14:
		msgID := d.pickMsg(idx)
		errS, errM = d.updatePair(idx, func(tx ports.GameTx) error {
			if _, e := tx.SaveMemoryEntries(msgID, 0, []story.NewMemoryEntry{{FirstMessageID: msgID, LastMessageID: msgID, WhatHappened: "mem"}}); e != nil {
				return e
			}
			if _, e := tx.SaveCardChanges(msgID, 0, []story.NewCardChange{{TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRole, NewText: "r"}}); e != nil {
				return e
			}
			if _, e := tx.SaveHistoryCuts(msgID, 0, []story.NewHistoryCutRecord{{FirstLeftMessageID: msgID, LastLeftMessageID: msgID, DroppedLoreIDs: []ident.LoreKey{"l"}}}); e != nil {
				return e
			}
			return tx.SavePlayerChanges(story.NewPlayerChange{TargetKind: story.CardPersona, Field: story.FieldSecrets, NewText: "s"})
		})
	case 15:
		n := d.nextSeq()
		errS, errM = d.updatePair(idx, func(tx ports.GameTx) error {
			if e := tx.SetFailure(&failure.Failure{Line: fmt.Sprintf("f-%d", n)}); e != nil {
				return e
			}
			if e := tx.SetDock(story.Dock{Offered: []string{"opt"}}); e != nil {
				return e
			}
			return tx.UpdateGameSettings(fmt.Sprintf("Disp %d", n), storetest.SampleGameSettings())
		})
	case 16:
		var gPtr *ident.GameID
		if len(d.games) > 0 && rapid.Bool().Draw(d.rt, fmt.Sprintf("llm-g-%d", idx)) {
			g := d.pickGame(idx)
			gPtr = &g
		}
		m := story.LLMMessage{
			GameID: gPtr, Role: failure.Narrator, Kind: story.CallNarration,
			DurationMS: rapid.Int64Range(0, 60000).Draw(d.rt, fmt.Sprintf("llm-dur-%d", idx)),
			RawRequest: []byte(`{"ok":true}`), RawResponse: []byte("raw-text"), ParsedText: "out",
		}
		_, errS = d.sq.RecordCall(d.ctx, m)
		_, errM = d.mem.RecordCall(d.ctx, m)
	case 17:
		if rapid.Bool().Draw(d.rt, fmt.Sprintf("purge-%d", idx)) {
			var nS, nM int
			nS, errS = d.sq.PurgeLLMPrompts(d.ctx, calls.SafeErrorText)
			nM, errM = d.mem.PurgeLLMPrompts(d.ctx, calls.SafeErrorText)
			d.assertSameResult(label, errS, errM)
			if nS != nM {
				d.rt.Fatalf("%s: purge count sqlite=%d memory=%d", label, nS, nM)
			}
			return
		}
		keep := rapid.IntRange(0, 2).Draw(d.rt, fmt.Sprintf("keep-%d", idx))
		var nS, nM int
		nS, errS = d.sq.PruneLLMMessages(d.ctx, keep)
		nM, errM = d.mem.PruneLLMMessages(d.ctx, keep)
		d.assertSameResult(label, errS, errM)
		if nS != nM {
			d.rt.Fatalf("%s: prune count sqlite=%d memory=%d", label, nS, nM)
		}
		return
	case 18:
		img := d.imgs[rapid.IntRange(0, len(d.imgs)-1).Draw(d.rt, fmt.Sprintf("img-%d", idx))]
		errS = storetest.PutImage(d.ctx, d.sq, img)
		errM = storetest.PutImage(d.ctx, d.mem, img)
	case 19:
		gid := d.pickGame(idx)
		if rapid.Bool().Draw(d.rt, fmt.Sprintf("reset-%d", idx)) {
			name := fmt.Sprintf("rst-%d", d.nextSeq())
			var gS, gM ident.GameID
			gS, errS = d.sq.ResetGame(d.ctx, gid, name)
			gM, errM = d.mem.ResetGame(d.ctx, gid, name)
			d.assertSameResult(label, errS, errM)
			if gS != gM {
				d.rt.Fatalf("%s: ResetGame ID sqlite=%d memory=%d", label, gS, gM)
			}
			if errS == nil {
				d.games = append(d.games, gS)
			}
			return
		}
		errS = d.sq.DeleteGame(d.ctx, gid)
		errM = d.mem.DeleteGame(d.ctx, gid)
	}
	d.assertSameResult(label, errS, errM)
}

func (d *diffRunner) updatePair(idx int, fn func(ports.GameTx) error) (error, error) {
	gid := d.pickGame(idx)
	errS := d.sq.Update(d.ctx, gid, fn)
	errM := d.mem.Update(d.ctx, gid, fn)
	return errS, errM
}

func (d *diffRunner) recordMsg(id ident.MessageID) {
	for _, existing := range d.msgs {
		if existing == id {
			return
		}
	}
	d.msgs = append(d.msgs, id)
}

func (d *diffRunner) assertSameResult(label string, errS, errM error) {
	cS, cM := d.sqlC.Reset(), d.memC.Reset()
	if (errS == nil) != (errM == nil) {
		d.rt.Fatalf("%s: error mismatch sqlite=%v memory=%v", label, errS, errM)
	}
	if errS != nil {
		for _, s := range sentinels {
			if errors.Is(errS, s) != errors.Is(errM, s) {
				d.rt.Fatalf("%s: sentinel %v mismatch sqlite=%v memory=%v", label, s, errS, errM)
			}
		}
		var rS, rM *ports.ReadError
		if errors.As(errS, &rS) != errors.As(errM, &rM) || (rS != nil && rM != nil && rS.Record != rM.Record) {
			d.rt.Fatalf("%s: ReadError mismatch sqlite=%v memory=%v", label, errS, errM)
		}
	}
	if cS != cM {
		d.rt.Fatalf("%s: OnCommit count sqlite=%d memory=%d", label, cS, cM)
	}
}

func (d *diffRunner) assertFullParity(label string) {
	wS, eS := d.sq.Worlds(d.ctx)
	wM, eM := d.mem.Worlds(d.ctx)
	d.assertEqualRead(label+".Worlds", wS, eS, wM, eM)
	if eS == nil {
		for _, w := range wS {
			cS, ecS := d.sq.Characters(d.ctx, w.Key)
			cM, ecM := d.mem.Characters(d.ctx, w.Key)
			d.assertEqualRead(fmt.Sprintf("%s.Characters(%s)", label, w.Key), cS, ecS, cM, ecM)
		}
	}

	pS, eS := d.sq.Personas(d.ctx)
	pM, eM := d.mem.Personas(d.ctx)
	d.assertEqualRead(label+".Personas", pS, eS, pM, eM)

	prS, eS := d.sq.Presets(d.ctx)
	prM, eM := d.mem.Presets(d.ctx)
	d.assertEqualRead(label+".Presets", prS, eS, prM, eM)

	stS, eS := d.sq.Settings(d.ctx)
	stM, eM := d.mem.Settings(d.ctx)
	d.assertEqualRead(label+".Settings", stS, eS, stM, eM)

	imS, eS := d.sq.ListImageHashes(d.ctx)
	imM, eM := d.mem.ListImageHashes(d.ctx)
	d.assertEqualRead(label+".ListImageHashes", imS, eS, imM, eM)

	type initialResult struct {
		id ident.GameID
		ok bool
	}
	inS, okS, eS := d.sq.InitialGame(d.ctx)
	inM, okM, eM := d.mem.InitialGame(d.ctx)
	d.assertEqualRead(label+".InitialGame", initialResult{inS, okS}, eS, initialResult{inM, okM}, eM)

	llmS, eS := d.sq.ListAllLLMMessages(d.ctx)
	llmM, eM := d.mem.ListAllLLMMessages(d.ctx)
	d.assertEqualRead(label+".ListAllLLMMessages", llmS, eS, llmM, eM)
	if eS == nil && len(llmS) > 0 {
		oneS, err1S := d.sq.LLMMessage(d.ctx, llmS[0].ID)
		oneM, err1M := d.mem.LLMMessage(d.ctx, llmS[0].ID)
		d.assertEqualRead(fmt.Sprintf("%s.LLMMessage(%d)", label, llmS[0].ID), oneS, err1S, oneM, err1M)
	}
	missS, errMS := d.sq.LLMMessage(d.ctx, 999999)
	missM, errMM := d.mem.LLMMessage(d.ctx, 999999)
	d.assertEqualRead(label+".LLMMessage(missing)", missS, errMS, missM, errMM)

	gS, eS := d.sq.ListSavedGames(d.ctx, nil, 1, 50)
	gM, eM := d.mem.ListSavedGames(d.ctx, nil, 1, 50)
	d.assertEqualRead(label+".ListSavedGames", gS, eS, gM, eM)

	nrS, eS := d.sq.NewestPerRole(d.ctx)
	nrM, eM := d.mem.NewestPerRole(d.ctx)
	d.assertEqualRead(label+".NewestPerRole", nrS, eS, nrM, eM)

	idsS, eS := d.sq.ListAllGameIDs(d.ctx)
	idsM, eM := d.mem.ListAllGameIDs(d.ctx)
	d.assertEqualRead(label+".ListAllGameIDs", idsS, eS, idsM, eM)
	perS, peS := d.sq.GamesPerWorld(d.ctx)
	perM, peM := d.mem.GamesPerWorld(d.ctx)
	d.assertEqualRead(label+".GamesPerWorld", perS, peS, perM, peM)
	if eS == nil {
		for _, id := range idsS {
			dockS, errDS := d.sq.Dock(d.ctx, id)
			dockM, errDM := d.mem.Dock(d.ctx, id)
			d.assertEqualRead(fmt.Sprintf("%s.Dock(%d)", label, id), dockS, errDS, dockM, errDM)

			rcS, errRS := d.sq.RewriteChats(d.ctx, id)
			rcM, errRM := d.mem.RewriteChats(d.ctx, id)
			d.assertEqualRead(fmt.Sprintf("%s.RewriteChats(%d)", label, id), rcS, errRS, rcM, errRM)

			recS, errS := d.sq.GameRecords(d.ctx, id)
			recM, errM := d.mem.GameRecords(d.ctx, id)
			d.assertEqualRead(fmt.Sprintf("%s.GameRecords(%d)", label, id), recS, errS, recM, errM)

			outS, errOS := d.sq.StoryOutline(d.ctx, id)
			outM, errOM := d.mem.StoryOutline(d.ctx, id)
			d.assertEqualRead(fmt.Sprintf("%s.StoryOutline(%d)", label, id), outS, errOS, outM, errOM)

			hcS, errHS := d.sq.HistoryCuts(d.ctx, id)
			hcM, errHM := d.mem.HistoryCuts(d.ctx, id)
			d.assertEqualRead(fmt.Sprintf("%s.HistoryCuts(%d)", label, id), hcS, errHS, hcM, errHM)
		}
	}
}

func (d *diffRunner) assertEqualRead(label string, vS any, eS error, vM any, eM error) {
	if (eS == nil) != (eM == nil) {
		d.rt.Fatalf("%s: error mismatch sqlite=%v memory=%v", label, eS, eM)
	}
	if eS == nil && !reflect.DeepEqual(vS, vM) {
		d.rt.Fatalf("%s: value mismatch\nsqlite: %#v\nmemory: %#v", label, vS, vM)
	}
}

func (d *diffRunner) pickWorld(idx int) ident.WorldKey {
	return d.worlds[rapid.IntRange(0, len(d.worlds)-1).Draw(d.rt, fmt.Sprintf("wk-%d", idx))]
}

func (d *diffRunner) pickPersona(idx int) ident.PersonaKey {
	return d.personas[rapid.IntRange(0, len(d.personas)-1).Draw(d.rt, fmt.Sprintf("pk-%d", idx))]
}

func (d *diffRunner) pickPreset(idx int) ident.PresetID {
	return d.presets[rapid.IntRange(0, len(d.presets)-1).Draw(d.rt, fmt.Sprintf("pr-%d", idx))]
}

func (d *diffRunner) pickGame(idx int) ident.GameID {
	if len(d.games) == 0 {
		return 999
	}
	return d.games[rapid.IntRange(0, len(d.games)-1).Draw(d.rt, fmt.Sprintf("gid-%d", idx))]
}

func (d *diffRunner) pickMsg(idx int) ident.MessageID {
	if len(d.msgs) == 0 {
		return 999
	}
	return d.msgs[rapid.IntRange(0, len(d.msgs)-1).Draw(d.rt, fmt.Sprintf("mid-%d", idx))]
}

func (d *diffRunner) pickDraft(idx int) ident.DraftID {
	if len(d.drafts) == 0 {
		return 999
	}
	return d.drafts[rapid.IntRange(0, len(d.drafts)-1).Draw(d.rt, fmt.Sprintf("did-%d", idx))]
}
