package storesuite

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func storyGroup() group {
	return group{
		Name: "story",
		Scenarios: []scenario{
			{Name: "save_text_swipe_event_and_dock", Run: testSaveTextSwipeEvent},
			{Name: "edit_reading_room_switch_delete_and_settings", Run: testStoryEditsAndDelete},
			{Name: "rewrite_chats_and_use_draft", Run: testRewriteAndUseDraft},
			{Name: "rewrite_chat_per_swipe_and_remove", Run: testRewriteChatPerSwipeAndRemove},
			{Name: "only_the_start_of_a_game_is_authored", Run: testAuthoredSwipes},
			{Name: "start_premise_edit_switch_and_draft", Run: testStartPremiseStorage},
			{Name: "story_window_and_outline_parity", Run: testStoryWindowAndOutline},
		},
	}
}

func testSaveTextSwipeEvent(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, b storetest.Backend) {
		gid, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-story", DisplayName: "Story", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame", err)

		storetest.WantOK(t, "seed dock", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.SetDock(story.Dock{Offered: []string{"opt1"}, Failure: &failure.Failure{Line: "err"}})
		}))
		storetest.WantErr(t, "SaveText empty", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.SaveText()
			return e
		}), errtext.ErrInvalidInput)
		storetest.WantErr(t, "SaveText batch invalid kind atomic", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.SaveText(
				story.NewMessage{Kind: story.MessageTypedInput, Swipe: story.NewSwipe{Text: "ok"}},
				story.NewMessage{Kind: "bad", Swipe: story.NewSwipe{Text: "bad"}},
			)
			return e
		}), errtext.ErrInvalidInput)
		msgs, err := env.Store.Story(ctx, gid)
		storetest.WantOK(t, "Story", err)
		if len(msgs) != 1 {
			t.Fatalf("failed batch inserted rows: %d", len(msgs))
		}

		var typedID ident.MessageID
		env.Clock.Advance(time.Second)
		storetest.WantOK(t, "SaveText typed", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			ids, e := tx.SaveText(story.NewMessage{Kind: story.MessageTypedInput, Swipe: story.NewSwipe{Text: "look"}})
			if e != nil {
				return e
			}
			typedID = ids[0]
			return nil
		}))
		dock, err := env.Store.Dock(ctx, gid)
		storetest.WantOK(t, "Dock after typed SaveText", err)
		if len(dock.Offered) != 1 || dock.Failure == nil {
			t.Fatalf("typed SaveText cleared dock: %+v", dock)
		}

		storetest.WantErr(t, "AddSwipe non-last", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.AddSwipe(msgs[0].ID, story.NewSwipe{Text: "alt"})
			return e
		}), ports.ErrNotLastMessage)
		storetest.WantErr(t, "AddSwipe missing", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.AddSwipe(99999, story.NewSwipe{Text: "alt"})
			return e
		}), errtext.ErrNotFound)

		storetest.WantOK(t, "AddSwipe typed", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			idx, e := tx.AddSwipe(typedID, story.NewSwipe{Text: "examine"})
			if e != nil {
				return e
			}
			if idx != 1 {
				return fmt.Errorf("swipe idx = %d, want 1", idx)
			}
			return nil
		}))
		dock, err = env.Store.Dock(ctx, gid)
		storetest.WantOK(t, "Dock after typed AddSwipe", err)
		if len(dock.Offered) != 1 {
			t.Fatalf("typed AddSwipe cleared dock: %+v", dock)
		}

		var narrID ident.MessageID
		storetest.WantOK(t, "SaveText narration", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			ids, e := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "wind blows"}})
			if e != nil {
				return e
			}
			narrID = ids[0]
			return nil
		}))
		dock, err = env.Store.Dock(ctx, gid)
		storetest.WantOK(t, "Dock after narration SaveText", err)
		if len(dock.Offered) != 0 || dock.Failure != nil {
			t.Fatalf("narration SaveText did not empty dock: %+v", dock)
		}

		storetest.WantOK(t, "re-seed dock", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.SetDock(story.Dock{Offered: []string{"opt"}, Failure: &failure.Failure{Line: "f"}})
		}))
		storetest.WantOK(t, "AddSwipe narration", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.AddSwipe(narrID, story.NewSwipe{Text: "rain falls"})
			return e
		}))
		dock, err = env.Store.Dock(ctx, gid)
		storetest.WantOK(t, "Dock after narration AddSwipe", err)
		if len(dock.Offered) != 0 || dock.Failure != nil {
			t.Fatalf("narration AddSwipe did not empty dock: %+v", dock)
		}

		storetest.WantOK(t, "re-seed dock 2", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.SetDock(story.Dock{Offered: []string{"opt"}, Failure: &failure.Failure{Line: "f"}})
		}))
		storetest.WantErr(t, "AddEvent non-event kind", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.AddEvent(story.NewMessage{Kind: story.MessageNarration})
			return e
		}), errtext.ErrInvalidInput)
		var evID ident.MessageID
		wantHeld := []world.LoadedEntryKey{world.LoreEntryKey("bell_lore"), world.CharacterEntryKey("aria")}
		evState := storetest.SampleSwipeState("yard")
		evState.EventRecord = &story.EventRecord{TriggerKey: "trig-pending", Repeat: true, Name: "Pending", Direction: "Wait."}
		evState.HeldByRepeatingTriggers = wantHeld
		storetest.WantOK(t, "AddEvent default kind", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			var e error
			evID, e = tx.AddEvent(story.NewMessage{Swipe: story.NewSwipe{
				Text:        "Bell tolls.",
				EventRecord: &story.EventRecord{TriggerKey: "trig-bell", Repeat: true, Name: "Bell", Direction: "Ring."},
				State:       evState,
			}})
			return e
		}))
		if b.SQLite {
			env.Reopen(ctx, t)
		}
		dock, err = env.Store.Dock(ctx, gid)
		storetest.WantOK(t, "Dock after AddEvent", err)
		if len(dock.Offered) != 0 || dock.Failure != nil {
			t.Fatalf("AddEvent did not empty dock: %+v", dock)
		}
		msgs, err = env.Store.Story(ctx, gid)
		storetest.WantOK(t, "Story after AddEvent", err)
		if msgs[0].Swipes[0].State.HeldByRepeatingTriggers != nil {
			t.Fatalf("empty HeldByRepeatingTriggers = %#v, want nil", msgs[0].Swipes[0].State.HeldByRepeatingTriggers)
		}
		last := msgs[len(msgs)-1]
		sw := last.Swipes[0]
		if last.ID != evID || last.Kind != story.MessageEventNarration ||
			sw.EventRecord == nil || !sw.EventRecord.Repeat ||
			sw.State.EventRecord == nil || sw.State.EventRecord.TriggerKey != "trig-pending" || !sw.State.EventRecord.Repeat ||
			!slices.Equal(sw.State.HeldByRepeatingTriggers, wantHeld) {
			t.Fatalf("event message = %+v", last)
		}
	})
}

