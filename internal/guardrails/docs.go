package guardrails

import (
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
)

var (
	inlineLink       = regexp.MustCompile(`\]\(\s*<?([^)\s]+)`)
	linkDefinition   = regexp.MustCompile(`^\s*\[[^\]]+\]:\s*(\S+)`)
	referencesTitle  = regexp.MustCompile(`^##\s+Document References\s*$`)
	docPath          = regexp.MustCompile(`^[\w./-]+\.md(#[\w-]*)?$`)
	sectionOfDoc     = regexp.MustCompile(`\.md\b.*§`)
	repoPath         = regexp.MustCompile(`(?:^|[^\w/.-])(?:\./)?((?:internal|cmd|scripts|docs|data|models|tests)/[A-Za-z0-9_][A-Za-z0-9_./-]*)`)
	knownFile        = regexp.MustCompile(`\.(?:go|mod|sum|py|sh|js|mjs|ts|json|toml|yaml|yml|html|css|md|txt|tla|cfg|png|jpg|webp|svg|zip|sqlite)$`)
	lineCitation     = regexp.MustCompile("`[^`\\s]*\\.(?:go|py|js|mjs|ts|html|css|toml|json):[0-9][0-9,:-]*`")
	scenarioCitation = regexp.MustCompile(`(?i)\bscenarios?\s+\d+\b`)
	headingLine      = regexp.MustCompile(`^#{1,6}\s+(.*?)\s*$`)
	whyHeading       = regexp.MustCompile(`^Why\b`)
)

// CheckDocs holds the rules of the markdown files. files maps each path from the root to its
// text, and exists answers for a path from the root.
//
//   - docs/reference/ and docs/explanation/ name other docs only under `## Document References`,
//     and cite no scenario number.
//   - docs/explanation/ has no heading that starts "Why" or ends "?".
//   - Those two folders and the files at the root cite no `file:line`.
//   - Every file: a relative link to a .md file and a repo path in backticks name what exists.
//
// A fenced code block is free of all of them.
func CheckDocs(files map[string]string, exists func(string) bool) []string {
	var out []string
	for _, name := range slices.Sorted(maps.Keys(files)) {
		dir := path.Dir(name)
		explanation := dir == "docs/explanation"
		standing := explanation || dir == "docs/reference"
		inBody := true
		lines, unclosed := markdownLines(files[name])
		if unclosed != 0 {
			out = append(out, fmt.Sprintf("%s:%d: no line closes the code block, so no rule reads the rest", name, unclosed))
		}
		for _, line := range lines {
			if line.kind != mdProse {
				continue
			}
			problem := func(format string, args ...any) {
				out = append(out, fmt.Sprintf("%s:%d: ", name, line.n)+fmt.Sprintf(format, args...))
			}
			spans, rest := splitCode(line.text)
			links := docLinks(rest)
			if referencesTitle.MatchString(line.text) {
				inBody = false
			}
			for _, link := range links {
				target := path.Join(dir, link)
				if strings.HasPrefix(link, "/") {
					target = path.Clean(strings.TrimPrefix(link, "/"))
				}
				if !isPattern(link) && !inRepo(target, exists) {
					problem("the link to %s is dead", link)
				}
			}
			for _, span := range spans {
				for _, missing := range deadPaths(span, dir, exists) {
					problem("`%s` does not exist", missing)
				}
			}
			if standing && inBody {
				found := false
				for _, link := range links {
					found = true
					problem("the link to %s belongs under ## Document References", link)
				}
				for _, span := range spans {
					if docPath.MatchString(span) && !isPattern(span) {
						found = true
						problem("`%s` belongs under ## Document References", span)
					}
				}
				if !found && sectionOfDoc.MatchString(line.text) {
					problem("a §Section mention of a doc belongs under ## Document References")
				}
			}
			if standing || dir == "." {
				for _, cited := range lineCitation.FindAllString(line.text, -1) {
					problem("%s cites a line number, which goes stale: name the symbol", cited)
				}
			}
			if standing {
				for _, cited := range scenarioCitation.FindAllString(line.text, -1) {
					problem("%q cites a scenario number, which goes stale: state the behaviour", cited)
				}
			}
			if m := headingLine.FindStringSubmatch(line.text); explanation && m != nil &&
				(whyHeading.MatchString(m[1]) || strings.HasSuffix(m[1], "?")) {
				problem("the heading %q is a defence: name what the section explains", m[1])
			}
		}
	}
	return out
}

// docLinks are the relative links of a line to markdown files, without their anchors.
func docLinks(line string) []string {
	found := inlineLink.FindAllStringSubmatch(line, -1)
	if m := linkDefinition.FindStringSubmatch(line); m != nil {
		found = append(found, m)
	}
	var out []string
	for _, m := range found {
		target, _, _ := strings.Cut(strings.TrimSuffix(m[1], ">"), "#")
		if strings.HasSuffix(target, ".md") && !strings.Contains(target, "://") && !strings.HasPrefix(target, "mailto:") {
			out = append(out, target)
		}
	}
	return out
}

// isPattern says that a word names a family of paths and not one of them.
func isPattern(word string) bool {
	return strings.ContainsAny(word, "*<>{}…") || strings.Contains(word, "...")
}

