package guardrails

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

const (
	browserSupport   = browserDir + "support/"
	browserConstants = browserSupport + "chromium.ts"
)

var (
	// layoutRead is what reads the size, place or scroll of an element.
	layoutRead = regexp.MustCompile(`\b(boundingBox|getBoundingClientRect|(?:client|offset|scroll)(?:Width|Height|Top|Left)|inner(?:Width|Height)|elementFromPoint|toBeInViewport)\b`)
	// tsStart is the first line of a top-level declaration or test.
	tsStart = regexp.MustCompile(`^(?:export )?(?:(?:async )?function|const|let|interface|type|class) +(\w+)|^test(?:\.\w+)*\(`)
	// tsTag captures the constant of a test: the argument between its title and its body.
	tsTag = regexp.MustCompile("^test(?:\\.\\w+)*\\(\\s*(?:\"(?:[^\"\\\\]|\\\\.)*\"|'(?:[^'\\\\]|\\\\.)*'|`(?:[^`\\\\]|\\\\.)*`),\\s*(\\w+),")
	// chromiumConstant is one constant of support/chromium.ts.
	chromiumConstant = regexp.MustCompile(`(?m)^export const (\w+) = chromium;`)
)

// tsBlock is a top-level declaration of a TypeScript file, or a test. A test has no name.
type tsBlock struct {
	name string
	line int
	code string // without the lines that are only comment
}

// CheckLayoutTags returns each browser test that reads layout and has no constant of
// support/chromium.ts, so that it would run on Lightpanda, whose layout is a rough model.
// sources maps a path from the repo root to the text of a TypeScript file.
//
// A test also reads layout when it uses a helper that does: a top-level function or constant of
// its own file or of support/, at any depth. The files are read as text, so the rule rests on
// their format: each declaration and each test starts at the first column.
func CheckLayoutTags(sources map[string]string) []string {
	constants := map[string]bool{}
	for _, found := range chromiumConstant.FindAllStringSubmatch(sources[browserConstants], -1) {
		constants[found[1]] = true
	}
	var support []tsBlock
	for _, path := range slices.Sorted(maps.Keys(sources)) {
		if strings.HasPrefix(path, browserSupport) {
			support = append(support, tsBlocks(sources[path])...)
		}
	}
	var out []string
	tests := 0
	for _, path := range slices.Sorted(maps.Keys(sources)) {
		if !strings.HasSuffix(path, ".spec.ts") {
			continue
		}
		blocks := tsBlocks(sources[path])
		helpers := layoutHelpers(slices.Concat(support, blocks))
		for _, b := range blocks {
			if b.name != "" {
				continue
			}
			tests++
			what := readsLayout(b.code, helpers)
			if tag := tsTag.FindStringSubmatch(b.code); what != "" && (tag == nil || !constants[tag[1]]) {
				out = append(out, fmt.Sprintf("%s:%d: the test reads layout (%s) and has no constant of support/chromium.ts, such as needsLayout", path, b.line, what))
			}
		}
	}
	if tests == 0 {
		out = append(out, "no browser test found: the check read nothing")
	}
	return out
}

func tsBlocks(text string) []tsBlock {
	var out []tsBlock
	for i, line := range strings.Split(text, "\n") {
		if found := tsStart.FindStringSubmatch(line); found != nil {
			out = append(out, tsBlock{name: found[1], line: i + 1})
		}
		trimmed := strings.TrimSpace(line)
		if len(out) == 0 || strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "/*") || strings.HasPrefix(trimmed, "*") {
			continue
		}
		// A type names fields and reads nothing.
		if b := &out[len(out)-1]; !strings.Contains(b.code, "interface "+b.name) && !strings.Contains(b.code, "type "+b.name) {
			b.code += line + "\n"
		}
	}
	return out
}

// layoutHelpers gives the names of the declarations that read layout, also through each other.
func layoutHelpers(blocks []tsBlock) map[string]*regexp.Regexp {
	helpers := map[string]*regexp.Regexp{}
	for grew := true; grew; {
		grew = false
		for _, b := range blocks {
			if b.name != "" && helpers[b.name] == nil && readsLayout(b.code, helpers) != "" {
				// A use of the name, not a field of the same name.
				helpers[b.name] = regexp.MustCompile(`(?:^|[^.\w])` + b.name + `\b`)
				grew = true
			}
		}
	}
	return helpers
}

// readsLayout names what in the code reads layout, or gives "".
func readsLayout(code string, helpers map[string]*regexp.Regexp) string {
	if found := layoutRead.FindString(code); found != "" {
		return found
	}
	for _, name := range slices.Sorted(maps.Keys(helpers)) {
		if helpers[name].MatchString(code) {
			return name
		}
	}
	return ""
}