func testStoryEditsAndDelete(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, _ storetest.Backend) {
		gid, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-edit", DisplayName: "Edit", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame", err)

		storetest.WantErr(t, "DeleteLast opening", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.DeleteLast()
		}), ports.ErrCannotDeleteOpening)

		var msg2 ident.MessageID
		storetest.WantOK(t, "append msg2", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			ids, e := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "v0", State: storetest.SampleSwipeState("yard")}})
			if e != nil {
				return e
			}
			msg2 = ids[0]
			_, e = tx.AddSwipe(msg2, story.NewSwipe{Text: "v1", State: storetest.SampleSwipeState("yard")})
			return e
		}))

		saved := storetest.SampleSwipeState("loft")
		saved.PlayerChosenRoom = true
		saved.AddedRooms = map[ident.RoomID]story.AddedRoom{"loft": {ID: "loft", Name: "Loft", Description: "Drafty.", RegionID: "attic", Joins: "hall", Direction: "up"}}
		storetest.WantOK(t, "EditMessage & SaveSwipeState", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			if e := tx.EditMessage(msg2, "v1-edited"); e != nil {
				return e
			}
			return tx.SaveSwipeState(msg2, saved)
		}))

		msgs, err := env.Store.Story(ctx, gid)
		storetest.WantOK(t, "Story after Edit/SaveSwipeState", err)
		last := msgs[1]
		if last.Swipes[1].Text != "v1-edited" || !reflect.DeepEqual(last.Swipes[1].State, saved) {
			t.Fatalf("after Edit/SaveSwipeState: %+v", last.Swipes[1])
		}

		gBefore, err := env.Store.Game(ctx, gid)
		storetest.WantOK(t, "Game before SetFailure", err)
		env.Clock.Advance(time.Minute)
		storetest.WantOK(t, "SetFailure & SetDock", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			if e := tx.SetFailure(&failure.Failure{Line: "boom", Raw: "raw"}); e != nil {
				return e
			}
			return tx.SetDock(story.Dock{Offered: []string{"opt"}, Failure: &failure.Failure{Line: "df"}})
		}))
		gAfter, err := env.Store.Game(ctx, gid)
		storetest.WantOK(t, "Game after SetFailure", err)
		if !gAfter.UpdatedAt.Equal(gBefore.UpdatedAt) {
			t.Fatalf("SetFailure/SetDock bumped UpdatedAt: %v -> %v", gBefore.UpdatedAt, gAfter.UpdatedAt)
		}

		storetest.WantErr(t, "SwitchSwipe out of range", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.SwitchSwipe(msg2, 2)
		}), errtext.ErrInvalidInput)
		storetest.WantOK(t, "SwitchSwipe same idx", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.SwitchSwipe(msg2, 1)
		}))
		gSw, err := env.Store.Game(ctx, gid)
		storetest.WantOK(t, "Game after SwitchSwipe", err)
		dock, err := env.Store.Dock(ctx, gid)
		storetest.WantOK(t, "Dock after SwitchSwipe", err)
		if gSw.Failure != nil || len(dock.Offered) != 0 || dock.Failure != nil || !gSw.UpdatedAt.After(gBefore.UpdatedAt) {
			t.Fatalf("SwitchSwipe same idx did not clear/bump: game=%+v dock=%+v", gSw, dock)
		}

		storetest.WantErr(t, "UpdateGameSettings blank", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.UpdateGameSettings("  ", storetest.SampleGameSettings())
		}), errtext.ErrInvalidInput)
		env.Clock.Advance(time.Minute)
		updatedSettings := storetest.SampleGameSettings()
		updatedSettings.AllowRoomChange = true
		updatedSettings.Nudges = story.NudgesInstant
		updatedSettings.Events = story.EventsManual
		storetest.WantOK(t, "UpdateGameSettings", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.UpdateGameSettings("  New Display  ", updatedSettings)
		}))
		gSet, err := env.Store.Game(ctx, gid)
		storetest.WantOK(t, "Game after UpdateGameSettings", err)
		if gSet.DisplayName != "New Display" || !gSet.Settings.AllowRoomChange || gSet.Settings.Nudges != story.NudgesInstant || gSet.Settings.Events != story.EventsManual || !gSet.UpdatedAt.After(gSw.UpdatedAt) {
			t.Fatalf("UpdateGameSettings = %+v", gSet)
		}

		storetest.WantOK(t, "attach children & DeleteLast", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			if _, e := tx.AddChatRequest(msg2, "rewrite me"); e != nil {
				return e
			}
			if _, e := tx.SaveMemoryEntries(msg2, 1, []story.NewMemoryEntry{{FirstMessageID: msg2, LastMessageID: msg2, WhatHappened: "m"}}); e != nil {
				return e
			}
			if _, e := tx.SaveCardChanges(msg2, 1, []story.NewCardChange{{SourceMessageID: msg2, TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRole, NewText: "x"}}); e != nil {
				return e
			}
			if e := tx.SetFailure(&failure.Failure{Line: "f"}); e != nil {
				return e
			}
			return tx.SetDock(story.Dock{Offered: []string{"o"}})
		}))
		storetest.WantOK(t, "DeleteLast", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.DeleteLast()
		}))
		msgs, err = env.Store.Story(ctx, gid)
		storetest.WantOK(t, "Story after DeleteLast", err)
		chats, err := env.Store.RewriteChats(ctx, gid)
		storetest.WantOK(t, "RewriteChats after DeleteLast", err)
		mems, err := env.Store.MemoryEntries(ctx, gid)
		storetest.WantOK(t, "MemoryEntries after DeleteLast", err)
		ccs, err := env.Store.CardChanges(ctx, gid)
		storetest.WantOK(t, "CardChanges after DeleteLast", err)
		dock, err = env.Store.Dock(ctx, gid)
		storetest.WantOK(t, "Dock after DeleteLast", err)
		gDel, err := env.Store.Game(ctx, gid)
		storetest.WantOK(t, "Game after DeleteLast", err)
		if len(msgs) != 1 || len(chats) != 0 || len(mems) != 0 || len(ccs) != 0 || len(dock.Offered) != 0 || gDel.Failure != nil {
			t.Fatalf("DeleteLast cascade incomplete: story=%d chats=%d mems=%d ccs=%d dock=%+v fail=%+v",
				len(msgs), len(chats), len(mems), len(ccs), dock, gDel.Failure)
		}
	})
}

