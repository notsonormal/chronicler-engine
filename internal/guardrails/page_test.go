package guardrails_test

import (
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/guardrails"
	"github.com/notsonormal/chronicler-engine/internal/testkit/pages"
)

func pageFiles(t *testing.T) (pages.Files, []guardrails.GoFile) {
	t.Helper()
	repo, all := repoFiles(t)
	files, err := pages.Read(repo.Root)
	if err != nil {
		t.Fatal(err)
	}
	var handlers []guardrails.GoFile
	for _, f := range all {
		if strings.HasPrefix(f.Path, "internal/adapters/http/") && !f.IsTest() {
			handlers = append(handlers, f)
		}
	}
	return files, handlers
}

func TestThePageFollowsItsRules(t *testing.T) {
	t.Parallel()
	files, handlers := pageFiles(t)
	fail(t, guardrails.CheckPageRules(files, handlers))
}

func TestThePageUsesOnlyDefinedVariables(t *testing.T) {
	t.Parallel()
	files, _ := pageFiles(t)
	fail(t, guardrails.CheckVariables(files))
}

func where(problems []string) string {
	out := make([]string, len(problems))
	for i, p := range problems {
		out[i], _, _ = strings.Cut(p, ": ")
	}
	return strings.Join(out, " ")
}

func TestThePageRulesFindEachBreak(t *testing.T) {
	t.Parallel()
	files := pages.Files{
		Shell: map[string]string{"assets/index.html": "<p data-part=\"clean\">\n<script>fetch('/x')</script>\n</p>"},
		Scripts: map[string]string{
			"assets/dashboard-screen.js": `fetch("/screen");`,
			"assets/other.js":            "// fetch( in a comment\nwindow.fetch (url);\nel.setAttribute(\"HX-Swap-OOB\", \"true\");\n",
		},
		Templates: map[string]string{"t.html": `{{define "clean"}}
<div hx-swap-oob="true" data-x="hx-refresh"></div>
{{end}}`},
	}
	handlers := []guardrails.GoFile{{
		Path:   "internal/adapters/http/server/x.go",
		Source: []byte("package server\n\n// HX-Refresh in a comment\nvar h = \"Hx-Retarget\"\nvar r = \"HX-Refresh\"\n"),
	}}
	got := where(guardrails.CheckPageRules(files, handlers))
	want := "assets/index.html:2 assets/other.js:2 assets/other.js:3 t.html:2 t.html:2 " +
		"internal/adapters/http/server/x.go:4 internal/adapters/http/server/x.go:5"
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func drafts(templates string, parts ...string) string {
	var shell strings.Builder
	for _, part := range parts {
		shell.WriteString(`<div data-part="` + part + `"></div>`)
	}
	problems := guardrails.CheckPageRules(pages.Files{
		Shell:     map[string]string{"assets/index.html": shell.String()},
		Scripts:   map[string]string{"assets/dashboard-screen.js": `fetch("/screen");`},
		Templates: map[string]string{"t.html": templates},
	}, []guardrails.GoFile{{Path: "x.go", Source: []byte("package x")}})
	return strings.ReplaceAll(strings.Join(problems, "\n"),
		" holds typing that a load of the part would erase: move it outside every [data-part]", "")
}

func same(t *testing.T, got string, want ...string) {
	t.Helper()
	if got != strings.Join(want, "\n") {
		t.Fatalf("got:\n%s\nwant:\n%s", got, strings.Join(want, "\n"))
	}
}

func TestAControlInAPartIsADraft(t *testing.T) {
	t.Parallel()
	got := drafts(`{{define "p"}}<div data-shell-form><input name="a"></div>
<div data-dialog-form><textarea id="b"></textarea></div><div contenteditable></div>
<input type="hidden"><input type="submit"><input readonly><select disabled></select>
<input hidden><select data-screen-filter></select>{{end}}
{{define "dialog"}}<input name="outside-every-part">{{end}}`, "p")
	same(t, got, `part p: <input name="a">`, `part p: <textarea id="b">`, `part p: <div>`)
}

func TestAControlInACalledTemplateIsADraft(t *testing.T) {
	t.Parallel()
	got := drafts(`{{define "p"}}{{template "fields" .}}{{end}}
{{define "fields"}}{{range .}}{{template "nested" .}}{{end}}{{end}}
{{define "nested"}}<input name="deep">{{end}}`, "p")
	same(t, got, `part p: <input name="deep">`)
}

func TestAConditionalAttributeExcusesNothing(t *testing.T) {
	t.Parallel()
	got := drafts(`{{define "p"}}<textarea name="a" {{if .Done}}disabled{{end}}></textarea>
<select name="b" {{if .Live}}hx-trigger="change"{{end}}></select>{{end}}`, "p")
	same(t, got, `part p: <textarea name="a">`, `part p: <select name="b">`)
}

func TestAChangeTriggerSavesAChoiceAndNoTyping(t *testing.T) {
	t.Parallel()
	got := drafts(`{{define "p"}}<input name="own" hx-trigger="change"><select hx-trigger="change"></select>
<form hx-trigger="change delay:1s"><input type="text" name="in-form"><textarea name="area"></textarea>
<select></select><input type="checkbox"><input type="radio"></form><select name="after"></select>{{end}}`, "p")
	same(t, got, `part p: <input name="own">`, `part p: <input name="in-form">`,
		`part p: <textarea name="area">`, `part p: <select name="after">`)
}

func TestAFormThatKeepsItsTypingMayHoldTextWhenItSavesOnChange(t *testing.T) {
	t.Parallel()
	got := drafts(`{{define "p"}}<form hx-trigger="change, submit" data-keeps-typing><textarea name="kept"></textarea></form>
<form data-keeps-typing><textarea name="unsaved"></textarea><select name="waits"></select></form>
<form hx-trigger="change" {{if .Live}}data-keeps-typing{{end}}><textarea name="sometimes"></textarea></form>
<form hx-post="/new" data-keeps-typing><textarea name="posted-by-its-button"></textarea></form>{{end}}`, "p")
	same(t, got, `part p: <textarea name="unsaved">`, `part p: <textarea name="sometimes">`)
}

func TestMarkupInATemplateCommentIsNotRead(t *testing.T) {
	t.Parallel()
	got := drafts(`{{define "p"}}{{/* <input name="a">
{{template "fields" .}} */}}{{- /* <input name="b"> */ -}}{{end}}
{{/* {{define "p"}}<input name="c">{{end}} */}}
{{define "fields"}}<input name="d">{{end}}`, "p")
	same(t, got)
}

func TestAPartNeedsItsTemplate(t *testing.T) {
	t.Parallel()
	same(t, drafts(`{{define "p"}}{{end}}`, "p", "gone"),
		"part gone: no template has its name, so the check cannot read it")
	same(t, drafts(`{{define "p"}}{{end}}`),
		"found no data-part in the shell: the check would read nothing")
}

func TestThePageRulesFailOnNothingToRead(t *testing.T) {
	t.Parallel()
	if got := guardrails.CheckPageRules(pages.Files{}, nil); len(got) != 3 {
		t.Fatalf("got:\n%s", strings.Join(got, "\n"))
	}
	if got := guardrails.CheckVariables(pages.Files{}); len(got) != 1 {
		t.Fatalf("got:\n%s", strings.Join(got, "\n"))
	}
}

func TestACheckoutWithNoPageFileIsNotRead(t *testing.T) {
	t.Parallel()
	if _, err := pages.Read(t.TempDir()); err == nil {
		t.Fatal("an empty folder was read without an error")
	}
}

func TestAVariableWithNoDefinitionIsFound(t *testing.T) {
	t.Parallel()
	got := guardrails.CheckVariables(pages.Files{
		Styles: map[string]string{"a.css": `:root { --set: #000; }
/* var(--in-a-comment) */
.a { color: var(--set); border-color: var(--gone); --local:1px; width: var( --local ); }
.b--mod:hover { color: var(--b--mod); }`},
		Scripts:   map[string]string{"s.js": "el.style.setProperty(\"--by-script\", x);\nel.style.color = \"var(--none)\";"},
		Templates: map[string]string{"t.html": `<p style="color: var(--by-script)"></p>`},
	})
	if where(got) != "a.css:3 a.css:4 s.js:2" {
		t.Fatalf("got:\n%s", strings.Join(got, "\n"))
	}
}
