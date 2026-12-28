package guardrails

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"

	"github.com/notsonormal/chronicler-engine/internal/testkit/pages"
)

// screenLoader is the one script that asks the server for data by hand.
const screenLoader = "assets/dashboard-screen.js"

var (
	fetchCall = regexp.MustCompile(`\bfetch\s*\(`)
	// goAction is one `{{...}}` of a Go template. Its group is the text between the braces.
	goAction = regexp.MustCompile(`(?s)\{\{-?\s*(.*?)\s*-?\}\}`)
)

// CheckPageRules returns one line per break of the rules of the page. files are the page
// files; handlers are the Go files that write the answers.
func CheckPageRules(files pages.Files, handlers []GoFile) []string {
	var out []string
	markup := map[string]string{}
	maps.Copy(markup, files.Shell)
	maps.Copy(markup, files.Templates)
	code := maps.Clone(markup)
	for path, script := range files.Scripts {
		code[path] = pages.WithoutComments(script)
	}
	loaderFetches := false
	for _, path := range slices.Sorted(maps.Keys(code)) {
		for i, line := range strings.Split(code[path], "\n") {
			if fetchCall.MatchString(line) {
				if path == screenLoader {
					loaderFetches = true
				} else {
					out = append(out, fmt.Sprintf("%s:%d: only %s calls fetch(: a second loader would not keep the drafts and the stamp", path, i+1, screenLoader))
				}
			}
			out = append(out, checkHtmxLine(path, i+1, line)...)
		}
	}
	if !loaderFetches {
		out = append(out, "found no fetch( in "+screenLoader+": the check would read nothing")
	}
	out = append(out, checkHandlerHeaders(handlers)...)
	out = append(out, checkDraftControls(files.Shell, files.Templates)...)
	return out
}

// bannedHeaders are the answers that change the page around the screen loader.
var bannedHeaders = []string{"HX-Retarget", "HX-Refresh"}

func checkHtmxLine(path string, line int, text string) []string {
	var out []string
	lower := strings.ToLower(text)
	if strings.Contains(lower, "hx-swap-oob") {
		out = append(out, fmt.Sprintf("%s:%d: no hx-swap-oob: the screen loader is the one that changes a second part", path, line))
	}
	for _, header := range bannedHeaders {
		if strings.Contains(lower, strings.ToLower(header)) {
			out = append(out, fmt.Sprintf("%s:%d: no %s: the screen loader decides what the page loads", path, line, header))
		}
	}
	return out
}

func checkHandlerHeaders(handlers []GoFile) []string {
	if len(handlers) == 0 {
		return []string{"found no handler file: the check would read nothing"}
	}
	var out []string
	fset := token.NewFileSet()
	for _, f := range handlers {
		parsed, err := parser.ParseFile(fset, f.Path, f.Source, 0)
		if err != nil {
			return append(out, err.Error())
		}
		ast.Inspect(parsed, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			value, err := strconv.Unquote(lit.Value)
			if err != nil {
				return true
			}
			for _, header := range bannedHeaders {
				if strings.Contains(strings.ToLower(value), strings.ToLower(header)) {
					out = append(out, fmt.Sprintf("%s:%d: no %s: the screen loader decides what the page loads", f.Path, fset.Position(lit.Pos()).Line, header))
				}
			}
			return true
		})
	}
	return out
}

// checkDraftControls refuses a control that holds unsaved typing in a part of the screen:
// the load of the part replaces what the player typed. The parts are the `data-part` elements
// of the shell, each filled by the template of its name.
func checkDraftControls(shell, templates map[string]string) []string {
	defs := map[string]string{}
	for _, path := range slices.Sorted(maps.Keys(templates)) {
		maps.Copy(defs, parseTemplateDefs(pages.WithoutTemplateComments(templates[path])))
	}
	var parts []string
	for _, path := range slices.Sorted(maps.Keys(shell)) {
		for _, t := range pages.Tokens(shell[path]) {
			if name, ok := t.Attr("data-part"); ok {
				parts = append(parts, name)
			}
		}
	}
	if len(parts) == 0 {
		return []string{"found no data-part in the shell: the check would read nothing"}
	}
	var out []string
	for _, part := range parts {
		body, ok := defs[part]
		if !ok {
			out = append(out, fmt.Sprintf("part %s: no template has its name, so the check cannot read it", part))
			continue
		}
		expanded, problems := expandTemplates(body, defs, map[string]bool{}, "part "+part)
		out = append(out, problems...)
		out = append(out, draftsIn(part, expanded)...)
	}
	return out
}

func draftsIn(part, markup string) []string {
	var out []string
	formSaves := false
	for _, t := range pages.Tokens(markup) {
		if t.Type != html.StartTagToken && t.Type != html.SelfClosingTagToken {
			if t.Type == html.EndTagToken && t.Data == "form" {
				formSaves = false
			}
			continue
		}
		tag := unconditional(t)
		if tag.Data == "form" {
			formSaves = savesOnChange(tag)
		}
		// Typing is sent only when the field loses focus, so a change trigger saves a choice alone.
		saved := isChoice(tag) && (formSaves || savesOnChange(tag))
		if isControl(tag) && !holdsNoDraft(tag) && !saved {
			out = append(out, fmt.Sprintf("part %s: %s holds typing that a load of the part would erase: move it outside every [data-part]", part, describe(tag)))
		}
	}
	return out
}

func describe(t pages.Token) string {
	for _, name := range []string{"name", "id", "type"} {
		if value, ok := t.Attr(name); ok {
			return fmt.Sprintf("<%s %s=%q>", t.Data, name, value)
		}
	}
	return "<" + t.Data + ">"
}

// unconditional is the tag without what stands between `{{if}}`, `{{range}}` or `{{with}}` and
// its `{{end}}`: an attribute that is there only sometimes excuses no control.
func unconditional(t pages.Token) pages.Token {
	var kept strings.Builder
	depth, from := 0, 0
	for _, at := range goAction.FindAllStringSubmatchIndex(t.Raw, -1) {
		if depth == 0 {
			kept.WriteString(t.Raw[from:at[0]])
		}
		from = at[1]
		switch first, _, _ := strings.Cut(t.Raw[at[2]:at[3]], " "); first {
		case "if", "range", "with":
			depth++
		case "end":
			depth = max(depth-1, 0)
		}
	}
	if from == 0 {
		return t
	}
	kept.WriteString(t.Raw[from:])
	tokens := pages.Tokens(kept.String())
	if len(tokens) == 0 {
		return t
	}
	return tokens[0]
}

// savesOnChange says that htmx sends the value as soon as the player leaves it.
func savesOnChange(t pages.Token) bool {
	trigger, _ := t.Attr("hx-trigger")
	first, _, _ := strings.Cut(trigger, " ")
	return strings.TrimSuffix(first, ",") == "change"
}

func isControl(t pages.Token) bool {
	if editable, ok := t.Attr("contenteditable"); ok && editable != "false" {
		return true
	}
	return t.Data == "input" || t.Data == "textarea" || t.Data == "select"
}

func holdsNoDraft(t pages.Token) bool {
	switch kind, _ := t.Attr("type"); kind {
	case "hidden", "button", "submit", "reset", "image":
		return true
	}
	for _, name := range []string{"hidden", "disabled", "readonly", "data-screen-filter"} {
		if _, ok := t.Attr(name); ok {
			return true
		}
	}
	return false
}

func isChoice(t pages.Token) bool {
	kind, _ := t.Attr("type")
	return t.Data == "select" || (t.Data == "input" && (kind == "checkbox" || kind == "radio"))
}