func testRewriteChatPerSwipeAndRemove(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, b storetest.Backend) {
		gid, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-chat-swipe", DisplayName: "Chat Swipe", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame", err)
		msgs, err := env.Store.Story(ctx, gid)
		storetest.WantOK(t, "Story", err)
		msgID := msgs[0].ID
		swipeA := len(msgs[0].Swipes)

		var reqA, reqB0, reqB1, reqB2 ident.RequestID
		var draftA, draftB0 ident.DraftID
		storetest.WantOK(t, "add second swipe", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.AddSwipe(msgID, story.NewSwipe{Text: "Second opening.", State: storetest.SampleSwipeState("yard")})
			return e
		}))
		storetest.WantOK(t, "chat on swipe 1", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			var e error
			reqA, e = tx.AddChatRequest(msgID, "on-swipe-1")
			if e != nil {
				return e
			}
			draftA, e = tx.StoreDraft(msgID, reqA, "draft-a", nil)
			return e
		}))
		storetest.WantOK(t, "switch to swipe 0", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.SwitchSwipe(msgID, 0)
		}))
		storetest.WantOK(t, "chat on swipe 0", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			var e error
			if reqB0, e = tx.AddChatRequest(msgID, "on-swipe-0"); e != nil {
				return e
			}
			if draftB0, e = tx.StoreDraft(msgID, reqB0, "draft-b0", nil); e != nil {
				return e
			}
			if reqB1, e = tx.AddChatRequest(msgID, "later"); e != nil {
				return e
			}
			if _, e = tx.StoreDraft(msgID, reqB1, "draft-b1", nil); e != nil {
				return e
			}
			reqB2, e = tx.AddChatRequest(msgID, "last")
			return e
		}))

		activeChat := func(label string) story.RewriteChat {
			t.Helper()
			chats, err := env.Store.RewriteChats(ctx, gid)
			storetest.WantOK(t, label, err)
			chat, ok := chats[msgID]
			if !ok {
				t.Fatalf("%s: no active chat in %+v", label, chats)
			}
			return chat
		}
		chats, err := env.Store.RewriteChats(ctx, gid)
		storetest.WantOK(t, "RewriteChats swipe 0", err)
		if c := chats[msgID]; len(c.Requests) != 3 || c.Requests[0].Text != "on-swipe-0" || c.Requests[2].ID != reqB2 {
			t.Fatalf("swipe 0 chat = %+v", c)
		}
		storetest.WantOK(t, "switch to swipe A", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.SwitchSwipe(msgID, swipeA)
		}))
		if c := activeChat("swipe A"); len(c.Requests) != 1 || c.Requests[0].ID != reqA || len(c.Requests[0].Drafts) != 1 || c.Requests[0].Drafts[0].ID != draftA {
			t.Fatalf("swipe 1 chat = %+v", c)
		}
		storetest.WantErr(t, "StoreDraft with request of another swipe", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.StoreDraft(msgID, reqB0, "wrong", nil)
			return e
		}), errtext.ErrNotFound)
		storetest.WantErr(t, "ShowDraft with request of another swipe", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.ShowDraft(msgID, reqB0, 0)
		}), errtext.ErrNotFound)
		storetest.WantErr(t, "UseDraft with draft of another swipe", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.UseDraft(msgID, draftB0)
			return e
		}), errtext.ErrNotFound)
		storetest.WantErr(t, "RemoveChatRequest of another swipe", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.RemoveChatRequest(msgID, reqB0)
		}), errtext.ErrNotFound)

		storetest.WantOK(t, "switch to swipe 0", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.SwitchSwipe(msgID, 0)
		}))
		storetest.WantErr(t, "RemoveChatRequest unknown", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.RemoveChatRequest(msgID, 999999)
		}), errtext.ErrNotFound)
		storetest.WantOK(t, "remove middle request and later", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.RemoveChatRequest(msgID, reqB1)
		}))
		if c := activeChat("after remove middle"); len(c.Requests) != 1 || c.Requests[0].ID != reqB0 || len(c.Requests[0].Drafts) != 1 || c.Requests[0].Drafts[0].ID != draftB0 {
			t.Fatalf("chat after removing middle = %+v", c)
		}
		storetest.WantOK(t, "remove first request clears chat", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.RemoveChatRequest(msgID, reqB0)
		}))
		chats, err = env.Store.RewriteChats(ctx, gid)
		storetest.WantOK(t, "RewriteChats after clear", err)
		if _, ok := chats[msgID]; ok {
			t.Fatalf("chat not empty after removing first request: %+v", chats[msgID])
		}
		if b.SQLite {
			env.Reopen(ctx, t)
		}
		storetest.WantOK(t, "switch to swipe A after reopen", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.SwitchSwipe(msgID, swipeA)
		}))
		if c := activeChat("swipe A after reopen"); len(c.Requests) != 1 || c.Requests[0].ID != reqA {
			t.Fatalf("swipe A chat after reopen = %+v", c)
		}

		var delMsg ident.MessageID
		storetest.WantOK(t, "save message for delete", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			ids, e := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "Delete me."}})
			if e == nil {
				delMsg = ids[0]
			}
			return e
		}))
		storetest.WantOK(t, "chats on two swipes of last message", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			if _, e := tx.AddChatRequest(delMsg, "zero"); e != nil {
				return e
			}
			if _, e := tx.AddSwipe(delMsg, story.NewSwipe{Text: "Second."}); e != nil {
				return e
			}
			_, e := tx.AddChatRequest(delMsg, "one")
			return e
		}))
		storetest.WantOK(t, "DeleteLast", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.DeleteLast()
		}))
		if b.SQLite {
			env.Reopen(ctx, t)
		}
		if msgsAfter, err := env.Store.Story(ctx, gid); err != nil || len(msgsAfter) != 1 {
			t.Fatalf("Story after DeleteLast = %+v, %v", msgsAfter, err)
		}
		chats, err = env.Store.RewriteChats(ctx, gid)
		storetest.WantOK(t, "RewriteChats after delete last message", err)
		if _, ok := chats[delMsg]; ok {
			t.Fatalf("deleted Message kept a chat: %+v", chats)
		}
	})
}

