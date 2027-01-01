// Package pageaddr checks that each address a page asks names a route of the server.
package pageaddr

import (
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/server"
	"github.com/notsonormal/chronicler-engine/internal/testkit/pages"
)

var requests = map[string]string{
	"hx-get":    http.MethodGet,
	"hx-post":   http.MethodPost,
	"hx-put":    http.MethodPut,
	"hx-patch":  http.MethodPatch,
	"hx-delete": http.MethodDelete,
}

type Routes struct{ mux *http.ServeMux }

// New leaves out the routes that serve a tree of files: a page asks them for no fragment, and
// `GET /{file...}` would accept every address.
func New(table []server.RouteInfo) Routes {
	mux := http.NewServeMux()
	for _, r := range table {
		if strings.Contains(r.Pattern, "...}") || (strings.HasSuffix(r.Pattern, "/") && r.Pattern != "/") {
			continue
		}
		mux.Handle(r.Method+" "+r.Pattern, http.NotFoundHandler())
	}
	return Routes{mux: mux}
}

// The method and pattern of the route that takes the address, or "".
func (r Routes) route(method, address string) string {
	u, err := url.Parse(address)
	// The mux cleans a path before it matches, so `/a//b` would pass as the route of `/a/b`.
	if err != nil || u.Scheme != "" || u.Host != "" || !strings.HasPrefix(u.Path, "/") || path.Clean(u.Path) != u.Path {
		return ""
	}
	_, pattern := r.mux.Handler(&http.Request{Method: method, URL: u})
	return pattern
}

// Says what is wrong with an address that a page file holds. `asked` is what the server would
// get, and `written` is the text of the file, where `\x00` stands for a value.
func (r Routes) checkWritten(method, asked, written string) string {
	pattern := r.route(method, asked)
	if pattern == "" {
		return fmt.Sprintf("the server has no %s route for it", method)
	}
	_, routePath, _ := strings.Cut(pattern, " ")
	written, _, _ = strings.Cut(written, "?")
	segments := strings.Split(written, "/")
	for i, part := range strings.Split(routePath, "/") {
		wildcard := strings.HasPrefix(part, "{") && part != "{$}"
		if wildcard && i < len(segments) && !strings.HasPrefix(segments[i], "\x00") {
			fixed, _, _ := strings.Cut(segments[i], "\x00")
			return fmt.Sprintf("%q is fixed text where %s takes a value, so the route meant may be gone", fixed, pattern)
		}
	}
	return ""
}

type address struct {
	attribute, method, value string
	line                     int
}

func addressesOf(markup string) []address {
	var out []address
	for _, t := range pages.Tokens(markup) {
		for _, a := range t.Token.Attr {
			// In a template an action may touch the name, as in `{{else}}hx-post`.
			name := a.Key[strings.LastIndex(a.Key, "}")+1:]
			if method, ok := requests[strings.TrimPrefix(name, "data-")]; ok {
				out = append(out, address{attribute: name, method: method, value: a.Val, line: t.Line})
			}
		}
	}
	return out
}

func (r Routes) CheckAnswer(body string) []string {
	var out []string
	for _, a := range addressesOf(body) {
		if r.route(a.method, a.value) == "" {
			out = append(out, fmt.Sprintf("%s=%q: the server has no %s route for it", a.attribute, a.value, a.method))
		}
	}
	return out
}

var (
	templateAction = regexp.MustCompile(`\{\{.*?\}\}`)
	segmentAction  = regexp.MustCompile(`/\{\{.*?\}\}`)
	scriptCall     = regexp.MustCompile(`\b(fetch|htmx\.ajax)\s*\(`)
	callMethod     = regexp.MustCompile("\\bmethod:\\s*[\"'`](\\w+)")
	// The fourth group is the delimiter that follows the literal.
	firstLiteral = regexp.MustCompile("^\\s*(?:\"([^\"\\n]*)\"|'([^'\\n]*)'|`([^`]*)`)\\s*([,)+])")
	verbArgument = regexp.MustCompile("^\\s*[\"'`](\\w+)[\"'`]\\s*,")
	replayed     = regexp.MustCompile(`^\s*"POST",\s*save\.path,`)
)

// A template value that is one action comes whole from Go code: only an answer shows it, and
// CheckAnswer reads that. CheckFiles reports a problem when it finds no address to read.
func (r Routes) CheckFiles(files pages.Files) []string {
	var out []string
	inMarkup, inScripts := 0, 0
	markup := map[string]string{}
	maps.Copy(markup, files.Shell)
	maps.Copy(markup, files.Templates)
	for _, file := range slices.Sorted(maps.Keys(markup)) {
		for _, a := range addressesOf(markup[file]) {
			if found := templateAction.FindString(a.value); found != "" && found == a.value {
				continue
			}
			inMarkup++
			if problem := r.checkWritten(a.method, fill(a.value), templateAction.ReplaceAllString(a.value, "\x00")); problem != "" {
				out = append(out, fmt.Sprintf("%s:%d: %s=%q: %s", file, a.line, a.attribute, a.value, problem))
			}
		}
	}
	for _, file := range slices.Sorted(maps.Keys(files.Scripts)) {
		script := pages.WithoutComments(files.Scripts[file])
		for _, call := range scriptCall.FindAllStringSubmatchIndex(script, -1) {
			inScripts++
			if problem := r.checkCall(script[call[2]:call[3]], arguments(script[call[1]:])); problem != "" {
				out = append(out, fmt.Sprintf("%s:%d: %s", file, pages.Line(script, call[0]), problem))
			}
		}
	}
	if inMarkup == 0 {
		out = append(out, "found no address in the templates and the shell: the check would read nothing")
	}
	if inScripts == 0 {
		out = append(out, "found no request in the scripts: the check would read nothing")
	}
	return out
}

// An action that starts a segment fills a wildcard of the route: no route has a `0` segment.
// An action after other text is left out, since it may add a query: an answer shows what it adds.
func fill(value string) string {
	return templateAction.ReplaceAllString(segmentAction.ReplaceAllString(value, "/0"), "")
}

func arguments(rest string) string {
	depth := 1
	for i, c := range rest {
		switch c {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return rest[:i+1]
			}
		}
	}
	return rest
}

func (r Routes) checkCall(function, args string) string {
	method := http.MethodGet
	if function == "htmx.ajax" {
		// The save queue of the page sends again an address that htmx read from a template, and
		// CheckFiles reads the addresses of the templates.
		if replayed.MatchString(args) {
			return ""
		}
		verb := verbArgument.FindStringSubmatch(args)
		if verb == nil {
			return function + ": the method is not a literal, so the check cannot read it"
		}
		method, args = strings.ToUpper(verb[1]), args[len(verb[0]):]
	} else if found := callMethod.FindStringSubmatch(args); found != nil {
		method = strings.ToUpper(found[1])
	}
	found := firstLiteral.FindStringSubmatch(args)
	if found == nil {
		return function + ": the address is not a literal, so the check cannot read it"
	}
	value := found[1] + found[2] + found[3]
	asked, _, hasQuery := strings.Cut(value, "?")
	if (!hasQuery && found[4] == "+") || strings.Contains(asked, "${") {
		return fmt.Sprintf("%s(%q): the path is built at run time, so the check cannot read it", function, value)
	}
	if problem := r.checkWritten(method, asked, asked); problem != "" {
		return fmt.Sprintf("%s(%q): %s", function, value, problem)
	}
	return ""
}
