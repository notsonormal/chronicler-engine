package worldeditor_test

import (
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
)

func TestFindIgnoresCasePointsAndAccentsAndKeepsTheTextAsWritten(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("a", 60)
	for _, tc := range []struct{ text, query, before, match, after string }{
		{"Ask R.O.S.A. now", "rosa", "Ask ", "R.O.S.A", ". now"},
		{"A café by the sea", "cafe", "A ", "café", " by the sea"},
		{"A cafe\u0301 by the sea", "café", "A ", "cafe\u0301", " by the sea"},
		{"A cafe by the sea", "CAFÉ", "A ", "cafe", " by the sea"},
		{"Harbour at night", "harbour", "", "Harbour", " at night"},
		{"The old harbour", "harbour", "The old ", "harbour", ""},
		{"„Ünder“ — the dock", "under", "„", "Ünder", "“ — the dock"},
		{"The ﬁre is out", "fire", "The ", "ﬁre", " is out"},
		{"A 👨\u200d👩\u200d👧 here", "👩", "A ", "👨\u200d👩\u200d👧", " here"},
		{"ｶﾞ bell", "カ", "", "ｶﾞ", " bell"},
		{"日本の港町です", "港", "日本の", "港", "町です"},
		{long + "x" + long, "x", "…" + long[:40], "x", long[:40] + "…"},
	} {
		before, match, after, found := worldeditor.Match(tc.text, tc.query)
		if !found || before != tc.before || match != tc.match || after != tc.after {
			t.Errorf("Match(%q, %q) = %q %q %q %t, want %q %q %q", tc.text, tc.query, before, match, after, found,
				tc.before, tc.match, tc.after)
		}
	}
	for _, query := range []string{"", "  ...", "harbours"} {
		if _, _, _, found := worldeditor.Match("Harbour", strings.TrimSpace(query)); found {
			t.Errorf("Match found %q", query)
		}
	}
}
