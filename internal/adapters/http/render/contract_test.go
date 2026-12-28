package render_test

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/render"
)

var (
	dataPartAttrRe = regexp.MustCompile(`data-part="([a-z-]+)"`)
	dataPartSelRe  = regexp.MustCompile(`\[data-part="([a-z-]+)"\]`)
)

func uniqueMatches(re *regexp.Regexp, text string) []string {
	seen := map[string]bool{}
	var out []string
	for _, m := range re.FindAllStringSubmatch(text, -1) {
		if !seen[m[1]] {
			seen[m[1]] = true
			out = append(out, m[1])
		}
	}
	sort.Strings(out)
	return out
}

func checkScreenPartParity(indexHTML string, jsFiles map[string]string, screenSpec string) []string {
	var problems []string
	htmlParts := uniqueMatches(dataPartAttrRe, indexHTML)
	known := slices.Clone(render.KnownParts)
	sort.Strings(known)
	if !slices.Equal(htmlParts, known) {
		problems = append(problems, fmt.Sprintf("assets/index.html data-part set %v differs from render.KnownParts %v", htmlParts, known))
	}
	for path, src := range jsFiles {
		for _, part := range uniqueMatches(dataPartSelRe, src) {
			if !render.IsKnownPart(part) {
				problems = append(problems, fmt.Sprintf("%s queries unknown data-part %q", path, part))
			}
		}
	}
	if line := regexp.MustCompile(`The part names are ([^.]*)\.`).FindStringSubmatch(screenSpec); line == nil {
		problems = append(problems, "docs/specs/screen.md has no line listing the part names")
	} else {
		var specParts []string
		for _, m := range regexp.MustCompile("`([a-z-]+)`").FindAllStringSubmatch(line[1], -1) {
			specParts = append(specParts, m[1])
		}
		if !slices.Equal(specParts, render.KnownParts) {
			problems = append(problems, fmt.Sprintf("docs/specs/screen.md parts %v differ from render.KnownParts %v", specParts, render.KnownParts))
		}
	}
	return problems
}

func TestScreenPartsMatchAssetsAndSpec(t *testing.T) {
	t.Parallel()
	const assetsDir = "../../../../assets"
	indexHTML, err := os.ReadFile(filepath.Join(assetsDir, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	screenSpec, err := os.ReadFile("../../../../docs/specs/screen.md")
	if err != nil {
		t.Fatal(err)
	}
	jsEntries, err := os.ReadDir(assetsDir)
	if err != nil {
		t.Fatal(err)
	}
	jsFiles := map[string]string{}
	for _, entry := range jsEntries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".js") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(assetsDir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		jsFiles["assets/"+entry.Name()] = string(raw)
	}
	for _, p := range checkScreenPartParity(string(indexHTML), jsFiles, string(screenSpec)) {
		t.Error(p)
	}
}