func testAuthoredSwipes(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, b storetest.Backend) {
		gid, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-auth", DisplayName: "Auth", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame", err)
		opening, err := env.Store.Story(ctx, gid)
		storetest.WantOK(t, "Story", err)
		scenarios := len(opening[0].Swipes)
		storetest.WantOK(t, "add to the opening", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			msg := opening[0].ID
			if e := tx.EditMessage(msg, "Edited by the player."); e != nil {
				return e
			}
			req, e := tx.AddChatRequest(msg, "shorter")
			if e != nil {
				return e
			}
			draft, e := tx.StoreDraft(msg, req, "Draft", nil)
			if e != nil {
				return e
			}
			if _, e = tx.UseDraft(msg, draft); e != nil {
				return e
			}
			_, e = tx.AddSwipe(msg, story.NewSwipe{Text: "Retry", State: storetest.SampleSwipeState("yard")})
			return e
		}))
		if b.SQLite {
			env.Reopen(ctx, t)
		}
		after, err := env.Store.Story(ctx, gid)
		storetest.WantOK(t, "Story", err)
		if len(after[0].Swipes) != scenarios+2 {
			t.Fatalf("%d Swipes, want %d", len(after[0].Swipes), scenarios+2)
		}
		for _, sw := range after[0].Swipes {
			if want := sw.Index < scenarios; sw.Authored != want {
				t.Errorf("Swipe %d %q: authored = %v, want %v", sw.Index, sw.Text, sw.Authored, want)
			}
		}
	})
}

