package story_test

import (
	"slices"
	"testing"

	"pgregory.net/rapid"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func keptTokens(tokens []int, cut story.HistoryCut) int {
	sum := 0
	for _, tok := range tokens[cut.KeptFrom():] {
		sum += tok
	}
	return sum
}

func assertBlocksCoverFront(t interface {
	Helper()
	Fatalf(string, ...any)
}, cut story.HistoryCut) {
	t.Helper()
	next := 0
	for _, block := range cut.Blocks() {
		if block.Start != next {
			t.Fatalf("block start %d leaves gap from %d", block.Start, next)
		}
		if block.End <= block.Start {
			t.Fatalf("empty or inverted block %+v", block)
		}
		next = block.End
	}
	if next != cut.KeptFrom() {
		t.Fatalf("blocks end at %d, keptFrom is %d", next, cut.KeptFrom())
	}
}

func rowsOf(count int) []story.Row {
	rows := make([]story.Row, count)
	for i := range count {
		rows[i] = story.Row{ID: ident.MessageID(i + 1), Kind: story.MessageNarration}
	}
	return rows
}

func callIDs(calls []story.LeavingMessages) [][]ident.MessageID {
	out := make([][]ident.MessageID, len(calls))
	for i, call := range calls {
		for _, row := range call.Rows() {
			out[i] = append(out[i], row.ID)
		}
	}
	return out
}

func TestCutHistoryBasicsAndBoundaries(t *testing.T) {
	t.Parallel()
	if _, ok := story.NewLeavingMessages(nil); ok {
		t.Fatal("empty slice must not construct LeavingMessages")
	}
	if cut := story.CutHistory([]int{10, 10, 10}, 100); cut.KeptFrom() != 0 || len(cut.Blocks()) != 0 {
		t.Fatalf("fitting history cut = %d blocks=%v", cut.KeptFrom(), cut.Blocks())
	}
	if cut := story.CutHistory([]int{40, 30, 30}, 100); cut.KeptFrom() != 0 || len(cut.Blocks()) != 0 {
		t.Fatalf("exact-space history cut = %d blocks=%v", cut.KeptFrom(), cut.Blocks())
	}
	tokens := []int{20, 20, 20, 20, 20, 20}
	cut := story.CutHistory(tokens, 100)
	if cut.KeptFrom() != 3 || keptTokens(tokens, cut) != 60 {
		t.Fatalf("first cut keptFrom=%d kept=%d", cut.KeptFrom(), keptTokens(tokens, cut))
	}
	assertBlocksCoverFront(t, cut)

	more := story.CutHistory([]int{20, 20, 20, 20, 20, 20, 20, 20, 20}, 100)
	if len(more.Blocks()) != 2 || keptTokens([]int{20, 20, 20, 20, 20, 20, 20, 20, 20}, more) != 60 {
		t.Fatalf("second cut blocks=%v keptFrom=%d", more.Blocks(), more.KeptFrom())
	}
	assertBlocksCoverFront(t, more)

	if single := story.CutHistory([]int{500}, 100); single.KeptFrom() != 1 {
		t.Fatalf("single oversized message keptFrom=%d", single.KeptFrom())
	}
	if zero := story.CutHistory([]int{5, 5, 5}, 0); zero.KeptFrom() != 3 {
		t.Fatalf("zero space keptFrom=%d", zero.KeptFrom())
	}
	if empty := story.CutHistory(nil, 0); empty.KeptFrom() != 0 || len(empty.Blocks()) != 0 {
		t.Fatalf("empty history keptFrom=%d blocks=%v", empty.KeptFrom(), empty.Blocks())
	}
}

func TestDropUntilFitsAndClampKeptFrom(t *testing.T) {
	t.Parallel()
	for fittingFrom := 0; fittingFrom <= 8; fittingFrom++ {
		cut := story.CutHistory([]int{10, 10, 10, 10, 10, 10, 10, 10}, 1000)
		cut.DropUntilFits(func(keptFrom int) bool { return keptFrom >= fittingFrom })
		if cut.KeptFrom() != fittingFrom {
			t.Fatalf("fittingFrom=%d got %d", fittingFrom, cut.KeptFrom())
		}
		assertBlocksCoverFront(t, cut)
	}

	cut := story.CutHistory([]int{20, 20, 20, 20, 20, 20}, 100)
	var offered []int
	cut.DropUntilFits(func(keptFrom int) bool {
		offered = append(offered, keptFrom)
		return keptFrom >= 5
	})
	if cut.KeptFrom() != 5 || len(offered) == 0 || offered[0] != 3 {
		t.Fatalf("keptFrom=%d offered=%v", cut.KeptFrom(), offered)
	}
	assertBlocksCoverFront(t, cut)

	never := story.CutHistory([]int{10, 10, 10}, 1000)
	var neverOffered []int
	never.DropUntilFits(func(keptFrom int) bool {
		neverOffered = append(neverOffered, keptFrom)
		return false
	})
	if never.KeptFrom() != 3 || slices.Contains(neverOffered, 3) {
		t.Fatalf("never fit keptFrom=%d offered=%v", never.KeptFrom(), neverOffered)
	}
	assertBlocksCoverFront(t, never)

	allDropped := story.CutHistory([]int{20}, 10)
	allDropped.DropUntilFits(func(int) bool {
		t.Fatal("empty cut must never be offered")
		return false
	})

	clamped := story.CutHistory([]int{20, 20, 20, 20, 20, 20}, 100)
	clamped.ClampKeptFrom(2)
	if clamped.KeptFrom() != 2 {
		t.Fatalf("clamped keptFrom=%d", clamped.KeptFrom())
	}
	assertBlocksCoverFront(t, clamped)
	clamped.ClampKeptFrom(0)
	if clamped.KeptFrom() != 0 || len(clamped.Blocks()) != 0 {
		t.Fatalf("clamped to 0 keptFrom=%d blocks=%v", clamped.KeptFrom(), clamped.Blocks())
	}
}

func TestWriterCallsLoneLongMessageAndHistorySpaceCap(t *testing.T) {
	t.Parallel()
	singleTokens := []int{150, 10}
	singleCut := story.CutHistory(singleTokens, 100)
	singleCalls := callIDs(story.WriterCalls(rowsOf(2), singleTokens, singleCut, nil, 1000))
	if len(singleCalls) != 1 || !slices.Equal(singleCalls[0], []ident.MessageID{1}) {
		t.Fatalf("single oversized call = %v, want [[1]]", singleCalls)
	}

	tokens := []int{5, 50, 5, 200}
	cut := story.CutHistory(tokens, 100)
	got := callIDs(story.WriterCalls(rowsOf(4), tokens, cut, nil, 20))
	want := [][]ident.MessageID{{1}, {2}, {3}}
	if len(got) != len(want) {
		t.Fatalf("calls = %v, want %v", got, want)
	}
	for i := range want {
		if !slices.Equal(got[i], want[i]) {
			t.Fatalf("call[%d] = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestMemoryEntryCoverageAndLoadedEntriesHelpers(t *testing.T) {
	t.Parallel()
	entries := []story.MemoryEntry{
		{FirstMessageID: 1, LastMessageID: 3},
		{FirstMessageID: 4, LastMessageID: 6},
	}
	if upTo, ok := story.CoversUpTo(entries); !ok || upTo != 6 {
		t.Fatalf("CoversUpTo = %d %v", upTo, ok)
	}
	if got := story.FirstUncovered(entries, rowsOf(8)); got != 6 {
		t.Fatalf("FirstUncovered = %d, want 6", got)
	}
	cutID := ident.MessageID(4)
	shown := story.MemoryEntriesShownBefore(entries, &cutID)
	if len(shown) != 1 || shown[0].LastMessageID != 3 {
		t.Fatalf("MemoryEntriesShownBefore = %+v", shown)
	}

	var loaded story.LoadedEntries
	lb := world.Lorebook{
		CharacterModes: []world.CharacterLoadRule{
			{CharacterID: "laurie", Mode: world.LoadAlwaysOn},
			{CharacterID: "katryn", Mode: world.LoadKeyed},
		},
		Entries: []world.LoreEntry{
			{Key: "rosa", Name: "R.O.S.A.", Mode: world.LoadKeyed, Keys: []string{"R.O.S.A."}},
		},
	}
	chars := []world.Character{
		{ID: "laurie", CardSheet: world.CardSheet{Name: "Laurie"}},
		{ID: "katryn", CardSheet: world.CardSheet{Name: "Katryn"}},
	}
	loaded.RecordMatchesAt(lb, chars, "Laurie greets Katryn at R.O.S.A.", 4)
	loaded.RecordMatchesAt(lb, chars, "Katryn stays.", 9)
	if id, ok := loaded.Get(world.CharacterEntryKey("katryn")); !ok || id != 4 {
		t.Fatalf("katryn anchor = %d %v, want 4", id, ok)
	}
	if _, ok := loaded.Get(world.CharacterEntryKey("laurie")); ok {
		t.Fatal("always-on Character must not be recorded")
	}
	keys := loaded.Keys()
	wantKeys := []world.LoadedEntryKey{world.CharacterEntryKey("katryn"), world.LoreEntryKey("rosa")}
	if !slices.Equal(keys, wantKeys) {
		t.Fatalf("Keys = %v, want %v", keys, wantKeys)
	}
}

func TestRapidCutHistoryAndWriterCallsInvariants(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		tokens := rapid.SliceOfN(rapid.IntRange(1, 20), 0, 40).Draw(rt, "tokens")
		space := rapid.IntRange(4, 50).Draw(rt, "space")
		callLimit := rapid.IntRange(1, 30).Draw(rt, "callLimit")
		threeQuarters := space * story.KeptAfterCutPercent / 100

		for length := 1; length <= len(tokens); length++ {
			before := story.CutHistory(tokens[:length-1], space)
			cut := story.CutHistory(tokens[:length], space)
			assertBlocksCoverFront(rt, cut)
			kept := keptTokens(tokens[:length], cut)
			if kept > space {
				rt.Fatalf("kept %d exceeds space %d", kept, space)
			}
			if len(cut.Blocks()) != len(before.Blocks()) {
				if kept > threeQuarters {
					rt.Fatalf("fresh cut kept %d exceeds 75%% (%d) of %d", kept, threeQuarters, space)
				}
				newestDropped := tokens[cut.KeptFrom()-1]
				if kept+newestDropped <= threeQuarters {
					rt.Fatalf("dropped one too many: kept %d + newestDropped %d <= %d", kept, newestDropped, threeQuarters)
				}
			}
		}

		rows := rowsOf(len(tokens))
		cut := story.CutHistory(tokens, space)
		covered := rapid.IntRange(0, len(tokens)).Draw(rt, "covered")
		var mem []story.MemoryEntry
		if covered > 0 {
			mem = []story.MemoryEntry{{FirstMessageID: 1, LastMessageID: ident.MessageID(covered)}}
		}
		calls := story.WriterCalls(rows, tokens, cut, mem, callLimit)
		if cut.KeptFrom() <= covered {
			if len(calls) != 0 {
				rt.Fatalf("expected no calls when keptFrom %d <= covered %d, got %d", cut.KeptFrom(), covered, len(calls))
			}
			return
		}
		if len(calls) == 0 {
			rt.Fatalf("no writer call for the dropped Messages %d to %d", covered, cut.KeptFrom())
		}
		nextIdx := covered
		for _, call := range calls {
			cRows := call.Rows()
			if len(cRows) == 0 {
				rt.Fatal("writer call must be non-empty")
			}
			sum := 0
			for _, row := range cRows {
				if int(row.ID)-1 != nextIdx {
					rt.Fatalf("gap or overlap: expected row index %d, got id %d", nextIdx, row.ID)
				}
				sum += tokens[nextIdx]
				nextIdx++
			}
			if len(cRows) > 1 && sum > callLimit {
				rt.Fatalf("multi-message call sum %d exceeds callLimit %d", sum, callLimit)
			}
		}
		if nextIdx > cut.KeptFrom() {
			rt.Fatalf("writer calls advanced to %d past keptFrom %d", nextIdx, cut.KeptFrom())
		}
		if nextIdx < cut.KeptFrom() {
			taken := 0
			for _, n := range tokens[covered : nextIdx+1] {
				taken += n
			}
			if taken <= space {
				rt.Fatalf("writer calls stopped at %d of %d with room for one more Message in %d tokens", nextIdx, cut.KeptFrom(), space)
			}
		}
	})
}
