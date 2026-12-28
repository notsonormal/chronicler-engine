package views_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/views"
)

func markedChanges(before, after string) string {
	var b strings.Builder
	for _, run := range views.DraftChangesBetween(before, after) {
		switch run.Change {
		case views.WordKept:
			b.WriteString(run.Words)
		case views.WordCut:
			b.WriteString("[-" + run.Words + "-]")
		case views.WordAdded:
			b.WriteString("{+" + run.Words + "+}")
		}
		b.WriteString(run.SpaceAfter)
	}
	return b.String()
}

func TestDraftChangesEqualTextsAreOneKeptRun(t *testing.T) {
	t.Parallel()
	got := views.DraftChangesBetween("The door opens.", "The door opens.")
	want := []views.WordRun{{Change: views.WordKept, Words: "The door opens.", SpaceAfter: ""}}
	if !slices.Equal(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestDraftChangesReplacedWordIsCutThenAdded(t *testing.T) {
	t.Parallel()
	got := markedChanges("The old door opens.", "The new door opens.")
	want := "The [-old-] {+new+} door opens."
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestDraftChangesCutWordsAtEndKeepSpaceFromKept(t *testing.T) {
	t.Parallel()
	got := markedChanges("The door opens slowly.", "The door")
	want := "The door [-opens slowly.-]"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestDraftChangesAddedWordsAtStartAreMarked(t *testing.T) {
	t.Parallel()
	got := markedChanges("door.", "A door.")
	want := "{+A+} door."
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestDraftChangesNewLineBreakAloneMarksNothing(t *testing.T) {
	t.Parallel()
	got := markedChanges("One two.", "One\n\ntwo.")
	want := "One\n\ntwo."
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestDraftChangesCutLineBreakBeforeReplacementBecomesSpace(t *testing.T) {
	t.Parallel()
	got := markedChanges("It ends.\n\nNext part.", "It stops. Next part.")
	want := "It [-ends.-] {+stops.+} Next part."
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestDraftChangesCutLineBreakBeforeKeptBecomesSpace(t *testing.T) {
	t.Parallel()
	got := markedChanges("It ends.\n\nNext part.", "It Next part.")
	want := "It [-ends.-] Next part."
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestDraftChangesEmptyTexts(t *testing.T) {
	t.Parallel()
	if got := markedChanges("", "New words"); got != "{+New words+}" {
		t.Fatalf("empty before: got %q", got)
	}
	if got := markedChanges("Old words", ""); got != "[-Old words-]" {
		t.Fatalf("empty after: got %q", got)
	}
	if got := views.DraftChangesBetween("", "  "); len(got) != 0 {
		t.Fatalf("blank both: got %+v, want empty", got)
	}
}

func TestDraftChangesMovedWordsKeepLongestCommonRun(t *testing.T) {
	t.Parallel()
	got := markedChanges("a b c d e", "c d e a b")
	want := "[-a b-] c d e {+a b+}"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