func testRewriteAndUseDraft(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, b storetest.Backend) {
		gid, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-rw", DisplayName: "RW", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame", err)

		var msg1, msg2 ident.MessageID
		var req1, req2 ident.RequestID
		var draft1, draft2 ident.DraftID
		var earlyCCAt time.Time
		storetest.WantOK(t, "setup messages", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			st, e := tx.Story()
			if e != nil {
				return e
			}
			msg1 = st[0].ID
			baseState := storetest.SampleSwipeState("yard")
			baseState.EventRecord = &story.EventRecord{TriggerKey: "t-state", Repeat: true, Name: "SE", Direction: "SD"}
			baseState.HeldByRepeatingTriggers = []world.LoadedEntryKey{world.LoreEntryKey("bell_lore"), world.CharacterEntryKey("aria")}
			ids, e := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{
				Text:                 "Original.",
				EventRecord:          &story.EventRecord{TriggerKey: "t1", Repeat: true, Name: "E", Direction: "D"},
				GuideDirection:       "guide-dir",
				ImpersonateDirection: "imp-dir",
				State:                baseState,
			}})
			if e != nil {
				return e
			}
			msg2 = ids[0]
			if _, e = tx.SaveMemoryEntries(msg2, 0, []story.NewMemoryEntry{
				{FirstMessageID: msg1, LastMessageID: msg1, WhatHappened: "before", Position: 0},
				{FirstMessageID: msg1, LastMessageID: msg2, WhatHappened: "covers-msg2", Position: 1},
				{FirstMessageID: 99999, LastMessageID: 99999, WhatHappened: "missing-anchors", Position: 2},
			}); e != nil {
				return e
			}
			if _, e = tx.SaveHistoryCuts(msg2, 0, []story.NewHistoryCutRecord{
				{FirstLeftMessageID: msg1, LastLeftMessageID: msg1, DroppedLoreIDs: []ident.LoreKey{"kept-lore"}},
				{FirstLeftMessageID: msg1, LastLeftMessageID: msg2, DroppedLoreIDs: []ident.LoreKey{"dropped-lore"}},
			}); e != nil {
				return e
			}
			earlyCCAt = env.Clock.Now()
			ccIDs, e := tx.SaveCardChanges(msg2, 0, []story.NewCardChange{
				{SourceMessageID: msg1, TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRole, NewText: "ally"},
				{SourceMessageID: msg2, TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldSecrets, NewText: "drop"},
			})
			if e != nil {
				return e
			}
			if e = tx.SetCardChangeUndone(ccIDs[0], true); e != nil {
				return e
			}
			return tx.SetDock(story.Dock{Offered: []string{"opt"}})
		}))

		gBeforeRW, err := env.Store.Game(ctx, gid)
		storetest.WantOK(t, "Game before rewrite requests", err)
		env.Clock.Advance(time.Minute)
		storetest.WantOK(t, "rewrite requests", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			var e error
			req1, e = tx.AddChatRequest(msg2, "make it tense")
			if e != nil {
				return e
			}
			draft1, e = tx.StoreDraft(msg2, req1, "Draft 1", nil)
			if e != nil {
				return e
			}
			req2, e = tx.AddChatRequest(msg2, "more rain")
			if e != nil {
				return e
			}
			draft2, e = tx.StoreDraft(msg2, req2, "Draft 2", nil)
			if e != nil {
				return e
			}
			_, e = tx.StoreDraft(msg2, req2, "Draft 3", nil)
			return e
		}))
		gAfterRW, err := env.Store.Game(ctx, gid)
		storetest.WantOK(t, "Game after rewrite requests", err)
		if !gAfterRW.UpdatedAt.Equal(gBeforeRW.UpdatedAt) {
			t.Fatalf("AddChatRequest/StoreDraft bumped UpdatedAt")
		}

		storetest.WantErr(t, "ShowDraft non-last request", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.ShowDraft(msg2, req1, 0)
		}), errtext.ErrInvalidInput)
		storetest.WantErr(t, "ShowDraft out of range", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.ShowDraft(msg2, req2, 2)
		}), ports.ErrInvalidDraftIndex)
		storetest.WantOK(t, "ShowDraft valid", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.ShowDraft(msg2, req2, 0)
		}))

		if b.SQLite {
			env.Reopen(ctx, t)
		}
		chats, err := env.Store.RewriteChats(ctx, gid)
		storetest.WantOK(t, "RewriteChats", err)
		if chats[msg2].Requests[1].ShownDraft != 0 || len(chats[msg2].Requests[1].Drafts) != 2 {
			t.Fatalf("RewriteChats = %+v", chats[msg2])
		}

		env.Clock.Advance(time.Hour)
		var newIdx int
		storetest.WantOK(t, "UseDraft", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			var e error
			newIdx, e = tx.UseDraft(msg2, draft2)
			return e
		}))
		if newIdx != 1 {
			t.Fatalf("UseDraft index = %d, want 1", newIdx)
		}
		storetest.WantErr(t, "UseDraft of a Draft of another Swipe", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.UseDraft(msg2, draft2)
			return e
		}), errtext.ErrNotFound)
		storetest.WantErr(t, "UseDraft twice", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			if e := tx.SwitchSwipe(msg2, 0); e != nil {
				return e
			}
			_, e := tx.UseDraft(msg2, draft2)
			return e
		}), errtext.ErrDraftUsed)
		storetest.WantErr(t, "UseDraft non-last msg", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.UseDraft(msg1, draft1)
			return e
		}), ports.ErrNotLastMessage)
		var draftOnMsg1 ident.DraftID
		storetest.WantOK(t, "create draft on msg1", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			reqOnMsg1, e := tx.AddChatRequest(msg1, "rewrite opening")
			if e != nil {
				return e
			}
			draftOnMsg1, e = tx.StoreDraft(msg1, reqOnMsg1, "Opening draft", nil)
			return e
		}))
		storetest.WantErr(t, "UseDraft wrong chat draft", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.UseDraft(msg2, draftOnMsg1)
			return e
		}), errtext.ErrNotFound)

		if b.SQLite {
			env.Reopen(ctx, t)
		}
		story, err := env.Store.Story(ctx, gid)
		storetest.WantOK(t, "Story after UseDraft", err)
		sw := story[1].Swipes[1]
		wantHeld := []world.LoadedEntryKey{world.LoreEntryKey("bell_lore"), world.CharacterEntryKey("aria")}
		if sw.Text != "Draft 2" || sw.GuideDirection != "guide-dir" || sw.ImpersonateDirection != "imp-dir" ||
			sw.EventRecord == nil || sw.EventRecord.TriggerKey != "t1" || !sw.EventRecord.Repeat ||
			sw.State.CurrentRoomID != "yard" ||
			sw.State.EventRecord == nil || sw.State.EventRecord.TriggerKey != "t-state" || !sw.State.EventRecord.Repeat ||
			sw.State.EventRecord.Name != "SE" || sw.State.EventRecord.Direction != "SD" ||
			!slices.Equal(sw.State.HeldByRepeatingTriggers, wantHeld) {
			t.Fatalf("UseDraft swipe = %+v", sw)
		}
		mems, err := env.Store.MemoryEntries(ctx, gid)
		storetest.WantOK(t, "MemoryEntries after UseDraft", err)
		if len(mems) != 1 || mems[0].WhatHappened != "before" || mems[0].OwningSwipeIndex != 1 {
			t.Fatalf("UseDraft memory entries = %+v", mems)
		}
		ccs, err := env.Store.CardChanges(ctx, gid)
		storetest.WantOK(t, "CardChanges after UseDraft", err)
		if len(ccs) != 1 || ccs[0].NewText != "ally" || !ccs[0].Undone || ccs[0].OwningSwipeIndex == nil || *ccs[0].OwningSwipeIndex != 1 || !ccs[0].CreatedAt.Equal(earlyCCAt) {
			t.Fatalf("UseDraft card changes = %+v (want Undone=true, CreatedAt %v)", ccs, earlyCCAt)
		}
		cuts, err := env.Store.HistoryCuts(ctx, gid)
		storetest.WantOK(t, "HistoryCuts after UseDraft", err)
		if len(cuts) != 1 || cuts[0].OwningSwipeIndex != 1 || !slices.Equal(cuts[0].DroppedLoreIDs, []ident.LoreKey{"kept-lore"}) || !cuts[0].CreatedAt.Equal(earlyCCAt) {
			t.Fatalf("UseDraft history cuts = %+v (want kept-lore on swipe 1, CreatedAt %v)", cuts, earlyCCAt)
		}
		dock, err := env.Store.Dock(ctx, gid)
		storetest.WantOK(t, "Dock after UseDraft", err)
		if len(dock.Offered) != 0 {
			t.Fatalf("UseDraft did not empty dock: %+v", dock)
		}
		chats, err = env.Store.RewriteChats(ctx, gid)
		storetest.WantOK(t, "RewriteChats after UseDraft", err)
		if _, ok := chats[msg2]; ok {
			t.Fatalf("new active Swipe chat = %+v, want empty", chats[msg2])
		}
		storetest.WantOK(t, "switch back to old Swipe", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.SwitchSwipe(msg2, 0)
		}))
		chats, err = env.Store.RewriteChats(ctx, gid)
		storetest.WantOK(t, "RewriteChats after SwitchSwipe", err)
		if !chats[msg2].Requests[1].Drafts[0].Used {
			t.Fatalf("draft not marked Used: %+v", chats[msg2].Requests[1].Drafts[0])
		}

		assertUseDraftDropsOwnSceneInputCardChange(ctx, t, env, b)
		assertUseDraftDropsOwnedCardChangeWithSourceZero(ctx, t, env, b)
	})
}

