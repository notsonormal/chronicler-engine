package guardrails

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// A test names the scenario it covers on the line above it:
//
//	// [docs/specs/actions.md] SCENARIO: 12
//	func TestSendStartsAJob(t *testing.T) {
//
// The test follows within five lines, and has one tag. It covers the whole scenario, so a note
// that says PARTIAL between the two is a problem.

var (
	scenarioHeading = regexp.MustCompile(`^#{1,6}\s+Scenario\s+(\d+):`)
	scenarioMention = regexp.MustCompile(`(?i)Scenarios?\s+\d+`)
	tagComment      = regexp.MustCompile(`^\s*//\s*\[([^\]]+)\]\s*SCENARIO:\s*(\d+)\s*$`)
	goTest          = regexp.MustCompile(`^func\s+(Test\w*)\(`)
	tsTest          = regexp.MustCompile(`^\s*test\(`)
)

const tagLookahead = 5

// layoutChecks need no tag, because no spec describes how the shared stylesheet draws the page.
const layoutChecks = browserDir + "layout.spec.ts"

const (
	browserDir   = "tests/browser/"
	scenariosDir = "internal/scenarios/"
)

type Skip struct {
	Spec     string
	Scenario string
	Reason   string
}

type CoverageInput struct {
	Specs map[string]string
	Tests map[string]string
	Skips []Skip
}

type Coverage struct {
	Problems []string
	Declared int
	Tagged   int
	Skipped  map[string]int
}

func (c Coverage) Summary() string {
	var reasons []string
	for reason, n := range c.Skipped {
		reasons = append(reasons, fmt.Sprintf("%d skipped: %s", n, reason))
	}
	sort.Strings(reasons)
	return fmt.Sprintf("%d declared, %d tagged; %s", c.Declared, c.Tagged, strings.Join(reasons, "; "))
}

type tag struct {
	file       string
	line       int
	spec, id   string
	anchorLine int
	partial    bool
}

type testFile struct {
	tags  []tag
	tests []testAnchor
}

type testAnchor struct {
	line int
	name string
}

func scanTestFile(path, text string) testFile {
	isTS := strings.HasSuffix(path, ".ts")
	lines := strings.Split(text, "\n")
	var tf testFile
	anchorAt := func(i int) (string, bool) {
		if isTS {
			return "test", tsTest.MatchString(lines[i])
		}
		if m := goTest.FindStringSubmatch(lines[i]); m != nil {
			return m[1], true
		}
		return "", false
	}
	for i, line := range lines {
		if name, ok := anchorAt(i); ok {
			tf.tests = append(tf.tests, testAnchor{line: i + 1, name: name})
		}
		m := tagComment.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		partial := false
		for j := i + 1; j < len(lines) && j <= i+tagLookahead; j++ {
			if _, ok := anchorAt(j); ok {
				tf.tags = append(tf.tags, tag{file: path, line: i + 1, spec: m[1], id: m[2], anchorLine: j + 1, partial: partial})
				break
			}
			partial = partial || strings.Contains(lines[j], "PARTIAL")
		}
	}
	return tf
}