func inRepo(target string, exists func(string) bool) bool {
	return target != ".." && !strings.HasPrefix(target, "../") && exists(target)
}

// deadPaths are the repo paths of a code span that exist neither from the root nor from the
// folder of the file.
func deadPaths(span, dir string, exists func(string) bool) []string {
	found := func(target string) bool {
		return inRepo(path.Clean(target), exists) || inRepo(path.Join(dir, target), exists)
	}
	var out []string
	for word := range strings.FieldsSeq(span) {
		// A family of packages ends in ..., so the trim comes after.
		if isPattern(word) || strings.Contains(strings.TrimRight(word, ":"), ":") {
			continue
		}
		word = strings.TrimRight(word, ".,;:)")
		for _, m := range repoPath.FindAllStringSubmatch(word, -1) {
			target := strings.TrimRight(m[1], ".")
			// A trailing _ or - is the start of a name.
			if strings.HasSuffix(target, "_") || strings.HasSuffix(target, "-") {
				continue
			}
			// internal/x.Type.method is a symbol of the package internal/x.
			folder, last := path.Split(target)
			pkg, _, symbol := strings.Cut(last, ".")
			if !found(target) && (!symbol || knownFile.MatchString(last) || !found(folder+pkg)) {
				out = append(out, target)
			}
		}
	}
	return out
}

var (
	verbRoute = regexp.MustCompile("\\b(GET|HEAD|POST|PUT|PATCH|DELETE)\\s+[`\"']?(/[^\\s`\"'|]*)")
	// A path with no verb is a route claim only where it starts a code span or a line.
	bareRoute = regexp.MustCompile("(?:^\\s*(?:[-*]\\s+)?|`)(/[^\\s`\"'|]*)")
)

type docRoute struct {
	method string
	parts  []string
}

// CheckDocRoutes finds the HTTP routes that a text names and the server does not have. routes are
// ServeMux patterns with their methods, such as "POST /games/{id}/switch". A path after an HTTP
// verb is always checked. A path alone is checked when a route starts with its first segment.
// Code blocks count, because specs and diagrams name routes in them.
func CheckDocRoutes(files map[string]string, routes []string) []string {
	var table []docRoute
	firsts := map[string]bool{}
	for _, route := range routes {
		method, pattern, _ := strings.Cut(route, " ")
		parts := strings.Split(strings.TrimPrefix(pattern, "/"), "/")
		table = append(table, docRoute{method, parts})
		if first := parts[0]; first != "" && !strings.HasPrefix(first, "{") {
			firsts[first] = true
		}
	}
	var out []string
	for _, name := range slices.Sorted(maps.Keys(files)) {
		for i, line := range strings.Split(files[name], "\n") {
			verbAt := map[int]bool{}
			check := func(method string, from int) {
				route, ok := routeLiteral(line[from:])
				if !ok {
					return
				}
				parts := strings.Split(route[1:], "/")
				if method == "" && !firsts[parts[0]] {
					return
				}
				if !slices.ContainsFunc(table, func(r docRoute) bool { return r.matches(method, parts) }) {
					out = append(out, fmt.Sprintf("%s:%d: the server has no route %s",
						name, i+1, strings.TrimSpace(method+" "+route)))
				}
			}
			for _, m := range verbRoute.FindAllStringSubmatchIndex(line, -1) {
				verbAt[m[4]] = true
				check(line[m[2]:m[3]], m[4])
			}
			for _, m := range bareRoute.FindAllStringSubmatchIndex(line, -1) {
				if !verbAt[m[2]] {
					check("", m[2])
				}
			}
		}
	}
	return out
}

// routeLiteral reads the path at the start of text, without its query. It answers false for a
// family of paths: a trailing slash, *, ..., a <placeholder>, or a {name} that a space cuts.
func routeLiteral(text string) (string, bool) {
	if end := strings.IndexAny(text, " \t\r`\"'|"); end >= 0 {
		text = text[:end]
	}
	text, _, query := strings.Cut(text, "?")
	text, _, _ = strings.Cut(text, "#")
	if !query {
		if trimmed := strings.TrimRight(text, ".,;:)]!"); !strings.HasPrefix(text[len(trimmed):], "...") {
			text = trimmed
		}
	}
	family := strings.ContainsAny(text, "*<…") || strings.Contains(text, "...") ||
		text != "/" && strings.HasSuffix(text, "/") || strings.Count(text, "{") != strings.Count(text, "}")
	return text, !family && text != ""
}

func (r docRoute) matches(method string, parts []string) bool {
	if method == "HEAD" {
		method = "GET"
	}
	if method != "" && method != r.method {
		return false
	}
	for i, want := range r.parts {
		switch {
		case want == "{$}":
			return i == len(parts)-1 && parts[i] == ""
		case want == "" && i == len(r.parts)-1: // a subtree pattern, such as /data/images/
			return i < len(parts)
		case strings.HasSuffix(want, "...}"):
			// The root wildcard serves the static files, so it covers a file name only.
			if i == 0 {
				return len(parts) == 1 && strings.Contains(parts[0], ".")
			}
			return i < len(parts)
		case i >= len(parts) || parts[i] == "":
			return false
		case !strings.HasPrefix(want, "{") && want != parts[i]:
			return false
		}
	}
	return len(parts) == len(r.parts)
}
