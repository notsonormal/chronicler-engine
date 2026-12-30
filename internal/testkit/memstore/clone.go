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

// Strip monotonic clock reading with Round(0) so DeepEqual matches SQLite round-trips.
func normTime(t time.Time) time.Time { return t.UTC().Round(0) }

func cloneSlice[T any](in []T) []T {
	out := make([]T, len(in))
	copy(out, in)
	return out
}

func cloneSliceOrNil[T any](in []T) []T {
	if len(in) == 0 {
		return nil
	}
	out := make([]T, len(in))
	copy(out, in)
	return out
}

func optStrings(in []string) []string {
	if in == nil {
		return nil
	}
	out := make([]string, len(in))
	copy(out, in)
	return out
}

func cloneBytes(in []byte) []byte {
	if in == nil {
		return nil
	}
	out := make([]byte, len(in))
	copy(out, in)
	return out
}

func cloneIntPtr(p *int) *int {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func cloneInt64Ptr(p *int64) *int64 {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func cloneFailure(f *failure.Failure) *failure.Failure {
	if f == nil {
		return nil
	}
	cp := *f
	return &cp
}

func cloneGameIDPtr(id *ident.GameID) *ident.GameID {
	if id == nil {
		return nil
	}
	v := *id
	return &v
}

func cloneMsgIDPtr(id *ident.MessageID) *ident.MessageID {
	if id == nil {
		return nil
	}
	v := *id
	return &v
}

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
		Agents:             cloneSlice(s.Agents),
		ModeDefaults:       modes,
		StopStoringPrompts: s.StopStoringPrompts,
	}
}

func cloneGame(g story.Game) story.Game {
	g.CreatedAt = normTime(g.CreatedAt)
	g.UpdatedAt = normTime(g.UpdatedAt)
	g.Failure = cloneFailure(g.Failure)
	return g
}

func cloneDock(d story.Dock) story.Dock {
	return story.Dock{Offered: optStrings(d.Offered), Failure: cloneFailure(d.Failure)}
}

func cloneHeldEntries(in []world.LoadedEntryKey) []world.LoadedEntryKey {
	if len(in) == 0 {
		return nil
	}
	return slices.Clone(in)
}

func cloneSwipeState(s story.SwipeState) story.SwipeState {
	out := story.CloneSwipeState(s)
	out.CharactersPresent = cloneSlice(out.CharactersPresent)
	out.FiredTriggers = cloneSlice(out.FiredTriggers)
	out.HeldByRepeatingTriggers = cloneHeldEntries(out.HeldByRepeatingTriggers)
	return out
}

func storedSwipe(index int, sw story.NewSwipe) story.Swipe {
	return story.Swipe{
		Index:                index,
		Text:                 sw.Text,
		StartPremise:         sw.StartPremise,
		Authored:             sw.Authored,
		LLMMessageID:         cloneInt64Ptr(sw.LLMMessageID),
		EventRecord:          story.CloneEventRecord(sw.EventRecord),
		GuideDirection:       sw.GuideDirection,
		ImpersonateDirection: sw.ImpersonateDirection,
		State:                cloneSwipeState(sw.State),
	}
}

func cloneSwipe(sw story.Swipe) story.Swipe {
	return story.Swipe{
		Index:                sw.Index,
		Text:                 sw.Text,
		StartPremise:         sw.StartPremise,
		Authored:             sw.Authored,
		Edited:               sw.Edited,
		LLMMessageID:         cloneInt64Ptr(sw.LLMMessageID),
		EventRecord:          story.CloneEventRecord(sw.EventRecord),
		GuideDirection:       sw.GuideDirection,
		ImpersonateDirection: sw.ImpersonateDirection,
		State:                cloneSwipeState(sw.State),
	}
}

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

func cloneRewriteChat(c story.RewriteChat) story.RewriteChat {
	reqs := make([]story.RewriteRequest, len(c.Requests))
	for i, r := range c.Requests {
		drafts := make([]story.Draft, len(r.Drafts))
		for j, d := range r.Drafts {
			d.LLMMessageID = cloneInt64Ptr(d.LLMMessageID)
			d.CreatedAt = normTime(d.CreatedAt)
			drafts[j] = d
		}
		reqs[i] = story.RewriteRequest{ID: r.ID, Text: r.Text, ShownDraft: r.ShownDraft, Drafts: drafts}
	}
	return story.RewriteChat{MessageID: c.MessageID, Requests: reqs}
}

func cloneMemoryEntry(e story.MemoryEntry) story.MemoryEntry {
	e.TookPart = cloneSlice(e.TookPart)
	e.Others = cloneSlice(e.Others)
	return e
}

func cloneCardChange(c story.CardChange) story.CardChange {
	c.OwningMessageID = cloneMsgIDPtr(c.OwningMessageID)
	c.OwningSwipeIndex = cloneIntPtr(c.OwningSwipeIndex)
	c.CreatedAt = normTime(c.CreatedAt)
	return c
}

func clonePlayerChange(p story.PlayerChange) story.PlayerChange {
	p.CreatedAt = normTime(p.CreatedAt)
	return p
}

func cloneHistoryCutRecord(h story.HistoryCutRecord) story.HistoryCutRecord {
	h.DroppedLoreIDs = cloneSliceOrNil(h.DroppedLoreIDs)
	h.DroppedCharacterIDs = cloneSliceOrNil(h.DroppedCharacterIDs)
	h.CreatedAt = normTime(h.CreatedAt)
	return h
}

func clonePromptParts(in []story.PromptPartSpan) []story.PromptPartSpan {
	if in == nil {
		return nil
	}
	out := make([]story.PromptPartSpan, len(in))
	copy(out, in)
	return out
}

func cloneLLMMessage(m story.LLMMessage) story.LLMMessage {
	m.GameID = cloneGameIDPtr(m.GameID)
	m.At = normTime(m.At)
	m.RawRequest = cloneBytes(m.RawRequest)
	m.RawResponse = cloneBytes(m.RawResponse)
	m.UnpromptedEntries = optStrings(m.UnpromptedEntries)
	m.PromptParts = clonePromptParts(m.PromptParts)
	return m
}

func cloneImage(img world.Image) world.Image {
	return world.Image{Hash: img.Hash, MIMEType: img.MIMEType, Data: cloneBytes(img.Data)}
}