func CheckCoverage(in CoverageInput) Coverage {
	cov := Coverage{Skipped: map[string]int{}}
	problem := func(format string, args ...any) { cov.Problems = append(cov.Problems, fmt.Sprintf(format, args...)) }

	declared := map[string]map[string]bool{} // spec -> ids
	for spec, text := range in.Specs {
		declared[spec] = map[string]bool{}
		lines := map[string][]int{}
		for i, line := range strings.Split(text, "\n") {
			if m := scenarioHeading.FindStringSubmatch(line); m != nil {
				declared[spec][m[1]] = true
				lines[m[1]] = append(lines[m[1]], i+1)
			}
		}
		for id, at := range lines {
			if len(at) > 1 {
				problem("%s declares scenario %s more than once, at lines %v", spec, id, at)
			}
		}
		cov.Declared += len(declared[spec])
	}

	tagged := map[string]map[string][]tag{} // spec -> id -> tags
	var paths []string
	for path := range in.Tests {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		tf := scanTestFile(path, in.Tests[path])
		inBrowser := strings.HasPrefix(path, browserDir)
		tagsOf := map[int][]tag{}
		for _, t := range tf.tags {
			tagsOf[t.anchorLine] = append(tagsOf[t.anchorLine], t)
			if _, known := declared[t.spec]; !known || !declared[t.spec][t.id] {
				problem("%s:%d tags scenario %s of %s, which no spec declares", t.file, t.line, t.id, t.spec)
				continue
			}
			if t.partial {
				problem("%s:%d covers scenario %s of %s only in part: finish the test, or take out of the scenario what another tagged test covers",
					t.file, t.line, t.id, t.spec)
			}
			isBrowserSpec := strings.HasPrefix(baseName(t.spec), "browser_")
			switch {
			case isBrowserSpec && !inBrowser:
				problem("%s:%d tags a browser_* spec from outside %s", t.file, t.line, browserDir)
			case !isBrowserSpec && inBrowser:
				problem("%s:%d tags a non-browser_* spec from %s", t.file, t.line, browserDir)
			}
			if tagged[t.spec] == nil {
				tagged[t.spec] = map[string][]tag{}
			}
			tagged[t.spec][t.id] = append(tagged[t.spec][t.id], t)
		}
		for anchor, tags := range tagsOf {
			if len(tags) > 1 {
				problem("%s:%d carries %d tags: a test has one tag", path, anchor, len(tags))
			}
		}
		if (strings.HasPrefix(path, scenariosDir) && !isScenarioInvariantFile(path)) || (inBrowser && path != layoutChecks) {
			for _, test := range tf.tests {
				if len(tagsOf[test.line]) == 0 && test.name != "TestMain" {
					problem("%s:%d %s has no SCENARIO tag", path, test.line, test.name)
				}
			}
		}
	}
	for _, ids := range tagged {
		for range ids {
			cov.Tagged++
		}
	}

	skipped := map[string]map[string]string{} // spec -> id -> reason
	wholeFile := map[string]string{}
	seen := map[[2]string]bool{}
	for _, skip := range in.Skips {
		key := [2]string{skip.Spec, skip.Scenario}
		switch {
		case strings.TrimSpace(skip.Reason) == "":
			problem("the skip of %s %s has no reason", skip.Spec, skip.Scenario)
		case declared[skip.Spec] == nil:
			problem("the skip of %s names a spec file that does not exist", skip.Spec)
		case skip.Scenario != "" && !declared[skip.Spec][skip.Scenario]:
			problem("the skip of %s names scenario %s, which the spec does not declare", skip.Spec, skip.Scenario)
		case skip.Scenario != "" && len(tagged[skip.Spec][skip.Scenario]) > 0:
			problem("the skip of scenario %s of %s is stale: a test covers it", skip.Scenario, skip.Spec)
		case seen[key]:
			problem("the skip of %s %s is listed twice", skip.Spec, skip.Scenario)
		default:
			seen[key] = true
			if skip.Scenario == "" {
				wholeFile[skip.Spec] = skip.Reason
			} else {
				if skipped[skip.Spec] == nil {
					skipped[skip.Spec] = map[string]string{}
				}
				skipped[skip.Spec][skip.Scenario] = skip.Reason
			}
		}
	}
	specs := make([]string, 0, len(declared))
	for spec := range declared {
		specs = append(specs, spec)
	}
	sort.Strings(specs)
	for _, spec := range specs {
		ids := make([]string, 0, len(declared[spec]))
		for id := range declared[spec] {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		left := 0
		for _, id := range ids {
			switch {
			case len(tagged[spec][id]) > 0:
			case skipped[spec][id] != "":
				cov.Skipped[skipped[spec][id]]++
			case wholeFile[spec] != "":
				cov.Skipped[wholeFile[spec]]++
				left++
			default:
				problem("scenario %s of %s has no test and no skip", id, spec)
			}
		}
		if wholeFile[spec] != "" && left == 0 {
			problem("the skip of %s is stale: a test covers every scenario of it", spec)
		}
	}
	return cov
}

func isScenarioInvariantFile(path string) bool {
	rest, ok := strings.CutPrefix(path, scenariosDir)
	return ok && !strings.Contains(rest, "/") && strings.HasPrefix(rest, "invariants_") && strings.HasSuffix(rest, "_test.go")
}

func baseName(path string) string {
	if i := strings.LastIndex(path, "/"); i >= 0 {
		return path[i+1:]
	}
	return path
}

// A spec heading is a declaration rather than a reference, so CheckReferences skips it.
func CheckReferences(texts map[string]string, specFiles []string) []string {
	names := make([]string, len(specFiles))
	for i, spec := range specFiles {
		names[i] = baseName(spec)
	}
	var paths []string
	for path := range texts {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	var out []string
	for _, path := range paths {
		for i, line := range strings.Split(texts[path], "\n") {
			// The digit test is cheap and skips most lines.
			if !strings.ContainsAny(line, "0123456789") || !scenarioMention.MatchString(line) ||
				scenarioHeading.MatchString(line) || namesAny(line, names) {
				continue
			}
			out = append(out, fmt.Sprintf("%s:%d names a scenario and no spec file: %s", path, i+1, strings.TrimSpace(line)))
		}
	}
	return out
}

func namesAny(line string, names []string) bool {
	for _, name := range names {
		if strings.Contains(line, name) {
			return true
		}
	}
	return false
}
