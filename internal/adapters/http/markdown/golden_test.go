package markdown_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/markdown"
)

// Snapshots of the Death Flag opening Narration and multi-message rich Markdown replies.
func TestLongStoryMarkdownMatchesGolden(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		images markdown.Images
	}{
		{name: "opening", images: markdown.AllImages},
		{name: "action_1", images: markdown.NoImages},
		{name: "rich_narration_1", images: markdown.NoImages},
		{name: "action_2", images: markdown.NoImages},
		{name: "rich_narration_2", images: markdown.NoImages},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			src, err := os.ReadFile(filepath.Join("testdata", tc.name+".md"))
			if err != nil {
				t.Fatal(err)
			}
			want, err := os.ReadFile(filepath.Join("testdata", tc.name+".golden.html"))
			if err != nil {
				t.Fatal(err)
			}
			got := markdown.ToHTML(string(src), tc.images)
			if got != string(want) {
				t.Fatalf("%s mismatch:\ngot:\n%s\nwant:\n%s", tc.name, got, string(want))
			}
		})
	}
}
