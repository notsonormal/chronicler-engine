package guardrails

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/testkit/pages"
)

var (
	variableUse = regexp.MustCompile(`\bvar\(\s*(--[A-Za-z0-9_-]+)`)
	styleSets   = regexp.MustCompile(`(?:^|[{;\s])(--[A-Za-z0-9_-]+)\s*:`)
	scriptSets  = regexp.MustCompile("\\bsetProperty\\(\\s*[\"'`](--[A-Za-z0-9_-]+)")
	cssComment  = regexp.MustCompile(`(?s)/\*.*?\*/`)
)

// CheckVariables returns one line per `var(--name)` that no stylesheet and no script of the
// page defines. The browser drops such a declaration without a word.
func CheckVariables(files pages.Files) []string {
	defined := map[string]bool{}
	users := map[string]string{}
	maps.Copy(users, files.Shell)
	maps.Copy(users, files.Templates)
	for path, style := range files.Styles {
		users[path] = cssComment.ReplaceAllStringFunc(style, func(found string) string {
			return strings.Repeat("\n", strings.Count(found, "\n"))
		})
		for _, found := range styleSets.FindAllStringSubmatch(users[path], -1) {
			defined[found[1]] = true
		}
	}
	for path, script := range files.Scripts {
		users[path] = pages.WithoutComments(script)
		for _, found := range scriptSets.FindAllStringSubmatch(users[path], -1) {
			defined[found[1]] = true
		}
	}
	var out []string
	uses := 0
	for _, path := range slices.Sorted(maps.Keys(users)) {
		for _, found := range variableUse.FindAllStringSubmatchIndex(users[path], -1) {
			uses++
			if name := users[path][found[2]:found[3]]; !defined[name] {
				out = append(out, fmt.Sprintf("%s:%d: var(%s) is defined nowhere", path, pages.Line(users[path], found[0]), name))
			}
		}
	}
	if uses == 0 || len(defined) == 0 {
		out = append(out, "found no var(--name) or no definition: the check would read nothing")
	}
	return out
}
