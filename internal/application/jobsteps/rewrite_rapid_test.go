package jobsteps_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"pgregory.net/rapid"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/jobs"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/jobsteps"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/gate"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
)

type draftRef struct {
	id   ident.DraftID
	used bool
}

type reqRef struct {
	shown  int
	drafts []draftRef
}

type cardRef struct {
	source ident.MessageID
	text   string
}

type memRef struct {
	first ident.MessageID
	last  ident.MessageID
	text  string
	pos   int
}

type rewriteEnv struct {
	*dockEnv
	usedEver   map[ident.DraftID]bool
	cardBySwip map[swipeKey][]cardRef // expected CardChange entries per (msgID, swipeIdx)
	memBySwip  map[swipeKey][]memRef  // expected MemoryEntry entries per (msgID, swipeIdx)
	chatModel  map[swipeKey][]reqRef
	seq        int
}

type swipeKey struct {
	msg   ident.MessageID
	swipe int
}

func newRewriteEnv(rt fataler) *rewriteEnv {
	shipped := memstore.DefaultShipped()
	shipped.Worlds[0].Scenarios[0].StartingRoomID = "yard"
	shipped.DefaultSettings.Connections = []settings.Connection{{
		ID: "conn-main", Name: "Main", Provider: settings.ProviderMock, Model: "mock-1",
		MaxContextTokens: 16384, MaxHistoryTokens: 8192,
	}}
	shipped.DefaultSettings.Slots = settings.ConnectionSlots{
		Narration: "conn-main", Impersonate: "conn-main", Quantifier: "conn-main", Options: "conn-main",
	}
	shipped.DefaultSettings.Agents = []settings.Agent{
		{Name: "quantifier", AgentType: "quantifier", Enabled: false},
		{Name: "options", AgentType: "options", Enabled: false},
	}
	clock := memstore.NewClock(memstore.BaseTime())
	st, err := memstore.Open(ports.Options{Shipped: shipped, Clock: clock.Now})
	if err != nil {
		rt.Fatal(err)
	}
	ctx := context.Background()
	gid, err := st.CreateGame(ctx, story.NewGame{
		WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "rw-g1", DisplayName: "RW G1",
		Settings: memstore.SampleGameSettings(),
	})
	if err != nil {
		rt.Fatal(err)
	}
	m := mock.New()
	b := jobsteps.New(st, func(settings.Connection) (ports.Model, error) { return m, nil }, clock, func(string) string { return "" }, nil)
	eng := jobs.New(jobspec.Deps{Store: b.Store(), Model: b.Model(), Clock: clock, StoryMemory: b.StoryMemory()})
	gameID := gid
	return &rewriteEnv{
		dockEnv: &dockEnv{
			store: st, model: m, eng: eng, gid: gid, gameID: gameID,
			ref: jobspec.GameRef{Kind: jobspec.NamesGame, Game: gameID},
		},
		usedEver:   map[ident.DraftID]bool{},
		cardBySwip: map[swipeKey][]cardRef{},
		memBySwip:  map[swipeKey][]memRef{},
		chatModel:  map[swipeKey][]reqRef{},
	}
}

func (e *rewriteEnv) nextLabel(prefix string) string {
	e.seq++
	return fmt.Sprintf("%s-%d", prefix, e.seq)
}