func assertUseDraftDropsOwnSceneInputCardChange(ctx context.Context, t *testing.T, env *storetest.Env, b storetest.Backend) {
	t.Helper()
	gid2, err := env.Store.CreateGame(ctx, story.NewGame{
		WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-rw-scene", DisplayName: "RW Scene", Settings: storetest.SampleGameSettings(),
	})
	storetest.WantOK(t, "CreateGame scene", err)
	var s1End, s2In, s2Narr ident.MessageID
	var s2Draft ident.DraftID
	storetest.WantOK(t, "seed multi-scene card changes", env.Store.Update(ctx, gid2, func(tx ports.GameTx) error {
		st, e := tx.Story()
		if e != nil {
			return e
		}
		s1End = st[0].ID
		ids, e := tx.SaveText(
			story.NewMessage{Kind: story.MessageTypedInput, Swipe: story.NewSwipe{Text: "Step in.", State: storetest.SampleSwipeState("yard")}},
			story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "Scene 2.", State: storetest.SampleSwipeState("yard")}},
		)
		if e != nil {
			return e
		}
		s2In, s2Narr = ids[0], ids[1]
		if _, e = tx.SaveMemoryEntries(s2Narr, 0, []story.NewMemoryEntry{
			{FirstMessageID: s1End, LastMessageID: s1End, WhatHappened: "scene 1", Position: 0},
			{FirstMessageID: s2In, LastMessageID: s2Narr, WhatHappened: "scene 2", Position: 1},
		}); e != nil {
			return e
		}
		if _, e = tx.SaveCardChanges(s2Narr, 0, []story.NewCardChange{
			{SourceMessageID: s1End, TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRole, NewText: "kept-scene-1"},
			{SourceMessageID: s2In, TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldSecrets, NewText: "dropped-scene-2-input"},
		}); e != nil {
			return e
		}
		rq, e := tx.AddChatRequest(s2Narr, "revise")
		if e != nil {
			return e
		}
		s2Draft, e = tx.StoreDraft(s2Narr, rq, "Draft scene 2.", nil)
		return e
	}))
	storetest.WantOK(t, "UseDraft scene 2", env.Store.Update(ctx, gid2, func(tx ports.GameTx) error {
		_, e := tx.UseDraft(s2Narr, s2Draft)
		return e
	}))
	if b.SQLite {
		env.Reopen(ctx, t)
	}
	mems2, err := env.Store.MemoryEntries(ctx, gid2)
	storetest.WantOK(t, "MemoryEntries scene 2", err)
	if len(mems2) != 1 || mems2[0].WhatHappened != "scene 1" {
		t.Fatalf("UseDraft scene 2 memory entries = %+v, want only scene 1", mems2)
	}
	ccs2, err := env.Store.CardChanges(ctx, gid2)
	storetest.WantOK(t, "CardChanges scene 2", err)
	if len(ccs2) != 1 || ccs2[0].NewText != "kept-scene-1" {
		t.Fatalf("UseDraft scene 2 card changes = %+v, want only kept-scene-1", ccs2)
	}
}

func assertUseDraftDropsOwnedCardChangeWithSourceZero(ctx context.Context, t *testing.T, env *storetest.Env, b storetest.Backend) {
	t.Helper()
	gid, err := env.Store.CreateGame(ctx, story.NewGame{
		WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-rw-zero", DisplayName: "RW Zero", Settings: storetest.SampleGameSettings(),
	})
	storetest.WantOK(t, "CreateGame zero source", err)
	var msg ident.MessageID
	var draft ident.DraftID
	storetest.WantOK(t, "seed zero source card change", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
		st, e := tx.Story()
		if e != nil {
			return e
		}
		last := st[len(st)-1]
		msg = last.ID
		if _, e = tx.SaveCardChanges(msg, last.ActiveSwipeIndex, []story.NewCardChange{
			{SourceMessageID: 0, TargetKind: story.CardCharacter, TargetID: "aria", Field: story.FieldRole, NewText: "no-source"},
		}); e != nil {
			return e
		}
		rq, e := tx.AddChatRequest(msg, "revise")
		if e != nil {
			return e
		}
		draft, e = tx.StoreDraft(msg, rq, "Draft zero.", nil)
		return e
	}))
	storetest.WantOK(t, "UseDraft zero source", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
		_, e := tx.UseDraft(msg, draft)
		return e
	}))
	if b.SQLite {
		env.Reopen(ctx, t)
	}
	ccs, err := env.Store.CardChanges(ctx, gid)
	storetest.WantOK(t, "CardChanges zero source", err)
	if len(ccs) != 0 {
		t.Fatalf("UseDraft copied source-0 card change: %+v", ccs)
	}
}

