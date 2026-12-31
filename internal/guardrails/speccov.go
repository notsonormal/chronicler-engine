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
// The test follows within five lines, and has one tag.

var (
	scenarioHeading = regexp.MustCompile(`^#{1,6}\s+Scenario\s+(\d+):`)
	scenarioMention = regexp.MustCompile(`(?i)\bscenarios?\s+\d+\b`)
	tagComment      = regexp.MustCompile(`^\s*//\s*\[([^\]]+)\]\s*SCENARIO:\s*(\d+)\s*$`)
	goTest          = regexp.MustCompile(`^func\s+(Test\w*)\(`)
	tsTest          = regexp.MustCompile(`^\s*test\(`)
	tsDisabledTest  = regexp.MustCompile(`^\s*(test(?:\.describe)?(?:\.(?:serial|parallel))*\.(?:skip|fixme|only))\(`)
)

const tagLookahead = 5

// layoutChecks need no tag, because no spec describes how the shared stylesheet draws the page.
const layoutChecks = browserDir + "layout.spec.ts"

const (
	browserDir   = "tests/browser/"
	scenariosDir = "internal/scenarios/"
	bootstrapDir = "internal/bootstrap/"
)

type CoverageInput struct {
	Specs map[string]string
	Tests map[string]string
}

type Coverage struct {
	Problems []string
	Declared int
	Tagged   int
}

func (c Coverage) Summary() string {
	return fmt.Sprintf("%d declared, %d tagged", c.Declared, c.Tagged)
}

type tag struct {
	file       string
	line       int
	spec, id   string
	anchorLine int
}

type disabledTest struct {
	line int
	call string
}

type testFile struct {
	tags     []tag
	tests    []testAnchor
	disabled []disabledTest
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
		if isTS {
			if m := tsDisabledTest.FindStringSubmatch(line); m != nil {
				tf.disabled = append(tf.disabled, disabledTest{line: i + 1, call: m[1]})
			}
		}
		if name, ok := anchorAt(i); ok {
			tf.tests = append(tf.tests, testAnchor{line: i + 1, name: name})
		}
		m := tagComment.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		for j := i + 1; j < len(lines) && j <= i+tagLookahead; j++ {
			if _, ok := anchorAt(j); ok {
				tf.tags = append(tf.tags, tag{file: path, line: i + 1, spec: m[1], id: m[2], anchorLine: j + 1})
				break
			}
		}
	}
	return tf
}

func CheckCoverage(in CoverageInput) Coverage {
	var cov Coverage
	problem := func(format string, args ...any) { cov.Problems = append(cov.Problems, fmt.Sprintf(format, args...)) }

	declared := map[string]map[string]bool{}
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

	tagged := map[string]map[string][]tag{}
	var paths []string
	for path := range in.Tests {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		tf := scanTestFile(path, in.Tests[path])
		inBrowser := strings.HasPrefix(path, browserDir)
		inScenarios := strings.HasPrefix(path, scenariosDir)
		inBootstrap := strings.HasPrefix(path, bootstrapDir)
		if inBrowser {
			for _, d := range tf.disabled {
				problem("%s:%d uses %s: skipped, fixme, and focused browser tests are not allowed", path, d.line, d.call)
			}
		}
		tagsOf := map[int][]tag{}
		for _, t := range tf.tags {
			tagsOf[t.anchorLine] = append(tagsOf[t.anchorLine], t)
			if _, known := declared[t.spec]; !known || !declared[t.spec][t.id] {
				problem("%s:%d tags scenario %s of %s, which no spec declares", t.file, t.line, t.id, t.spec)
				continue
			}
			isBrowserSpec := strings.HasPrefix(baseName(t.spec), "browser_")
			switch {
			case isBrowserSpec && !inBrowser:
				problem("%s:%d tags a browser_* spec from outside %s", t.file, t.line, browserDir)
			case !isBrowserSpec && inBrowser:
				problem("%s:%d tags a non-browser_* spec from %s", t.file, t.line, browserDir)
			case !isBrowserSpec && !inScenarios && !inBootstrap:
				problem("%s:%d tags a non-browser_* spec from outside %s or %s", t.file, t.line, scenariosDir, bootstrapDir)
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
		if inBrowser && path != layoutChecks {
			for _, test := range tf.tests {
				if len(tagsOf[test.line]) == 0 {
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
		for _, id := range ids {
			switch tags := tagged[spec][id]; len(tags) {
			case 0:
				problem("scenario %s of %s has no test", id, spec)
			case 1:
			default:
				locs := make([]string, len(tags))
				for i, t := range tags {
					locs[i] = fmt.Sprintf("%s:%d", t.file, t.line)
				}
				problem("scenario %s of %s has %d tests (%s): one scenario, one test", id, spec, len(tags), strings.Join(locs, ", "))
			}
		}
	}
	return cov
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
