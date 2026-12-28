package markdown_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/markdown"
)

func TestRawHTMLIsEscapedAndCurlyQuotesAreTags(t *testing.T) {
	t.Parallel()
	out := markdown.ToHTML("<b>x</b> \u201Cquote\u201D", markdown.NoImages)
	if !strings.Contains(out, "&lt;b&gt;") || !strings.Contains(out, "<q>quote</q>") {
		t.Fatal(out)
	}
}

func TestStraightQuotesBecomeCurlyAndSoTags(t *testing.T) {
	t.Parallel()
	out := markdown.ToHTML(`She said "no" and 'maybe' -- it's... fine`, markdown.NoImages)
	want := "<p>She said <q>no</q> and ‘maybe’ – it’s… fine</p>\n"
	if out != want {
		t.Fatalf("got  %q\nwant %q", out, want)
	}
}

func TestEveryImageShowsInTheAuthorsText(t *testing.T) {
	t.Parallel()
	for _, path := range []string{"data/images/w/gate.png", "https://example.com/gate.png", "assets/gate.png"} {
		out := markdown.ToHTML("Text.\n\n![The gate]("+path+")", markdown.AllImages)
		if !strings.Contains(out, fmt.Sprintf(`<img src="%s" alt="The gate" />`, path)) {
			t.Errorf("%s: %s", path, out)
		}
	}
}

func TestNoImageShowsInOtherText(t *testing.T) {
	t.Parallel()
	for _, path := range []string{"https://example.com/a.png", "data/images/w/a.png"} {
		out := markdown.ToHTML("Before.\n\n!["+"Alt]("+path+")\n\nAfter.", markdown.NoImages)
		if out != "<p>Before.</p>\n<p>After.</p>\n" {
			t.Errorf("%s: %q", path, out)
		}
	}
}

func TestADroppedImageKeepsTheWordsOnTheirLine(t *testing.T) {
	t.Parallel()
	out := markdown.ToHTML("Before.\n\n![Alt](data/images/w/a.png)\n\nWords ![Alt](data/images/w/a.png) here.", markdown.NoImages)
	if out != "<p>Before.</p>\n<p>Words  here.</p>\n" {
		t.Fatalf("%q", out)
	}
}

func TestADroppedImageLeavesNoDanglingLineBreak(t *testing.T) {
	t.Parallel()
	out := markdown.ToHTML("Line one\n![a](x.png)\n![b](y.png)", markdown.NoImages)
	if out != "<p>Line one</p>\n" {
		t.Fatalf("%q", out)
	}
}

func TestALinkShowsOnlyForAWebAddressAndOtherwiseKeepsItsWords(t *testing.T) {
	t.Parallel()
	for _, address := range []string{
		"javascript:alert(document.domain)", "JAVASCRIPT:alert(1)", "JaVaScRiPt:alert(1)", "< javascript:alert(1)>",
		"vbscript:msgbox(1)", "data:text/html,<script>alert(1)</script>", "/games/1/delete", "#top",
	} {
		for _, images := range []markdown.Images{markdown.AllImages, markdown.NoImages} {
			out := markdown.ToHTML(fmt.Sprintf("[Open the ledger](%s) now.", address), images)
			if out != "<p>Open the ledger now.</p>\n" {
				t.Errorf("%s: %q", address, out)
			}
		}
	}
	if out := markdown.ToHTML("Go <javascript:alert(1)> now.", markdown.AllImages); strings.Contains(out, "<a") {
		t.Errorf("an autolink to a script is no link: %s", out)
	}
}

func TestALinkToAWebAddressShowsWhateverTheCaseOfItsScheme(t *testing.T) {
	t.Parallel()
	for _, address := range []string{"http://example.com/a", "https://example.com/a", "HTTPS://Example.com/a"} {
		out := markdown.ToHTML("[The ledger]("+address+")", markdown.NoImages)
		if out != fmt.Sprintf("<p><a href=\"%s\">The ledger</a></p>\n", address) {
			t.Errorf("%s: %q", address, out)
		}
	}
}