func testStartPremiseStorage(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, b storetest.Backend) {
		w := world.WorldMeta{
			Key: "prem-store", Name: "Prem Store",
			NarratorMode: world.ModeNovel, Perspective: world.PerspectiveSecond, Tense: world.TensePast,
			Map: world.Map{ID: "m", Name: "M", Regions: []world.Region{{ID: "r", Name: "R", Rooms: []world.Room{{ID: "start", Name: "Start"}}}}},
			Scenarios: []world.Scenario{
				{ID: "s1", Name: "One", StartingRoomID: "start", Text: "First opening.", StartPremise: "Premise one for {{user}}.", Characters: []ident.CharacterID{}},
				{ID: "s2", Name: "Two", StartingRoomID: "start", Text: "Second opening.", StartPremise: "Premise two for {{user}}.", Characters: []ident.CharacterID{}},
			},
		}
		storetest.WantOK(t, "CreateWorld", storetest.CreateWorld(ctx, env.Store, w))
		storetest.WantOK(t, "SavePersona", storetest.SavePersona(ctx, env.Store, world.Persona{Key: "p-prem", WorldKey: "prem-store", CardSheet: world.CardSheet{Name: "Julian"}}))

		gid, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "prem-store", PersonaKey: "p-prem", Name: "g-prem", DisplayName: "Prem", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame", err)

		msgs, err := env.Store.Story(ctx, gid)
		storetest.WantOK(t, "Story initial", err)
		openID := msgs[0].ID
		if msgs[0].Swipes[0].StartPremise != "Premise one for Julian." || msgs[0].Swipes[1].StartPremise != "Premise two for Julian." {
			t.Fatalf("opening premises = (%q, %q)", msgs[0].Swipes[0].StartPremise, msgs[0].Swipes[1].StartPremise)
		}

		storetest.WantOK(t, "EditMessage", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			return tx.EditMessage(openID, "Edited first opening.")
		}))
		msgs, err = env.Store.Story(ctx, gid)
		storetest.WantOK(t, "Story after edit", err)
		if msgs[0].Swipes[0].Text != "Edited first opening." || msgs[0].Swipes[0].StartPremise != "Premise one for Julian." {
			t.Fatalf("EditMessage altered StartPremise: %+v", msgs[0].Swipes[0])
		}

		var draftID ident.DraftID
		storetest.WantOK(t, "Switch and Draft", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			if e := tx.SwitchSwipe(openID, 1); e != nil {
				return e
			}
			reqID, e := tx.AddChatRequest(openID, "Shorter")
			if e != nil {
				return e
			}
			draftID, e = tx.StoreDraft(openID, reqID, "Drafted second opening.", nil)
			return e
		}))
		storetest.WantOK(t, "UseDraft", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			_, e := tx.UseDraft(openID, draftID)
			return e
		}))
		if b.SQLite {
			env.Reopen(ctx, t)
		}
		msgs, err = env.Store.Story(ctx, gid)
		storetest.WantOK(t, "Story after UseDraft", err)
		if msgs[0].ActiveSwipeIndex != 2 {
			t.Fatalf("ActiveSwipeIndex = %d, want 2", msgs[0].ActiveSwipeIndex)
		}
		got := msgs[0].Swipes[2]
		if got.Text != "Drafted second opening." || got.StartPremise != "Premise two for Julian." || got.Authored {
			t.Fatalf("drafted opening swipe = %+v", got)
		}
	})
}

