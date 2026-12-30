package story

import (
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
)

// KeptByDraft returns, in input order, the Memory entries and Card changes that a Rewrite Draft of
// lastID keeps. The Draft prompt shows them, and the Swipe made from the Draft copies those that
// lastID owns. Records of an earlier Message and unowned player edits stay. An entry of lastID
// stays only when it ends before lastID. A Card change of lastID stays only when it names a source
// Message before lastID and, when the Swipe holds Memory entries, one inside an entry that stays.
func KeptByDraft(entries []MemoryEntry, changes []CardChange, lastID ident.MessageID) ([]MemoryEntry, []CardChange) {
	var keptEntries []MemoryEntry
	for _, e := range entries {
		if e.OwningMessageID < lastID || (e.OwningMessageID == lastID && e.LastMessageID < lastID) {
			keptEntries = append(keptEntries, e)
		}
	}
	hasMemOnLast := false
	for _, e := range entries {
		if e.OwningMessageID == lastID {
			hasMemOnLast = true
			break
		}
	}
	var keptChanges []CardChange
	for _, c := range changes {
		if c.OwningMessageID == nil || *c.OwningMessageID < lastID {
			keptChanges = append(keptChanges, c)
			continue
		}
		if *c.OwningMessageID != lastID || c.SourceMessageID == 0 || c.SourceMessageID >= lastID {
			continue
		}
		if !hasMemOnLast {
			keptChanges = append(keptChanges, c)
			continue
		}
		for _, e := range keptEntries {
			if e.OwningMessageID == lastID && e.FirstMessageID <= c.SourceMessageID && c.SourceMessageID <= e.LastMessageID {
				keptChanges = append(keptChanges, c)
				break
			}
		}
	}
	return keptEntries, keptChanges
}

// KeptHistoryCutsByDraft returns, in input order, the History-cut records that a Rewrite Draft of
// lastID keeps: records owned by earlier Messages, and records owned by lastID whose left range
// ends before lastID.
func KeptHistoryCutsByDraft(cuts []HistoryCutRecord, lastID ident.MessageID) []HistoryCutRecord {
	var kept []HistoryCutRecord
	for _, h := range cuts {
		if h.OwningMessageID < lastID || (h.OwningMessageID == lastID && h.LastLeftMessageID < lastID) {
			kept = append(kept, h)
		}
	}
	return kept
}

type DraftOf string

const (
	DraftOfNarration DraftOf = "narration"
	DraftOfInput     DraftOf = "input"
)

func DraftOfKind(k MessageKind) DraftOf {
	switch k {
	case MessageTypedInput, MessageImpersonateInput:
		return DraftOfInput
	case MessageOpeningNarration, MessageNarration, MessageEventNarration:
		return DraftOfNarration
	default:
		return DraftOfNarration
	}
}

func (d DraftOf) PresetType() preset.Type {
	if d == DraftOfInput {
		return preset.Impersonate
	}
	return preset.System
}

type ChatLine struct {
	IsDraft bool
	Text    string
}

func RequestLine(text string) ChatLine { return ChatLine{Text: text} }

func DraftLine(text string) ChatLine { return ChatLine{IsDraft: true, Text: text} }

func (r RewriteRequest) ShownDraftEntry() (Draft, bool) {
	if r.ShownDraft < 0 || r.ShownDraft >= len(r.Drafts) {
		return Draft{}, false
	}
	return r.Drafts[r.ShownDraft], true
}

// The last request is returned without a Draft, so Another Draft starts from the same point as the
// existing Drafts of that request.
func (c RewriteChat) SoFar() []ChatLine {
	if len(c.Requests) == 0 {
		return nil
	}
	earlier := c.Requests[:len(c.Requests)-1]
	last := c.Requests[len(c.Requests)-1]
	lines := make([]ChatLine, 0, len(earlier)*2+1)
	for _, req := range earlier {
		lines = append(lines, RequestLine(req.Text))
		if d, ok := req.ShownDraftEntry(); ok {
			lines = append(lines, DraftLine(d.Text))
		}
	}
	lines = append(lines, RequestLine(last.Text))
	return lines
}

func (c RewriteChat) FindDraft(id ident.DraftID) (reqIdx, draftIdx int, draft Draft, ok bool) {
	for ri, req := range c.Requests {
		for di, d := range req.Drafts {
			if d.ID == id {
				return ri, di, d, true
			}
		}
	}
	return 0, 0, Draft{}, false
}
