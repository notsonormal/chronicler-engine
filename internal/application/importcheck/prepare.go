package importcheck

import (
	"fmt"
	"strings"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type PreparedGameRecords struct {
	Game          story.Game
	Messages      []ports.ImportedMessage
	PlayerChanges []story.PlayerChange
}

func ImportTime(t, fallback time.Time) time.Time {
	if t.IsZero() {
		return fallback.UTC()
	}
	return t.UTC()
}

func NormalizeImportedGame(g story.Game, now time.Time) story.Game {
	out := g
	out.DisplayName = strings.TrimSpace(g.DisplayName)
	out.CreatedAt = ImportTime(g.CreatedAt, now)
	out.UpdatedAt = ImportTime(g.UpdatedAt, out.CreatedAt)
	return out
}

func CheckPersonaWorld(persona world.Persona, worldKey ident.WorldKey) error {
	if !persona.FitsWorld(worldKey) {
		return fmt.Errorf("%w: persona %q, world %q", ports.ErrPersonaMismatch, persona.Key, worldKey)
	}
	return nil
}

// PrepareGameRecords normalizes timestamps and remaps all message-ID references to newMsgIDs.
func PrepareGameRecords(imp ports.GameImport, newMsgIDs []ident.MessageID, now time.Time) (PreparedGameRecords, error) {
	if len(newMsgIDs) != len(imp.Messages) {
		return PreparedGameRecords{}, fmt.Errorf("%w: mapped message count %d does not match %d", errtext.ErrInvalidInput, len(newMsgIDs), len(imp.Messages))
	}
	msgIDMap := make(map[ident.MessageID]ident.MessageID, len(imp.Messages))
	for i, m := range imp.Messages {
		msgIDMap[m.SourceID] = newMsgIDs[i]
	}

	msgs := make([]ports.ImportedMessage, len(imp.Messages))
	for i, m := range imp.Messages {
		swipes := make([]ports.ImportedSwipe, len(m.Swipes))
		for swIdx, sw := range m.Swipes {
			nextSwipe := sw.Swipe
			nextSwipe.State = story.RemapSwipeState(sw.Swipe.State, msgIDMap)

			var chat []story.RewriteRequest
			if len(sw.RewriteChat) > 0 {
				chat = make([]story.RewriteRequest, len(sw.RewriteChat))
				for ri, req := range sw.RewriteChat {
					drafts := make([]story.Draft, len(req.Drafts))
					for di, d := range req.Drafts {
						drafts[di] = d
						drafts[di].CreatedAt = ImportTime(d.CreatedAt, now)
					}
					chat[ri] = story.RewriteRequest{
						ID:         req.ID,
						Text:       req.Text,
						ShownDraft: req.ShownDraft,
						Drafts:     drafts,
					}
				}
			}

			var mems []story.NewMemoryEntry
			if len(sw.MemoryEntries) > 0 {
				mems = make([]story.NewMemoryEntry, len(sw.MemoryEntries))
				for mi, me := range sw.MemoryEntries {
					mems[mi] = story.RemapMemoryEntry(me, msgIDMap)
				}
			}

			var cards []ports.ImportedCardChange
			if len(sw.CardChanges) > 0 {
				cards = make([]ports.ImportedCardChange, len(sw.CardChanges))
				for ci, cc := range sw.CardChanges {
					checked, err := story.RemapCardChange(cc.Change, msgIDMap).Checked(story.OriginMemoryWriter)
					if err != nil {
						return PreparedGameRecords{}, fmt.Errorf("%w: %w", errtext.ErrInvalidInput, err)
					}
					cards[ci] = ports.ImportedCardChange{
						Change:    checked,
						Undone:    cc.Undone,
						CreatedAt: ImportTime(cc.CreatedAt, now),
					}
				}
			}

			var cuts []ports.ImportedHistoryCut
			if len(sw.HistoryCuts) > 0 {
				cuts = make([]ports.ImportedHistoryCut, len(sw.HistoryCuts))
				for hi, hc := range sw.HistoryCuts {
					remapped := story.RemapHistoryCut(hc.Cut, msgIDMap)
					if err := remapped.Validate(); err != nil {
						return PreparedGameRecords{}, fmt.Errorf("%w: %w", errtext.ErrInvalidInput, err)
					}
					cuts[hi] = ports.ImportedHistoryCut{
						Cut:       remapped,
						CreatedAt: ImportTime(hc.CreatedAt, now),
					}
				}
			}

			swipes[swIdx] = ports.ImportedSwipe{
				Swipe:         nextSwipe,
				Edited:        sw.Edited,
				RewriteChat:   chat,
				MemoryEntries: mems,
				CardChanges:   cards,
				HistoryCuts:   cuts,
			}
		}
		msgs[i] = ports.ImportedMessage{
			SourceID:         m.SourceID,
			Kind:             m.Kind,
			Timestamp:        ImportTime(m.Timestamp, now),
			ActiveSwipeIndex: m.ActiveSwipeIndex,
			Swipes:           swipes,
		}
	}

	var playerChanges []story.PlayerChange
	if len(imp.PlayerChanges) > 0 {
		playerChanges = make([]story.PlayerChange, len(imp.PlayerChanges))
		for i, pc := range imp.PlayerChanges {
			if err := pc.Validate(); err != nil {
				return PreparedGameRecords{}, fmt.Errorf("%w: %w", errtext.ErrInvalidInput, err)
			}
			cp := pc
			cp.CreatedAt = ImportTime(pc.CreatedAt, now)
			playerChanges[i] = cp
		}
	}

	return PreparedGameRecords{
		Game:          NormalizeImportedGame(imp.Game, now),
		Messages:      msgs,
		PlayerChanges: playerChanges,
	}, nil
}
