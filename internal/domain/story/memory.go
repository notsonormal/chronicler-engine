package story

import (
	"sort"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

// Message ids only grow, so deleting a newer Message leaves this mark valid.
// entries must be oldest-first.
func CoversUpTo(entries []MemoryEntry) (ident.MessageID, bool) {
	if len(entries) == 0 {
		return 0, false
	}
	return entries[len(entries)-1].LastMessageID, true
}

// dropped must be sorted by ascending Message id.
func FirstUncovered(entries []MemoryEntry, dropped []Row) int {
	upTo, ok := CoversUpTo(entries)
	if !ok {
		return 0
	}
	return sort.Search(len(dropped), func(i int) bool {
		return dropped[i].ID > upTo
	})
}

// Hides entries whose first Message is still in the kept history, so an entry written ahead does
// not repeat kept Messages or shift the cached prompt prefix.
func MemoryEntriesShownBefore(entries []MemoryEntry, firstKept *ident.MessageID) []MemoryEntry {
	return ItemsBefore(entries, firstKept, func(entry MemoryEntry, cut ident.MessageID) bool {
		return entry.FirstMessageID < cut
	})
}

// A nil firstKept returns a copy of all items.
func ItemsBefore[T any](items []T, firstKept *ident.MessageID, isBefore func(T, ident.MessageID) bool) []T {
	if firstKept == nil {
		return append([]T(nil), items...)
	}
	cut := *firstKept
	var out []T
	for _, item := range items {
		if isBefore(item, cut) {
			out = append(out, item)
		}
	}
	return out
}
