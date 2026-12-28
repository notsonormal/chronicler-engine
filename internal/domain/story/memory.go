package story

import (
	"sort"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

// CoversUpTo returns the last Message id covered by oldest-first memory entries.
// Message ids only grow, so deleting a newer Message leaves this mark valid.
func CoversUpTo(entries []MemoryEntry) (ident.MessageID, bool) {
	if len(entries) == 0 {
		return 0, false
	}
	return entries[len(entries)-1].LastMessageID, true
}

// FirstUncovered returns the index of the first Row in dropped not covered by entries.
// dropped must be sorted in ascending Message id order.
func FirstUncovered(entries []MemoryEntry, dropped []Row) int {
	upTo, ok := CoversUpTo(entries)
	if !ok {
		return 0
	}
	return sort.Search(len(dropped), func(i int) bool {
		return dropped[i].ID > upTo
	})
}

// MemoryEntriesShownBefore hides entries whose first Message is still in the kept history
// so an entry written ahead does not repeat kept Messages or shift the cached prompt prefix.
func MemoryEntriesShownBefore(entries []MemoryEntry, firstKept *ident.MessageID) []MemoryEntry {
	return ItemsBefore(entries, firstKept, func(entry MemoryEntry, cut ident.MessageID) bool {
		return entry.FirstMessageID < cut
	})
}

// ItemsBefore returns items matching isBefore(item, *firstKept), or a copy of all items when
// firstKept is nil.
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
