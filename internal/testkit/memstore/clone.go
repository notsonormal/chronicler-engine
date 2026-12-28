// Package memstore is the store that the tests of the product run on: ports.Store over Go maps, with
// the fixtures and assertions that those tests share. They do not run on SQLite, because the same
// tests take several times as long there.
package memstore

import (
	"slices"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// NormTime converts t to UTC and strips any monotonic clock reading so DeepEqual matches SQLite round-trips.
func normTime(t time.Time) time.Time { return t.UTC().Round(0) }

// CloneSlice returns a non-nil shallow copy of in.
func cloneSlice[T any](in []T) []T {
	out := make([]T, len(in))
	copy(out, in)
	return out
}

// OptStrings copies an optional string slice while preserving nil vs non-nil empty.
func optStrings(in []string) []string {
	if in == nil {
		return nil
	}
	out := make([]string, len(in))
	copy(out, in)
	return out
}

// CloneBytes copies a byte slice while preserving nil vs non-nil empty.
func cloneBytes(in []byte) []byte {
	if in == nil {
		return nil
	}
	out := make([]byte, len(in))
	copy(out, in)
	return out
}

// CloneIntPtr copies an optional *int.
func cloneIntPtr(p *int) *int {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

// CloneFailure copies an optional *FailureLine.
func cloneFailure(f *failure.Failure) *failure.Failure {
	if f == nil {
		return nil
	}
	cp := *f
	return &cp
}

// CloneGameIDPtr copies an optional *GameID.
func cloneGameIDPtr(id *ident.GameID) *ident.GameID {
	if id == nil {
		return nil
	}
	v := *id
	return &v
}

// CloneMsgIDPtr copies an optional *MessageID.
func cloneMsgIDPtr(id *ident.MessageID) *ident.MessageID {
	if id == nil {
		return nil
	}
	v := *id
	return &v
}

// Settings deep-copies Settings and normalizes its collections non-nil.
func cloneSettings(s settings.Settings) settings.Settings {
	conns := make([]settings.Connection, len(s.Connections))
	for i, c := range s.Connections {
		c.ProviderOrder = cloneSlice(c.ProviderOrder)
		conns[i] = c
	}
	modes := make(map[world.NarratorMode]settings.ModePresetBundle, len(s.ModeDefaults))
	for k, v := range s.ModeDefaults {
		modes[k] = v
	}
	return settings.Settings{
		Connections: conns,
		Slots:       s.Slots,
		TextCheck: settings.TextCheck{
			Mode:         s.TextCheck.Mode,
			IgnoredWords: cloneSlice(s.TextCheck.IgnoredWords),
		},
		Agents:       cloneSlice(s.Agents),
		ModeDefaults: modes,
	}
}

// Game deep-copies a Game.
func cloneGame(g story.Game) story.Game {
	g.CreatedAt = normTime(g.CreatedAt)
	g.UpdatedAt = normTime(g.UpdatedAt)
	g.Failure = cloneFailure(g.Failure)
	return g
}

// Dock deep-copies a Dock while preserving nil Offered vs empty non-nil Offered.
func cloneDock(d story.Dock) story.Dock {
	return story.Dock{Offered: optStrings(d.Offered), Failure: cloneFailure(d.Failure)}
}

func cloneHeldEntries(in []world.LoadedEntryKey) []world.LoadedEntryKey {
	if len(in) == 0 {
		return nil
	}
	return slices.Clone(in)
}

// cloneSwipeState copies s as a store reads it back: a missing list is an empty one.
func cloneSwipeState(s story.SwipeState) story.SwipeState {
	out := story.CloneSwipeState(s)
	out.CharactersPresent = cloneSlice(out.CharactersPresent)
	out.FiredTriggers = cloneSlice(out.FiredTriggers)
	out.HeldByRepeatingTriggers = cloneHeldEntries(out.HeldByRepeatingTriggers)
	return out
}

// storedSwipe is the Swipe at index that saving sw makes.
func storedSwipe(index int, sw story.NewSwipe) story.Swipe {
	return story.Swipe{
		Index:                index,
		Text:                 sw.Text,
		StartPremise:         sw.StartPremise,
		Authored:             sw.Authored,
		EventRecord:          story.CloneEventRecord(sw.EventRecord),
		GuideDirection:       sw.GuideDirection,
		ImpersonateDirection: sw.ImpersonateDirection,
		State:                cloneSwipeState(sw.State),
	}
}

// Swipe deep-copies a Swipe.
func cloneSwipe(sw story.Swipe) story.Swipe {
	return story.Swipe{
		Index:                sw.Index,
		Text:                 sw.Text,
		StartPremise:         sw.StartPremise,
		Authored:             sw.Authored,
		EventRecord:          story.CloneEventRecord(sw.EventRecord),
		GuideDirection:       sw.GuideDirection,
		ImpersonateDirection: sw.ImpersonateDirection,
		State:                cloneSwipeState(sw.State),
	}
}

// Message deep-copies a Message and all of its Swipes.
func cloneMessage(m story.Message) story.Message {
	swipes := make([]story.Swipe, len(m.Swipes))
	for i, sw := range m.Swipes {
		swipes[i] = cloneSwipe(sw)
	}
	return story.Message{
		ID:               m.ID,
		GameID:           m.GameID,
		Kind:             m.Kind,
		Timestamp:        normTime(m.Timestamp),
		ActiveSwipeIndex: m.ActiveSwipeIndex,
		Swipes:           swipes,
	}
}

// RewriteChat deep-copies a RewriteChat.
func cloneRewriteChat(c story.RewriteChat) story.RewriteChat {
	reqs := make([]story.RewriteRequest, len(c.Requests))
	for i, r := range c.Requests {
		drafts := make([]story.Draft, len(r.Drafts))
		for j, d := range r.Drafts {
			d.CreatedAt = normTime(d.CreatedAt)
			drafts[j] = d
		}
		reqs[i] = story.RewriteRequest{ID: r.ID, Text: r.Text, ShownDraft: r.ShownDraft, Drafts: drafts}
	}
	return story.RewriteChat{MessageID: c.MessageID, Requests: reqs}
}

// MemoryEntry deep-copies a MemoryEntry.
func cloneMemoryEntry(e story.MemoryEntry) story.MemoryEntry {
	e.TookPart = cloneSlice(e.TookPart)
	e.Others = cloneSlice(e.Others)
	return e
}

// CardChange deep-copies a CardChange.
func cloneCardChange(c story.CardChange) story.CardChange {
	c.OwningMessageID = cloneMsgIDPtr(c.OwningMessageID)
	c.OwningSwipeIndex = cloneIntPtr(c.OwningSwipeIndex)
	c.CreatedAt = normTime(c.CreatedAt)
	return c
}

// LLMMessage deep-copies an LLMMessage while preserving nil vs non-nil empty blobs and slices.
func cloneLLMMessage(m story.LLMMessage) story.LLMMessage {
	m.GameID = cloneGameIDPtr(m.GameID)
	m.At = normTime(m.At)
	m.RawRequest = cloneBytes(m.RawRequest)
	m.RawResponse = cloneBytes(m.RawResponse)
	m.UnpromptedEntries = optStrings(m.UnpromptedEntries)
	return m
}

// Image deep-copies an Image.
func cloneImage(img world.Image) world.Image {
	return world.Image{Hash: img.Hash, MIMEType: img.MIMEType, Data: cloneBytes(img.Data)}
}
