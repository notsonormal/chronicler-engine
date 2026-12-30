package scenarios_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/assets"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

var (
	definedRe    = regexp.MustCompile(`<symbol id="([^"]+)"`)
	referencedRe = regexp.MustCompile(`<use href="#([^"]+)"`)
)

func ids(re *regexp.Regexp, body string) []string {
	var out []string
	for _, m := range re.FindAllStringSubmatch(body, -1) {
		out = append(out, m[1])
	}
	return out
}

// [docs/specs/dashboard.md] SCENARIO: 2
func TestTheShellDefinesEachReferencedIconOnce(t *testing.T) {
	t.Parallel()
	a := newFullApp(t)
	shell := a.Get("/").Body.String()
	defined := ids(definedRe, shell)
	if len(defined) == 0 || !slices.Contains(defined, "i-pencil") {
		t.Fatalf("the shell defines %v", defined)
	}
	distinct := slices.Clone(defined)
	slices.Sort(distinct)
	if len(slices.Compact(distinct)) != len(defined) {
		t.Errorf("an icon is defined twice: %v", defined)
	}
	for _, icon := range ids(referencedRe, shell) {
		if !slices.Contains(defined, icon) {
			t.Errorf("the shell references %s and does not define it", icon)
		}
	}
	parts := a.eachPart()
	for _, part := range []string{"story-log", "games"} {
		if len(ids(referencedRe, parts[part])) == 0 {
			t.Errorf("the part %s shows no icon", part)
		}
	}
	for part, html := range parts {
		for _, icon := range ids(referencedRe, html) {
			if !slices.Contains(defined, icon) {
				t.Errorf("the part %s references %s and the shell does not define it", part, icon)
			}
		}
	}
}

// [docs/specs/dashboard.md] SCENARIO: 26
func TestTheShellExposesAMainLandmarkAndALabelledCommandInput(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithAssets(assets.Files))
	rec := a.Get("/")
	shell := rec.Body.String()
	if rec.Code != 200 {
		t.Fatalf("%d", rec.Code)
	}
	if !regexp.MustCompile(`<a class="skip-link" href="#main-content"`).MatchString(shell) ||
		!regexp.MustCompile(`<main id="main-content"`).MatchString(shell) {
		t.Error("the skip link or its target is missing")
	}
	label := regexp.MustCompile(`<label[^>]*for="command-input"[^>]*>\s*([^<]*?)\s*</label>`).FindStringSubmatch(shell)
	if label == nil || label[1] != "Action" {
		t.Fatalf("the label of the command input: %q", label)
	}
	placeholder := regexp.MustCompile(`(?s)<input[^>]*id="command-input"[^>]*placeholder="([^"]*)"`).FindStringSubmatch(shell)
	if placeholder == nil || placeholder[1] == label[1] {
		t.Errorf("the placeholder %q is the label", placeholder)
	}
}

// [docs/specs/dashboard.md] SCENARIO: 27
func TestEachStaticFileOfTheShellRevalidatesAndAnUnchangedFileAnswers304(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithAssets(assets.Files))
	for _, path := range []string{"/assets/styles.css", "/styles.css"} {
		first := a.Get(path)
		modified := first.Header().Get("Last-Modified")
		if first.Code != 200 || first.Header().Get("Cache-Control") != "no-cache" || modified == "" {
			t.Errorf("%s: %d %v", path, first.Code, first.Header())
		}
		again := a.Get(path, "If-Modified-Since", modified)
		if again.Code != 304 || again.Header().Get("Cache-Control") != "no-cache" {
			t.Errorf("%s again: %d %v", path, again.Code, again.Header())
		}
	}
	for _, path := range []string{"/assets/not-a-file.css", "/not-a-file.css"} {
		rec := a.Get(path)
		if rec.Code != 404 || rec.Header().Get("Cache-Control") != "no-cache" {
			t.Errorf("%s: %d %v", path, rec.Code, rec.Header())
		}
	}
	if !strings.Contains(a.Get("/assets/styles.css").Header().Get("Content-Type"), "css") {
		t.Error("the style sheet is not served as CSS")
	}
}