func (e *rewriteEnv) assertInvariants(rt fataler, step string) {
	ctx := context.Background()
	msgs, err := e.store.Story(ctx, e.gid)
	if err != nil {
		rt.Fatalf("%s: Story: %v", step, err)
	}
	validMsgs := make(map[ident.MessageID]story.Message, len(msgs))
	for _, m := range msgs {
		validMsgs[m.ID] = m
	}
	chats, err := e.store.RewriteChats(ctx, e.gid)
	if err != nil {
		rt.Fatalf("%s: RewriteChats: %v", step, err)
	}
	seenDrafts := map[ident.DraftID]bool{}
	for mid, chat := range chats {
		m, ok := validMsgs[mid]
		if !ok {
			rt.Fatalf("%s: RewriteChat exists for missing message %d", step, mid)
		}
		if chat.SwipeIndex != m.ActiveSwipeIndex {
			rt.Fatalf("%s: msg %d chat SwipeIndex=%d, want active %d", step, mid, chat.SwipeIndex, m.ActiveSwipeIndex)
		}
		wantReqs := e.chatModel[swipeKey{msg: mid, swipe: m.ActiveSwipeIndex}]
		if len(chat.Requests) != len(wantReqs) {
			rt.Fatalf("%s: msg %d requests = %d, want %d", step, mid, len(chat.Requests), len(wantReqs))
		}
		for ri, rq := range chat.Requests {
			if len(rq.Drafts) == 0 {
				if rq.ShownDraft != -1 {
					rt.Fatalf("%s: msg %d req %d empty drafts has ShownDraft=%d, want -1", step, mid, ri, rq.ShownDraft)
				}
			} else if rq.ShownDraft < 0 || rq.ShownDraft >= len(rq.Drafts) {
				rt.Fatalf("%s: msg %d req %d ShownDraft=%d out of bounds (len=%d)", step, mid, ri, rq.ShownDraft, len(rq.Drafts))
			}
			if rq.ShownDraft != wantReqs[ri].shown {
				rt.Fatalf("%s: msg %d req %d ShownDraft=%d, want %d", step, mid, ri, rq.ShownDraft, wantReqs[ri].shown)
			}
			if len(rq.Drafts) != len(wantReqs[ri].drafts) {
				rt.Fatalf("%s: msg %d req %d drafts=%d, want %d", step, mid, ri, len(rq.Drafts), len(wantReqs[ri].drafts))
			}
			for di, d := range rq.Drafts {
				if seenDrafts[d.ID] {
					rt.Fatalf("%s: duplicate draft ID %d", step, d.ID)
				}
				seenDrafts[d.ID] = true
				if e.usedEver[d.ID] && !d.Used {
					rt.Fatalf("%s: draft %d lost Used flag", step, d.ID)
				}
				if d.Used != wantReqs[ri].drafts[di].used {
					rt.Fatalf("%s: draft %d Used=%v, want %v", step, d.ID, d.Used, wantReqs[ri].drafts[di].used)
				}
			}
		}
	}
	for _, m := range msgs {
		sk := swipeKey{msg: m.ID, swipe: m.ActiveSwipeIndex}
		wantReqs := e.chatModel[sk]
		chat, ok := chats[m.ID]
		if len(wantReqs) > 0 && !ok {
			rt.Fatalf("%s: message %d swipe %d lost its RewriteChat", step, m.ID, m.ActiveSwipeIndex)
		}
		if len(wantReqs) == 0 && ok {
			rt.Fatalf("%s: message %d swipe %d has an unexpected RewriteChat %+v", step, m.ID, m.ActiveSwipeIndex, chat)
		}
	}
	for sk := range e.chatModel {
		if _, ok := validMsgs[sk.msg]; !ok {
			rt.Fatalf("%s: reference model kept deleted message %d", step, sk.msg)
		}
	}
	// Card changes active for the current story must match the union of active swipe entries in order.
	changes, err := e.store.CardChanges(ctx, e.gid)
	if err != nil {
		rt.Fatalf("%s: CardChanges: %v", step, err)
	}
	var wantCards []string
	for _, m := range msgs {
		for _, c := range e.cardBySwip[swipeKey{msg: m.ID, swipe: m.ActiveSwipeIndex}] {
			wantCards = append(wantCards, c.text)
		}
	}
	gotCards := make([]string, len(changes))
	for i, c := range changes {
		gotCards[i] = c.NewText
		if c.OwningMessageID != nil {
			m, ok := validMsgs[*c.OwningMessageID]
			if !ok {
				rt.Fatalf("%s: card change %d belongs to deleted message %d", step, c.ID, *c.OwningMessageID)
			}
			if c.OwningSwipeIndex != nil && *c.OwningSwipeIndex != m.ActiveSwipeIndex {
				rt.Fatalf("%s: card change %d swipe %d != active %d on msg %d", step, c.ID, *c.OwningSwipeIndex, m.ActiveSwipeIndex, m.ID)
			}
		}
	}
	if !slices.Equal(gotCards, wantCards) {
		rt.Fatalf("%s: active card changes = %v, want %v", step, gotCards, wantCards)
	}
	// Memory entries active for the current story must match the union of active swipe entries in order.
	mems, err := e.store.MemoryEntries(ctx, e.gid)
	if err != nil {
		rt.Fatalf("%s: MemoryEntries: %v", step, err)
	}
	var wantMems []string
	for _, m := range msgs {
		for _, me := range e.memBySwip[swipeKey{msg: m.ID, swipe: m.ActiveSwipeIndex}] {
			wantMems = append(wantMems, me.text)
		}
	}
	gotMems := make([]string, len(mems))
	for i, me := range mems {
		gotMems[i] = me.WhatHappened
	}
	if !slices.Equal(gotMems, wantMems) {
		rt.Fatalf("%s: active memory entries = %v, want %v", step, gotMems, wantMems)
	}
}