func testStoryWindowAndOutline(t *testing.T, design storetest.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *storetest.Env, b storetest.Backend) {
		_, err := env.Store.StoryWindow(ctx, 99999, ports.StoryWindowQuery{Limit: 10})
		storetest.WantReadErr(t, "StoryWindow missing game", err, failure.RecordGame, errtext.ErrNotFound)
		_, err = env.Store.StoryOutline(ctx, 99999)
		storetest.WantReadErr(t, "StoryOutline missing game", err, failure.RecordGame, errtext.ErrNotFound)

		gid, err := env.Store.CreateGame(ctx, story.NewGame{
			WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-win", DisplayName: "Win", Settings: storetest.SampleGameSettings(),
		})
		storetest.WantOK(t, "CreateGame", err)

		_, err = env.Store.StoryWindow(ctx, gid, ports.StoryWindowQuery{Limit: -1})
		storetest.WantErr(t, "negative limit", err, errtext.ErrInvalidInput)
		_, err = env.Store.StoryWindow(ctx, gid, ports.StoryWindowQuery{FromID: -1})
		storetest.WantErr(t, "negative from", err, errtext.ErrInvalidInput)
		_, err = env.Store.StoryWindow(ctx, gid, ports.StoryWindowQuery{BeforeID: -1})
		storetest.WantErr(t, "negative before", err, errtext.ErrInvalidInput)
		_, err = env.Store.StoryWindow(ctx, gid, ports.StoryWindowQuery{EarlierLimit: -1})
		storetest.WantErr(t, "negative earlier_limit", err, errtext.ErrInvalidInput)

		assertWindow := func(label string, query ports.StoryWindowQuery, wantSlice []story.Message, wantTotal int, wantEarlier bool, wantEarlierFrom ident.MessageID) {
			t.Helper()
			win, err := env.Store.StoryWindow(ctx, gid, query)
			storetest.WantOK(t, label, err)
			if win.Total != wantTotal || win.HasEarlier != wantEarlier || win.EarlierFrom != wantEarlierFrom {
				t.Fatalf("%s: Total=%d HasEarlier=%v EarlierFrom=%d, want Total=%d HasEarlier=%v EarlierFrom=%d",
					label, win.Total, win.HasEarlier, win.EarlierFrom, wantTotal, wantEarlier, wantEarlierFrom)
			}
			if !reflect.DeepEqual(win.Messages, wantSlice) {
				t.Fatalf("%s: got %d msgs, want %d msgs\ngot=%+v\nwant=%+v", label, len(win.Messages), len(wantSlice), win.Messages, wantSlice)
			}
		}

		shortStory, err := env.Store.Story(ctx, gid)
		storetest.WantOK(t, "Story short", err)
		assertWindow("short Limit=50", ports.StoryWindowQuery{Limit: 50}, shortStory, 1, false, 0)
		assertWindow("short Limit=1", ports.StoryWindowQuery{Limit: 1}, shortStory, 1, false, 0)
		assertWindow("short EarlierLimit=50", ports.StoryWindowQuery{Limit: 50, EarlierLimit: 50}, shortStory, 1, false, 0)

		storetest.WantOK(t, "add long story and swipes", env.Store.Update(ctx, gid, func(tx ports.GameTx) error {
			for i := 0; i < 60; i++ {
				env.Clock.Advance(time.Second)
				kind := story.MessageTypedInput
				if i%2 == 1 {
					kind = story.MessageNarration
				}
				st := storetest.SampleSwipeState("yard")
				st.NarrationCount = i + 1
				text := fmt.Sprintf("msg-%d", i)
				switch i {
				case 0:
					text = ""
				case 1:
					text = "   \t\n"
				case 2:
					text = "msg-2 — lantern ✨ naïve café"
				}
				ids, e := tx.SaveText(story.NewMessage{
					Kind:  kind,
					Swipe: story.NewSwipe{Text: text, State: st},
				})
				if e != nil {
					return e
				}
				if i%10 == 5 {
					if _, e := tx.AddSwipe(ids[0], story.NewSwipe{Text: fmt.Sprintf("msg-%d-alt", i), State: st}); e != nil {
						return e
					}
					if i == 15 {
						if e := tx.SwitchSwipe(ids[0], 0); e != nil {
							return e
						}
					}
				}
			}
			if e := tx.DeleteLast(); e != nil {
				return e
			}
			st := storetest.SampleSwipeState("yard")
			st.NarrationCount = 999
			_, e := tx.SaveText(story.NewMessage{
				Kind:  story.MessageNarration,
				Swipe: story.NewSwipe{Text: "final-after-delete", State: st},
			})
			return e
		}))

		if b.SQLite {
			env.Reopen(ctx, t)
		}

		full, err := env.Store.Story(ctx, gid)
		storetest.WantOK(t, "Story full", err)
		total := len(full)
		if total != 61 {
			t.Fatalf("total = %d, want 61", total)
		}

		assertWindow("all", ports.StoryWindowQuery{}, full, total, false, 0)
		assertWindow("tail 50", ports.StoryWindowQuery{Limit: 50}, full[total-50:], total, true, 0)
		assertWindow("tail 50 with earlier 10", ports.StoryWindowQuery{Limit: 50, EarlierLimit: 10}, full[total-50:], total, true, full[total-60].ID)
		assertWindow("tail 50 with earlier 50", ports.StoryWindowQuery{Limit: 50, EarlierLimit: 50}, full[total-50:], total, true, full[0].ID)
		assertWindow("tail 1", ports.StoryWindowQuery{Limit: 1}, full[total-1:], total, true, 0)
		assertWindow("tail 100", ports.StoryWindowQuery{Limit: 100}, full, total, false, 0)
		assertWindow("from first", ports.StoryWindowQuery{FromID: full[0].ID}, full, total, false, 0)
		assertWindow("from middle", ports.StoryWindowQuery{FromID: full[20].ID}, full[20:], total, true, 0)
		assertWindow("from middle with earlier 50", ports.StoryWindowQuery{FromID: full[20].ID, EarlierLimit: 50}, full[20:], total, true, full[0].ID)
		assertWindow("from last", ports.StoryWindowQuery{FromID: full[total-1].ID}, full[total-1:], total, true, 0)
		assertWindow("from past end", ports.StoryWindowQuery{FromID: full[total-1].ID + 100, EarlierLimit: 50}, []story.Message{}, total, true, 0)
		assertWindow("before first", ports.StoryWindowQuery{BeforeID: full[0].ID, Limit: 50}, []story.Message{}, total, false, 0)
		assertWindow("before[10] limit 5", ports.StoryWindowQuery{BeforeID: full[10].ID, Limit: 5}, full[5:10], total, true, 0)
		assertWindow("before[5] limit 10", ports.StoryWindowQuery{BeforeID: full[5].ID, Limit: 10}, full[:5], total, false, 0)
		assertWindow("from[10] before[25] limit 7", ports.StoryWindowQuery{FromID: full[10].ID, BeforeID: full[25].ID, Limit: 7}, full[10:17], total, true, 0)

		wantOutline := make([]story.OutlineRow, len(full))
		for i, m := range full {
			sw := m.Swipes[m.ActiveSwipeIndex]
			wantOutline[i] = story.OutlineRow{
				ID:               m.ID,
				Kind:             m.Kind,
				ActiveSwipeIndex: m.ActiveSwipeIndex,
				TextRunes:        utf8.RuneCountInString(sw.Text),
				EventRecord:      sw.EventRecord,
				State:            sw.State,
			}
		}
		outline, err := env.Store.StoryOutline(ctx, gid)
		storetest.WantOK(t, "StoryOutline", err)
		if !reflect.DeepEqual(outline, wantOutline) {
			t.Fatalf("StoryOutline mismatch with Story()")
		}
	})
}
