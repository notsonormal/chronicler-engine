package views_test

import (
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func TestWorldFormAndHelpers(t *testing.T) {
	t.Parallel()
	w := world.World{WorldMeta: world.WorldMeta{Key: "k", Name: "N", NarratorMode: world.ModeInteractiveFiction, Perspective: world.PerspectiveSecond, Tense: world.TensePast}}
	editForm, err := views.BuildWorldForm(w)
	if err != nil || editForm.Key != "k" {
		t.Fatalf("editForm = (%+v, %v)", editForm, err)
	}
	if got := views.Initials("  alice   vance "); got != "AV" {
		t.Fatalf("Initials = %q", got)
	}
	if got := views.Initials("Alice Bob Carol"); got != "AB" {
		t.Fatalf("Initials(3 words) = %q", got)
	}
	if got := views.Initials("  "); got != "?" {
		t.Fatalf("Initials empty = %q", got)
	}
	for _, tc := range []struct{ in, want string }{
		{"", ""},
		{"/assets/a.png", "/assets/a.png"},
		{"http://example.com/a.png", "http://example.com/a.png"},
		{"https://example.com/a.png", "https://example.com/a.png"},
		{"data/images/a.png", "/data/images/a.png"},
	} {
		if got := views.PreviewURLFor(tc.in); got != tc.want {
			t.Errorf("PreviewURLFor(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