func (e *rewriteEnv) syncDraftIDs(rt fataler, sk swipeKey) {
	ctx := context.Background()
	chats, err := e.store.RewriteChats(ctx, e.gid)
	if err != nil {
		rt.Fatal(err)
	}
	chat := chats[sk.msg]
	reqs := e.chatModel[sk]
	if len(chat.Requests) != len(reqs) {
		rt.Fatalf("sync drafts: msg %d swipe %d requests=%d, want %d", sk.msg, sk.swipe, len(chat.Requests), len(reqs))
	}
	for ri := range chat.Requests {
		reqs[ri].shown = chat.Requests[ri].ShownDraft
		reqs[ri].drafts = make([]draftRef, len(chat.Requests[ri].Drafts))
		for di, d := range chat.Requests[ri].Drafts {
			reqs[ri].drafts[di] = draftRef{id: d.ID, used: d.Used}
		}
	}
	e.chatModel[sk] = reqs
}

func TestRapidRewriteDraftLifecycle(t *testing.T) {
	t.Parallel()
	gate.FullRapid(t)
	var totalSteps int
	rapid.Check(t, func(rt *rapid.T) {
		env := newRewriteEnv(rt)
		defer func() {
			env.eng.Close()
			_ = env.store.Close()
		}()
		ctx := context.Background()
		ops := []string{
			"action_typed", "seed_card_change", "seed_memory",
			"rewrite_ok", "rewrite_fail", "another_draft",
			"draft_show", "draft_use", "edit", "switch_swipe", "retry", "delete",
		}
		steps := rapid.IntRange(12, 24).Draw(rt, "steps")
		for range steps {
			op := rapid.SampledFrom(ops).Draw(rt, "op")
			msgs, err := env.store.Story(ctx, env.gid)
			if err != nil {
				rt.Fatal(err)
			}
			last := msgs[len(msgs)-1]
			lastID := last.ID
			sk := swipeKey{msg: last.ID, swipe: last.ActiveSwipeIndex}

			switch op {
			case "action_typed":
				env.model.Queue("narration", mock.Reply{Text: env.nextLabel("narr")})
				if r := env.eng.Send(ctx, env.ref, jobspec.Action{Kind: jobspec.Typed, Text: env.nextLabel("in")}); r.Refusal != nil {
					rt.Fatalf("action_typed refused: %+v", r.Refusal)
				}
				env.waitIdle(rt)
			case "seed_card_change":
				// Attach either an earlier-message card change or an own-message card change to the last swipe.
				srcID := last.ID
				if len(msgs) > 1 && rapid.Bool().Draw(rt, "earlierSource") {
					idx := rapid.IntRange(0, len(msgs)-2).Draw(rt, "srcIdx")
					srcID = msgs[idx].ID
				}
				label := env.nextLabel("cc")
				if err := env.store.Update(ctx, env.gid, func(tx ports.GameTx) error {
					_, err := tx.SaveCardChanges(last.ID, last.ActiveSwipeIndex, []story.NewCardChange{{
						Origin: story.OriginMemoryWriter, SourceMessageID: srcID,
						TargetKind: story.CardCharacter, TargetID: "aria", TargetName: "Aria",
						Field: story.FieldSecrets, NewText: label,
					}})
					return err
				}); err != nil {
					rt.Fatal(err)
				}
				sk := swipeKey{msg: last.ID, swipe: last.ActiveSwipeIndex}
				env.cardBySwip[sk] = append(env.cardBySwip[sk], cardRef{source: srcID, text: label})
			case "seed_memory":
				// Attach either an earlier-scene memory entry or an own-scene entry covering last.ID.
				firstID, endID := last.ID, last.ID
				if len(msgs) > 1 && rapid.Bool().Draw(rt, "earlierMem") {
					endIdx := rapid.IntRange(0, len(msgs)-2).Draw(rt, "memEndIdx")
					firstIdx := rapid.IntRange(0, endIdx).Draw(rt, "memFirstIdx")
					firstID, endID = msgs[firstIdx].ID, msgs[endIdx].ID
				} else if len(msgs) > 1 {
					firstIdx := rapid.IntRange(0, len(msgs)-1).Draw(rt, "memOwnStart")
					firstID = msgs[firstIdx].ID
				}
				label := env.nextLabel("mem")
				sk := swipeKey{msg: last.ID, swipe: last.ActiveSwipeIndex}
				// As the engine does, go on from the highest position: a used Draft copies some
				// entries of the Swipe, and they keep their positions.
				pos := 0
				if owned := env.memBySwip[sk]; len(owned) > 0 {
					pos = owned[len(owned)-1].pos + 1
				}
				if err := env.store.Update(ctx, env.gid, func(tx ports.GameTx) error {
					_, err := tx.SaveMemoryEntries(last.ID, last.ActiveSwipeIndex, []story.NewMemoryEntry{{
						FirstMessageID: firstID, LastMessageID: endID,
						StoryTime: "Day 1", Place: "Yard", TookPart: []string{"Hero", "Aria"},
						WhatHappened: label, Position: pos,
					}})
					return err
				}); err != nil {
					rt.Fatal(err)
				}
				env.memBySwip[sk] = append(env.memBySwip[sk], memRef{first: firstID, last: endID, text: label, pos: pos})
			case "rewrite_ok":
				env.model.Queue("narration", mock.Reply{Text: env.nextLabel("draft")})
				if r := env.eng.Rewrite(ctx, env.ref, lastID, env.nextLabel("req")); r.Refusal != nil {
					rt.Fatalf("rewrite_ok refused: %+v", r.Refusal)
				}
				env.waitIdle(rt)
				env.chatModel[sk] = append(env.chatModel[sk], reqRef{shown: 0})
				env.syncDraftIDs(rt, sk)
			case "rewrite_fail":
				env.model.Queue("narration", mock.Reply{Err: errors.New("draft fail")})
				if r := env.eng.Rewrite(ctx, env.ref, lastID, env.nextLabel("req")); r.Refusal != nil {
					rt.Fatalf("rewrite_fail refused: %+v", r.Refusal)
				}
				env.waitIdle(rt)
				env.chatModel[sk] = append(env.chatModel[sk], reqRef{shown: -1})
				env.syncDraftIDs(rt, sk)
			case "another_draft":
				if len(env.chatModel[sk]) == 0 {
					continue
				}
				env.model.Queue("narration", mock.Reply{Text: env.nextLabel("draft")})
				if r := env.eng.AnotherDraft(ctx, env.ref, lastID); r.Refusal != nil {
					rt.Fatalf("another_draft refused: %+v", r.Refusal)
				}
				env.waitIdle(rt)
				env.syncDraftIDs(rt, sk)
			case "draft_show":
				reqs := env.chatModel[sk]
				if len(reqs) == 0 {
					continue
				}
				ri := rapid.IntRange(0, len(reqs)-1).Draw(rt, "reqIdx")
				if len(reqs[ri].drafts) == 0 {
					continue
				}
				di := rapid.IntRange(0, len(reqs[ri].drafts)-1).Draw(rt, "draftIdx")
				did := reqs[ri].drafts[di].id
				r := env.eng.DraftShow(ctx, env.ref, lastID, did)
				if ri != len(reqs)-1 {
					if r.Refusal == nil || r.Refusal.Status != 400 || r.Refusal.Lines[0] != jobspec.DraftOldRequest {
						rt.Fatalf("draft_show earlier request = %+v, want 400 %q", r.Refusal, jobspec.DraftOldRequest)
					}
					continue
				}
				if r.Refusal != nil {
					rt.Fatalf("draft_show refused: %+v", r.Refusal)
				}
				reqs[ri].shown = di
				env.chatModel[sk] = reqs
			case "draft_use":
				reqs := env.chatModel[sk]
				var all [][2]int
				for ri, rq := range reqs {
					for di := range rq.drafts {
						all = append(all, [2]int{ri, di})
					}
				}
				if len(all) == 0 {
					continue
				}
				pick := all[rapid.IntRange(0, len(all)-1).Draw(rt, "useIdx")]
				d := reqs[pick[0]].drafts[pick[1]]
				r := env.eng.DraftUse(ctx, env.ref, lastID, d.id)
				if d.used {
					if r.Refusal == nil || r.Refusal.Status != 400 || r.Refusal.Lines[0] != jobspec.DraftAlreadySwipe {
						rt.Fatalf("reuse draft = %+v, want 400 %q", r.Refusal, jobspec.DraftAlreadySwipe)
					}
					continue
				}
				if r.Refusal != nil {
					rt.Fatalf("draft_use refused: %+v", r.Refusal)
				}
				env.waitIdle(rt)
				sk := swipeKey{msg: last.ID, swipe: last.ActiveSwipeIndex}
				srcMems := env.memBySwip[sk]
				hasMemOnSwipe := len(srcMems) > 0
				var keptMems []memRef
				for _, me := range srcMems {
					if me.first > last.ID || last.ID > me.last {
						keptMems = append(keptMems, me)
					}
				}
				var keptCards []cardRef
				for _, c := range env.cardBySwip[sk] {
					if c.source >= last.ID {
						continue
					}
					if hasMemOnSwipe {
						inKept := false
						for _, me := range keptMems {
							if me.last < last.ID && me.first <= c.source && c.source <= me.last {
								inKept = true
								break
							}
						}
						if !inKept {
							continue
						}
					}
					keptCards = append(keptCards, c)
				}
				reqs[pick[0]].drafts[pick[1]].used = true
				env.chatModel[sk] = reqs
				env.usedEver[d.id] = true
				newSK := swipeKey{msg: last.ID, swipe: len(last.Swipes)}
				env.memBySwip[newSK] = keptMems
				env.cardBySwip[newSK] = keptCards
			case "edit":
				if r := env.eng.Edit(ctx, env.ref, lastID, env.nextLabel("edited")); r.Refusal != nil {
					rt.Fatalf("edit refused: %+v", r.Refusal)
				}
			case "switch_swipe":
				if len(last.Swipes) < 2 {
					continue
				}
				target := rapid.IntRange(1, len(last.Swipes)).Draw(rt, "swipe")
				if r := env.eng.SwitchSwipe(ctx, env.ref, lastID, target); r.Refusal != nil {
					rt.Fatalf("switch_swipe refused: %+v", r.Refusal)
				}
			case "retry":
				if last.Kind == story.MessageTypedInput {
					continue
				}
				env.model.Queue("narration", mock.Reply{Text: env.nextLabel("retry")})
				if r := env.eng.Retry(ctx, env.ref, lastID); r.Refusal != nil {
					rt.Fatalf("retry refused: %+v", r.Refusal)
				}
				env.waitIdle(rt)
			case "delete":
				if len(msgs) < 2 {
					continue
				}
				if r := env.eng.Delete(ctx, env.ref, lastID); r.Refusal != nil {
					rt.Fatalf("delete refused: %+v", r.Refusal)
				}
				for k := range env.chatModel {
					if k.msg == last.ID {
						delete(env.chatModel, k)
					}
				}
				for k := range env.cardBySwip {
					if k.msg == last.ID {
						delete(env.cardBySwip, k)
					}
				}
				for k := range env.memBySwip {
					if k.msg == last.ID {
						delete(env.memBySwip, k)
					}
				}
			}
			totalSteps++
			env.assertInvariants(rt, op)
		}
	})
	if totalSteps == 0 {
		t.Fatal("rapid rewrite lifecycle ran 0 steps")
	}
}