func TestALinkOrPictureInRawHTMLShowsAsText(t *testing.T) {
	t.Parallel()
	out := markdown.ToHTML("<a href=\"javascript:alert(document.domain)\">Open the ledger</a>\n\n<img src=\"http://127.0.0.1:39111/track.png?leak=story\" alt=\"map\" />", markdown.NoImages)
	if strings.Contains(out, "<a ") || strings.Contains(out, "<img") ||
		!strings.Contains(out, "&lt;a href=") || !strings.Contains(out, "&lt;img src=") {
		t.Fatal(out)
	}
}

func TestToInlineHTMLKeepsInlineFormattingAndDropsParagraphs(t *testing.T) {
	t.Parallel()
	if got := markdown.ToInlineHTML("Open **the** \"gate\"\n\nNow."); got != "Open <strong>the</strong> <q>gate</q> Now." {
		t.Fatalf("%q", got)
	}
	if got := markdown.ToInlineHTML("Ask *Mrs. R.* about the <b>ledger</b> [here](https://example.com/a) ![map](map.png)"); got != "Ask <em>Mrs. R.</em> about the &lt;b&gt;ledger&lt;/b&gt; here" {
		t.Fatalf("%q", got)
	}
	if got := markdown.ToInlineHTML("# Title\n\n- one\n- two\n\n> quoted"); got != "Title one two quoted" {
		t.Fatalf("%q", got)
	}
	if got := strings.Join(strings.Fields(markdown.ToInlineHTML("One,  \ntwo")), " "); got != "One, two" {
		t.Fatalf("%q", got)
	}
}

func TestToInlineHTMLSanitizesRawHTMLBlocksAndLinks(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "raw script inline",
			src:  `Look <script>alert(1)</script> now`,
			want: `Look &lt;script&gt;alert(1)&lt;/script&gt; now`,
		},
		{
			name: "html block",
			src:  "<div><b>alert</b></div>\n\nNext",
			want: "&lt;div&gt;&lt;b&gt;alert&lt;/b&gt;&lt;/div&gt; Next",
		},
		{
			name: "fenced code block",
			src:  "```go\nfmt.Println(\"<x>\")\n```",
			want: `fmt.Println("&lt;x&gt;")`,
		},
		{
			name: "autolink web and script",
			src:  "Go <https://example.com/a> and <javascript:alert(1)> now",
			want: "Go https://example.com/a and javascript:alert(1) now",
		},
		{
			name: "javascript links",
			src:  "[Open](javascript:alert(1)) or [Run](JAVASCRIPT:alert(document.domain))",
			want: "Open or Run",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := markdown.ToInlineHTML(tc.src)
			if got != tc.want {
				t.Fatalf("got  %q\nwant %q", got, tc.want)
			}
			for _, bad := range []string{"<script", "<div", "<pre", "<code", "<a ", "<p>"} {
				if strings.Contains(strings.ToLower(got), bad) {
					t.Errorf("output contains %q: %q", bad, got)
				}
			}
		})
	}
}

func TestIndentedCodeBlockEscapesHTMLAndKeepsQuotes(t *testing.T) {
	t.Parallel()
	out := markdown.ToHTML("    fmt.Println(\"<x & y>\")", markdown.NoImages)
	want := "<pre><code>fmt.Println(\"&lt;x &amp; y&gt;\")\n</code></pre>\n"
	if out != want {
		t.Fatalf("got  %q\nwant %q", out, want)
	}
}

func TestCodeSpanSoftLineBreakBecomesSpace(t *testing.T) {
	t.Parallel()
	out := markdown.ToHTML("`\"<a & b>\"\nnext`", markdown.NoImages)
	want := "<p><code>\"&lt;a &amp; b&gt;\" next</code></p>\n"
	if out != want {
		t.Fatalf("got  %q\nwant %q", out, want)
	}
	inline := markdown.ToInlineHTML("`\"<a & b>\"\nnext`")
	wantInline := "<code>\"&lt;a &amp; b&gt;\" next</code>"
	if inline != wantInline {
		t.Fatalf("inline got  %q\nwant %q", inline, wantInline)
	}
}
