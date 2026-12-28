package story

import (
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

// KeptAfterCutPercent is the share of History space retained when a cut triggers.
const KeptAfterCutPercent = 75

// HistoryBlock is one contiguous half-open range [Start, End) of dropped history indices.
type HistoryBlock struct {
	Start int
	End   int
}

// HistoryCut records how history was trimmed to fit a History space.
type HistoryCut struct {
	historySpace int
	messageCount int
	keptFrom     int
	blocks       []HistoryBlock
}

// CutHistory walks entryTokens in order and drops the oldest Messages down to 75% of
// historySpace whenever the kept total exceeds historySpace.
func CutHistory(entryTokens []int, historySpace int) HistoryCut {
	if historySpace < 0 {
		historySpace = 0
	}
	keepAfterCut := historySpace * KeptAfterCutPercent / 100
	cut := HistoryCut{
		historySpace: historySpace,
		messageCount: len(entryTokens),
	}
	keptTokens := 0
	for index, tokens := range entryTokens {
		keptTokens += tokens
		if keptTokens <= historySpace {
			continue
		}
		blockStart := cut.keptFrom
		for keptTokens > keepAfterCut && cut.keptFrom <= index {
			keptTokens -= entryTokens[cut.keptFrom]
			cut.keptFrom++
		}
		cut.blocks = append(cut.blocks, HistoryBlock{Start: blockStart, End: cut.keptFrom})
	}
	return cut
}

// DropUntilFits advances KeptFrom by binary search to the smallest index where fits returns true,
// or to messageCount if none fits. It never offers messageCount (empty history) to fits, and
// requires fits to stay true once it returns true.
func (c *HistoryCut) DropUntilFits(fits func(keptFrom int) bool) {
	blockStart := c.keptFrom
	if blockStart >= c.messageCount || fits(blockStart) {
		return
	}
	notFittingBelow := blockStart + 1
	fittingFrom := c.messageCount
	for notFittingBelow < fittingFrom {
		candidate := notFittingBelow + (fittingFrom-notFittingBelow)/2
		if fits(candidate) {
			fittingFrom = candidate
		} else {
			notFittingBelow = candidate + 1
		}
	}
	c.keptFrom = fittingFrom
	c.blocks = append(c.blocks, HistoryBlock{Start: blockStart, End: fittingFrom})
}

// ClampKeptFrom caps KeptFrom so no Message past maxKeptFrom leaves the prompt.
func (c *HistoryCut) ClampKeptFrom(maxKeptFrom int) {
	if maxKeptFrom < 0 {
		maxKeptFrom = 0
	}
	if c.keptFrom <= maxKeptFrom {
		return
	}
	c.keptFrom = maxKeptFrom
	kept := c.blocks[:0]
	for _, block := range c.blocks {
		if block.Start >= maxKeptFrom {
			continue
		}
		if block.End > maxKeptFrom {
			block.End = maxKeptFrom
		}
		kept = append(kept, block)
	}
	c.blocks = kept
}

// KeptFrom returns the index of the first kept Message.
func (c HistoryCut) KeptFrom() int { return c.keptFrom }

// HistorySpace returns the History space used to plan the cut.
func (c HistoryCut) HistorySpace() int { return c.historySpace }

// Blocks returns the dropped blocks, oldest first, covering [0, KeptFrom) with no gap.
func (c HistoryCut) Blocks() []HistoryBlock { return slices.Clone(c.blocks) }

// LeavingMessages is a non-empty slice of story Rows in story order leaving the history.
type LeavingMessages struct {
	rows []Row
}

// NewLeavingMessages wraps rows when non-empty.
func NewLeavingMessages(rows []Row) (LeavingMessages, bool) {
	if len(rows) == 0 {
		return LeavingMessages{}, false
	}
	return LeavingMessages{rows: rows}, true
}

// Rows returns the leaving Messages in story order.
func (l LeavingMessages) Rows() []Row { return l.rows }

// Oldest returns the id of the first leaving Message.
func (l LeavingMessages) Oldest() ident.MessageID { return l.rows[0].ID }

// Newest returns the id of the last leaving Message.
func (l LeavingMessages) Newest() ident.MessageID { return l.rows[len(l.rows)-1].ID }

// WriterCalls splits the uncovered Messages dropped by cut into consecutive story-memory writer
// calls. Total dropped Messages taken in one cut are capped at cut.HistorySpace().
//
// Lone-long-message invariant: each call takes the longest leading prefix fitting callLimit, or
// exactly one Message (max(past, 1)) when the next Message alone exceeds callLimit (or
// cut.HistorySpace()), so story memory progression never stalls.
func WriterCalls(history []Row, entryTokens []int, cut HistoryCut, memoryEntries []MemoryEntry, callLimit int) []LeavingMessages {
	droppedCount := min(cut.KeptFrom(), min(len(history), len(entryTokens)))
	dropped := history[:droppedCount]
	firstUncovered := FirstUncovered(memoryEntries, dropped)
	if firstUncovered >= droppedCount {
		return nil
	}
	uncoveredTokens := entryTokens[firstUncovered:droppedCount]
	withinSpace := leadingWithin(uncoveredTokens, cut.HistorySpace())
	rows := dropped[firstUncovered : firstUncovered+withinSpace]
	tokens := uncoveredTokens[:withinSpace]
	var calls []LeavingMessages
	for len(rows) > 0 {
		take := leadingWithin(tokens, callLimit)
		call, ok := NewLeavingMessages(rows[:take])
		if !ok {
			break
		}
		calls = append(calls, call)
		rows = rows[take:]
		tokens = tokens[take:]
	}
	return calls
}

func leadingWithin(tokens []int, limit int) int {
	sum := 0
	for i, entry := range tokens {
		sum += entry
		if sum > limit {
			return max(i, 1)
		}
	}
	return len(tokens)
}
