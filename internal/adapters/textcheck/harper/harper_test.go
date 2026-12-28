package harper

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
)

func TestMain(m *testing.M) {
	if os.Getenv("GO_TEST_FAKE_LSP") == "1" {
		runFakeLSP()
		return
	}
	os.Exit(m.Run())
}

// runFakeLSP is a tiny stdio LSP server used by unit and property tests.
func runFakeLSP() {
	if pidFile := os.Getenv("GO_TEST_FAKE_LSP_PIDFILE"); pidFile != "" {
		f, err := os.OpenFile(pidFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
		if err == nil {
			_, _ = fmt.Fprintf(f, "%d\n", os.Getpid())
			_ = f.Close()
		}
	}
	if os.Getenv("GO_TEST_FAKE_LSP_NO_START") == "1" {
		fmt.Fprintln(os.Stderr, "called `Option::unwrap()`\non a `None` value")
		os.Exit(101)
	}
	r := bufio.NewReader(os.Stdin)
	write := func(v any) {
		b, err := json.Marshal(v)
		if err != nil {
			return
		}
		_, _ = fmt.Fprintf(os.Stdout, "Content-Length: %d\r\n\r\n%s", len(b), b)
	}
	read := func() (rpcMessage, bool) {
		contentLen := 0
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return rpcMessage{}, false
			}
			line = strings.TrimRight(line, "\r\n")
			if line == "" {
				break
			}
			if k, v, ok := strings.Cut(line, ":"); ok && strings.EqualFold(strings.TrimSpace(k), "content-length") {
				n, err := strconv.Atoi(strings.TrimSpace(v))
				if err != nil {
					return rpcMessage{}, false
				}
				contentLen = n
			}
		}
		buf := make([]byte, contentLen)
		if _, err := io.ReadFull(r, buf); err != nil {
			return rpcMessage{}, false
		}
		var m rpcMessage
		if err := json.Unmarshal(buf, &m); err != nil {
			return rpcMessage{}, false
		}
		return m, true
	}

	docText := map[string]string{}
	docLinters := map[string]map[string]bool{}
	var dictPath string
	reqID := 1000

	fetchConfig := func() map[string]bool {
		reqID++
		idStr := strconv.Itoa(reqID)
		write(map[string]any{
			"jsonrpc": "2.0",
			"id":      reqID,
			"method":  "workspace/configuration",
			"params":  map[string]any{"items": []any{map[string]any{"section": "harper-ls"}}},
		})
		for {
			m, ok := read()
			if !ok {
				os.Exit(1)
			}
			if m.Method == "" && rawIDKey(m.ID) == idStr {
				var res []struct {
					Harper struct {
						Linters      map[string]bool `json:"linters"`
						UserDictPath string          `json:"userDictPath"`
					} `json:"harper-ls"`
				}
				if err := json.Unmarshal(m.Result, &res); err == nil && len(res) > 0 {
					dictPath = res[0].Harper.UserDictPath
					return res[0].Harper.Linters
				}
				return nil
			}
		}
	}

	readIgnored := func() map[string]bool {
		out := map[string]bool{}
		if dictPath == "" {
			return out
		}
		raw, err := os.ReadFile(dictPath)
		if err != nil {
			return out
		}
		for _, line := range strings.Split(string(raw), "\n") {
			line = strings.TrimSpace(line)
			if line != "" {
				out[line] = true
			}
		}
		return out
	}

	publishFor := func(uri string, version int, text string) {
		if strings.Contains(text, "ALWAYS_CRASH") {
			os.Exit(2)
		}
		if strings.Contains(text, "CRASH_ONCE") {
			marker := filepath.Join(filepath.Dir(dictPath), "crashed-once")
			if os.Getenv("GO_TEST_CRASH_MARKER") != "" {
				marker = os.Getenv("GO_TEST_CRASH_MARKER")
			}
			if _, err := os.Stat(marker); os.IsNotExist(err) {
				_ = os.WriteFile(marker, []byte("1"), 0o600)
				os.Exit(2)
			}
		}
		linters := fetchConfig()
		if _, exists := docLinters[uri]; !exists {
			docLinters[uri] = linters
		}
		if os.Getenv("GO_TEST_FAKE_LSP_STICKY_MODE") == "1" {
			linters = docLinters[uri]
		}
		ignored := readIgnored()
		var diags []map[string]any
		spellOn := linters["SpellCheck"]
		avoidCurses := linters["AvoidCurses"]
		if spellOn && strings.Contains(text, "casle") && !ignored["casle"] {
			idx := strings.Index(text, "casle")
			diags = append(diags, map[string]any{
				"code":    "SpellCheck",
				"message": "Did you mean to spell `casle` this way?",
				"range": map[string]any{
					"start": map[string]any{"line": 0, "character": idx},
					"end":   map[string]any{"line": 0, "character": idx + len("casle")},
				},
			})
		}
		if !spellOn && avoidCurses {
			diags = append(diags, map[string]any{
				"code":    "AvoidCurses",
				"message": "avoid curses should be disabled",
				"range": map[string]any{
					"start": map[string]any{"line": 0, "character": 0},
					"end":   map[string]any{"line": 0, "character": 1},
				},
			})
		}
		if linters["ModalOf"] && strings.Contains(text, "should of") {
			idx := strings.Index(text, "should of")
			diags = append(diags, map[string]any{
				"code":    "ModalOf",
				"message": "Use `have` rather than `of` here.",
				"range": map[string]any{
					"start": map[string]any{"line": 0, "character": idx},
					"end":   map[string]any{"line": 0, "character": idx + len("should of")},
				},
			})
		}
		if spellOn {
			for _, w := range strings.Fields(strings.Trim(text, ".!?")) {
				if strings.HasPrefix(w, "xword") && !ignored[w] {
					idx := strings.Index(text, w)
					diags = append(diags, map[string]any{
						"code":    "SpellCheck",
						"message": "Did you mean to spell `" + w + "` this way?",
						"range": map[string]any{
							"start": map[string]any{"line": 0, "character": idx},
							"end":   map[string]any{"line": 0, "character": idx + len(w)},
						},
					})
				}
			}
		}
		docText[uri] = text
		write(map[string]any{
			"jsonrpc": "2.0",
			"method":  "textDocument/publishDiagnostics",
			"params": map[string]any{
				"uri":         uri,
				"version":     version,
				"diagnostics": diags,
			},
		})
	}

	for {
		m, ok := read()
		if !ok {
			return
		}
		switch m.Method {
		case "initialize":
			write(map[string]any{
				"jsonrpc": "2.0",
				"id":      m.ID,
				"result":  map[string]any{"capabilities": map[string]any{}},
			})
		case "initialized":
		case "textDocument/didOpen":
			var p struct {
				TextDocument struct {
					URI     string `json:"uri"`
					Version int    `json:"version"`
					Text    string `json:"text"`
				} `json:"textDocument"`
			}
			_ = json.Unmarshal(m.Params, &p)
			publishFor(p.TextDocument.URI, p.TextDocument.Version, p.TextDocument.Text)
		case "textDocument/didChange":
			var p struct {
				TextDocument struct {
					URI     string `json:"uri"`
					Version int    `json:"version"`
				} `json:"textDocument"`
				ContentChanges []struct {
					Text string `json:"text"`
				} `json:"contentChanges"`
			}
			_ = json.Unmarshal(m.Params, &p)
			if len(p.ContentChanges) > 0 {
				publishFor(p.TextDocument.URI, p.TextDocument.Version, p.ContentChanges[0].Text)
			}
		case "textDocument/codeAction":
			var p struct {
				Context struct {
					Diagnostics []lspDiagnostic `json:"diagnostics"`
				} `json:"context"`
			}
			_ = json.Unmarshal(m.Params, &p)
			var actions []map[string]any
			if len(p.Context.Diagnostics) > 0 {
				d := p.Context.Diagnostics[0]
				var code string
				_ = json.Unmarshal(d.Code, &code)
				lintKind := "Spelling"
				sug := []string{"c", "a", "s", "t", "l", "e"}
				if code == "ModalOf" {
					lintKind = "Usage"
					sug = []string{"s", "h", "o", "u", "l", "d", " ", "h", "a", "v", "e"}
				}
				actions = append(actions, map[string]any{
					"title":   "Ignore",
					"command": "HarperIgnoreLint",
					"arguments": []any{
						"file://doc",
						map[string]any{
							"lint_kind":   lintKind,
							"message":     d.Message,
							"suggestions": []any{map[string]any{"ReplaceWith": sug}},
						},
					},
				})
			}
			write(map[string]any{
				"jsonrpc": "2.0",
				"id":      m.ID,
				"result":  actions,
			})
		}
	}
}

func TestResolveBinaryOrder(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	name := "harper-ls"
	if runtime.GOOS == "windows" {
		name = "harper-ls.exe"
	}
	exeDir := filepath.Join(dir, "app")
	if err := os.MkdirAll(exeDir, 0o700); err != nil {
		t.Fatal(err)
	}
	exePath := filepath.Join(exeDir, "chronicler")
	sibling := filepath.Join(exeDir, name)
	pathBin := filepath.Join(dir, "path-harper-ls")
	if err := os.WriteFile(pathBin, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}

	lookFound := func(string) (string, error) { return pathBin, nil }
	lookMiss := func(string) (string, error) { return "", errors.New("not found") }
	exeFn := func() (string, error) { return exePath, nil }

	// Explicit path wins and does not fall back when missing.
	if got, err := resolveBinary(pathBin, exeFn, lookMiss); err != nil || got != pathBin {
		t.Fatalf("explicit found: got (%q, %v), want %q", got, err, pathBin)
	}
	missing := filepath.Join(dir, "missing")
	if _, err := resolveBinary(missing, exeFn, lookFound); !errors.Is(err, ErrHelperNotFound) {
		t.Fatalf("explicit missing: got %v, want ErrHelperNotFound", err)
	}

	// Sibling missing falls back to PATH.
	if got, err := resolveBinary("", exeFn, lookFound); err != nil || got != pathBin {
		t.Fatalf("PATH fallback: got (%q, %v), want %q", got, err, pathBin)
	}

	// Sibling present wins over PATH.
	if err := os.WriteFile(sibling, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := resolveBinary("", exeFn, lookFound); err != nil || got != sibling {
		t.Fatalf("sibling priority: got (%q, %v), want %q", got, err, sibling)
	}

	// Neither sibling nor PATH returns ErrHelperNotFound.
	noSibling := func() (string, error) { return filepath.Join(dir, "other", "chronicler"), nil }
	if _, err := resolveBinary("", noSibling, lookMiss); !errors.Is(err, ErrHelperNotFound) {
		t.Fatalf("both missing: got %v, want ErrHelperNotFound", err)
	}
}

func TestDictionaryWordsAndPossessives(t *testing.T) {
	t.Parallel()
	got := DictionaryWords([]string{"Vexmoor Reach", "Qorvath's", "Thrandil\u2019s", "Brindlemark-Hall", "''", "Thrandil"})
	want := []string{"Brindlemark", "Brindlemark's", "Hall", "Hall's", "Qorvath", "Qorvath's", "Reach", "Reach's", "Thrandil", "Thrandil's", "Vexmoor", "Vexmoor's"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestLSPPosToByteUTF16(t *testing.T) {
	t.Parallel()
	text := "a😀é\nsecond casle"
	// "a" is 1 byte / 1 UTF-16 unit; "😀" is 4 bytes / 2 UTF-16 units; "é" is 2 bytes / 1 UTF-16 unit.
	if got := lspPosToByte(text, 0, 1); got != 1 {
		t.Errorf("before emoji = %d, want 1", got)
	}
	if got := lspPosToByte(text, 0, 3); got != 5 {
		t.Errorf("after emoji = %d, want 5", got)
	}
	if got := lspPosToByte(text, 0, 4); got != 7 {
		t.Errorf("after e-acute = %d, want 7", got)
	}
	if got := lspPosToByte(text, 1, 7); got != len("a😀é\nsecond ") {
		t.Errorf("line 1 casle start = %d, want %d", got, len("a😀é\nsecond "))
	}
	if got := lspPosToByte(text, 1, 99); got != len(text) {
		t.Errorf("past end = %d, want %d", got, len(text))
	}
}

func TestLintKindToIssueKind(t *testing.T) {
	t.Parallel()
	cases := map[string]ports.IssueKind{
		"Spelling":       ports.IssueSpell,
		"Capitalization": ports.IssueCapitalization,
		"Formatting":     ports.IssueFormatting,
		"Repetition":     ports.IssueStyle,
		"Readability":    ports.IssueStyle,
		"Style":          ports.IssueStyle,
		"Redundancy":     ports.IssueStyle,
		"Enhancement":    ports.IssueGrammar,
		"WordChoice":     ports.IssueGrammar,
		"Word Choice":    ports.IssueGrammar,
		"Grammar":        ports.IssueGrammar,
		"Agreement":      ports.IssueGrammar,
		"WordOrder":      ports.IssueGrammar,
		"Usage":          ports.IssueGrammar,
		"Malapropism":    ports.IssueGrammar,
		"Eggcorn":        ports.IssueGrammar,
		"Nonstandard":    ports.IssueGrammar,
		"Regionalism":    ports.IssueGrammar,
		"BoundaryError":  ports.IssueGrammar,
		"Typo":           ports.IssueGrammar,
		"SomethingNew":   ports.IssueOther,
	}
	for in, want := range cases {
		if got := lintKindToIssueKind(in); got != want {
			t.Errorf("lintKindToIssueKind(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestApplyFirstSuggestions(t *testing.T) {
	t.Parallel()
	text := "😀 foob bad casle!"
	foobStart := strings.Index(text, "foob")
	badStart := strings.Index(text, "bad")
	casleStart := strings.Index(text, "casle")
	issues := []ports.TextIssue{
		{SpanStart: foobStart, SpanEnd: foobStart + 4},
		{SpanStart: badStart, SpanEnd: badStart + 3},
		{SpanStart: casleStart, SpanEnd: casleStart + 5},
		{SpanStart: 999, SpanEnd: 1005}, // out-of-bounds span skipped safely
	}
	sugs := []lspSuggestion{
		{ReplaceWith: []rune("the"), Present: true},
		{Remove: true, Present: true},
		{InsertAfter: []rune("s"), Present: true},
		{ReplaceWith: []rune("nope"), Present: true},
	}
	if got := applyFirstSuggestions(text, issues, sugs); got != "😀 the  casles!" {
		t.Fatalf("got %q, want %q", got, "😀 the  casles!")
	}
}

func TestApplyFirstSuggestionsOverlapping(t *testing.T) {
	t.Parallel()
	// Partial overlap, same-start nested, and outer/inner nested spans must not corrupt chars,
	// while adjacent non-overlapping spans both apply.
	text := "abcdef"
	issues := []ports.TextIssue{
		{SpanStart: 0, SpanEnd: 4}, // "abcd" overlaps [3, 6] -> skipped
		{SpanStart: 3, SpanEnd: 6}, // "def" -> applied first -> "abcDEF"
	}
	sugs := []lspSuggestion{
		{ReplaceWith: []rune("WXYZ"), Present: true},
		{ReplaceWith: []rune("DEF"), Present: true},
	}
	if got := applyFirstSuggestions(text, issues, sugs); got != "abcDEF" {
		t.Fatalf("partial overlap: got %q, want %q", got, "abcDEF")
	}

	nestedIssues := []ports.TextIssue{
		{SpanStart: 1, SpanEnd: 3}, // "bc" inside [0, 5] -> applied first -> "aBCdef"
		{SpanStart: 0, SpanEnd: 5}, // "abcde" overlaps [1, 3] -> skipped
		{SpanStart: 1, SpanEnd: 2}, // "b" same-start shorter than [1, 3] -> skipped
	}
	nestedSugs := []lspSuggestion{
		{ReplaceWith: []rune("BC"), Present: true},
		{ReplaceWith: []rune("OUTER"), Present: true},
		{ReplaceWith: []rune("B"), Present: true},
	}
	if got := applyFirstSuggestions(text, nestedIssues, nestedSugs); got != "aBCdef" {
		t.Fatalf("nested overlap: got %q, want %q", got, "aBCdef")
	}

	adjacentIssues := []ports.TextIssue{
		{SpanStart: 0, SpanEnd: 3}, // "abc" -> "ABC"
		{SpanStart: 3, SpanEnd: 6}, // "def" -> "DEF"
	}
	adjacentSugs := []lspSuggestion{
		{ReplaceWith: []rune("ABC"), Present: true},
		{ReplaceWith: []rune("DEF"), Present: true},
	}
	if got := applyFirstSuggestions(text, adjacentIssues, adjacentSugs); got != "ABCDEF" {
		t.Fatalf("adjacent spans: got %q, want %q", got, "ABCDEF")
	}
}

func TestEmptySuggestionArrays(t *testing.T) {
	t.Parallel()
	var insertSug lspSuggestion
	if err := json.Unmarshal([]byte(`{"InsertAfter":[]}`), &insertSug); err != nil {
		t.Fatal(err)
	}
	if !insertSug.Present || insertSug.InsertAfter == nil || len(insertSug.InsertAfter) != 0 {
		t.Fatalf("empty InsertAfter decoded to %+v, want non-nil empty slice", insertSug)
	}
	if got := applyFirstSuggestions("keep me", []ports.TextIssue{{SpanStart: 0, SpanEnd: 4}}, []lspSuggestion{insertSug}); got != "keep me" {
		t.Fatalf("empty InsertAfter mutated text: got %q, want %q", got, "keep me")
	}

	var replaceSug lspSuggestion
	if err := json.Unmarshal([]byte(`{"ReplaceWith":[]}`), &replaceSug); err != nil {
		t.Fatal(err)
	}
	if !replaceSug.Present || replaceSug.ReplaceWith == nil || len(replaceSug.ReplaceWith) != 0 {
		t.Fatalf("empty ReplaceWith decoded to %+v, want non-nil empty slice", replaceSug)
	}
	if got := applyFirstSuggestions("drop me", []ports.TextIssue{{SpanStart: 0, SpanEnd: 5}}, []lspSuggestion{replaceSug}); got != "me" {
		t.Fatalf("empty ReplaceWith: got %q, want %q", got, "me")
	}
}

func TestFileURIEncoding(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in   string
		want string
	}{
		{in: "/tmp/doc.txt", want: "file:///tmp/doc.txt"},
		{in: "/tmp/my dir/doc#1?v=2%.txt", want: "file:///tmp/my%20dir/doc%231%3Fv=2%25.txt"},
		{in: "C:/Accounts/First Last/AppData/Local/Temp/doc.txt", want: "file:///C:/Accounts/First%20Last/AppData/Local/Temp/doc.txt"},
	}
	for _, tc := range cases {
		if got := fileURI(tc.in); got != tc.want {
			t.Errorf("fileURI(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestLintersForMode(t *testing.T) {
	t.Parallel()
	spell, err := lintersForMode(settings.TextCheckSpell)
	if err != nil {
		t.Fatal(err)
	}
	if spell["SpellCheck"] != true || spell["AvoidCurses"] != false || spell["ModalOf"] != false {
		t.Fatalf("spell linters unexpected: SpellCheck=%v AvoidCurses=%v ModalOf=%v", spell["SpellCheck"], spell["AvoidCurses"], spell["ModalOf"])
	}
	grammar, err := lintersForMode(settings.TextCheckGrammar)
	if err != nil {
		t.Fatal(err)
	}
	if grammar["SpellCheck"] != false || grammar["AvoidCurses"] != false || grammar["ModalOf"] != true {
		t.Fatalf("grammar linters unexpected: SpellCheck=%v AvoidCurses=%v ModalOf=%v", grammar["SpellCheck"], grammar["AvoidCurses"], grammar["ModalOf"])
	}
	both, err := lintersForMode(settings.TextCheckSpellGrammar)
	if err != nil {
		t.Fatal(err)
	}
	if both["SpellCheck"] != true || both["AvoidCurses"] != false || both["ModalOf"] != true {
		t.Fatalf("spell_grammar linters unexpected: SpellCheck=%v AvoidCurses=%v ModalOf=%v", both["SpellCheck"], both["AvoidCurses"], both["ModalOf"])
	}
	if _, err := lintersForMode(settings.TextCheckDisabled); err == nil {
		t.Fatal("disabled mode should return an error")
	}
}

func TestMissingBinaryReturnsErrHelperNotFound(t *testing.T) {
	t.Parallel()
	c := New(Config{BinaryPath: filepath.Join(t.TempDir(), "does-not-exist")})
	defer func() { _ = c.Close() }()
	_, err := c.Check(context.Background(), "look at the casle", settings.TextCheckSpell, nil)
	if !errors.Is(err, ErrHelperNotFound) {
		t.Fatalf("got %v, want ErrHelperNotFound", err)
	}
}

func TestCrashTriggersAutomaticRestartAndCloseCleansTempDir(t *testing.T) {
	t.Parallel()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	pidFile := filepath.Join(dir, "pids.txt")
	marker := filepath.Join(dir, "crashed")
	c := New(Config{
		BinaryPath:   exe,
		InitTimeout:  5 * time.Second,
		CheckTimeout: 5 * time.Second,
		extraEnv: []string{
			"GO_TEST_FAKE_LSP=1",
			"GO_TEST_FAKE_LSP_PIDFILE=" + pidFile,
			"GO_TEST_CRASH_MARKER=" + marker,
		},
	})
	res, err := c.Check(context.Background(), "CRASH_ONCE casle", settings.TextCheckSpell, nil)
	if err != nil {
		t.Fatalf("expected automatic restart recovery, got error: %v", err)
	}
	if len(res.Issues) != 1 || res.Issues[0].Kind != ports.IssueSpell || res.Corrected != "CRASH_ONCE castle" {
		t.Fatalf("unexpected result after restart: %+v", res)
	}
	c.mu.Lock()
	restarts := c.restarts
	tempDir := ""
	if c.session != nil {
		tempDir = c.session.tempDir
	}
	c.mu.Unlock()
	if restarts != 1 {
		t.Fatalf("restarts = %d, want 1", restarts)
	}
	if tempDir == "" {
		t.Fatal("expected active session tempDir")
	}
	rawPIDs, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatal(err)
	}
	pids := strings.Fields(string(rawPIDs))
	if len(pids) != 2 || pids[0] == pids[1] {
		t.Fatalf("expected 2 distinct child PIDs across restart, got %v", pids)
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(tempDir); !os.IsNotExist(err) {
		t.Fatalf("tempDir %q still exists after Close: %v", tempDir, err)
	}
}

func TestAFailedStartReportsTheExitCodeAndTheMessageOfTheHelper(t *testing.T) {
	t.Parallel()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	c := New(Config{
		BinaryPath:  exe,
		InitTimeout: 5 * time.Second,
		extraEnv:    []string{"GO_TEST_FAKE_LSP=1", "GO_TEST_FAKE_LSP_NO_START=1"},
	})
	defer func() { _ = c.Close() }()
	err = c.WarmUp(context.Background())
	want := "(exit status 101): called `Option::unwrap()` on a `None` value"
	if err == nil || !strings.HasSuffix(err.Error(), want) {
		t.Fatalf("got %v, want an error that ends with %q", err, want)
	}
}

// The helper runs with the player's own profile folders, so its files must all be the ones that
// workspace/configuration names.
func TestTheRealHelperWritesNothingToTheProfileFolders(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	c := New(Config{extraEnv: []string{"HOME=" + home, "XDG_CONFIG_HOME=" + home, "XDG_DATA_HOME=" + home}})
	defer func() { _ = c.Close() }()
	res, err := c.Check(context.Background(), "I walk toward the casle with Xyzzor.", settings.TextCheckSpellGrammar, []string{"Xyzzor"})
	if errors.Is(err, ErrHelperNotFound) {
		t.Skip("harper-ls is not installed")
	}
	if err != nil || len(res.Issues) == 0 {
		t.Fatalf("check gave %+v, %v; want an issue for casle", res, err)
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	left, err := os.ReadDir(home)
	if err != nil || len(left) != 0 {
		t.Fatalf("the profile folder holds %v (%v), want nothing", left, err)
	}
}

func TestDoubleCrashReturnsError(t *testing.T) {
	t.Parallel()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	c := New(Config{
		BinaryPath:   exe,
		InitTimeout:  5 * time.Second,
		CheckTimeout: 5 * time.Second,
		extraEnv:     []string{"GO_TEST_FAKE_LSP=1"},
	})
	defer func() { _ = c.Close() }()
	_, err = c.Check(context.Background(), "ALWAYS_CRASH", settings.TextCheckSpell, nil)
	if err == nil {
		t.Fatal("expected error after double crash")
	}
	c.mu.Lock()
	restarts := c.restarts
	c.mu.Unlock()
	if restarts != 1 {
		t.Fatalf("restarts = %d, want 1", restarts)
	}
}

func TestCheckCanceledContextSkipsSpawn(t *testing.T) {
	t.Parallel()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	pidFile := filepath.Join(t.TempDir(), "pids.txt")
	c := New(Config{
		BinaryPath: exe,
		extraEnv: []string{
			"GO_TEST_FAKE_LSP=1",
			"GO_TEST_FAKE_LSP_PIDFILE=" + pidFile,
		},
	})
	defer func() { _ = c.Close() }()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = c.Check(ctx, "hello", settings.TextCheckSpell, nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
	if _, statErr := os.Stat(pidFile); !os.IsNotExist(statErr) {
		t.Fatalf("expected no child process spawn on canceled ctx, stat err = %v", statErr)
	}
}

func TestCheckerSequenceRapid(t *testing.T) {
	t.Parallel()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(t.TempDir(), "crashed")
	c := New(Config{
		BinaryPath:   exe,
		InitTimeout:  5 * time.Second,
		CheckTimeout: 5 * time.Second,
		extraEnv:     []string{"GO_TEST_FAKE_LSP=1", "GO_TEST_FAKE_LSP_STICKY_MODE=1", "GO_TEST_CRASH_MARKER=" + marker},
	})
	defer func() { _ = c.Close() }()

	modes := []settings.TextCheckMode{settings.TextCheckSpell, settings.TextCheckGrammar, settings.TextCheckSpellGrammar}
	rapid.Check(t, func(rt *rapid.T) {
		mode := rapid.SampledFrom(modes).Draw(rt, "mode")
		hasCasle := rapid.Bool().Draw(rt, "hasCasle")
		hasModal := rapid.Bool().Draw(rt, "hasModal")
		ignoreX := rapid.Bool().Draw(rt, "ignoreX")
		crashOnce := rapid.IntRange(0, 9).Draw(rt, "crashRoll") == 0

		var parts []string
		if crashOnce {
			_ = os.Remove(marker)
			parts = append(parts, "CRASH_ONCE")
		}
		if hasCasle {
			parts = append(parts, "casle")
		}
		if hasModal {
			parts = append(parts, "should of")
		}
		parts = append(parts, "xwordone.")
		text := strings.Join(parts, " ")

		var ignored []string
		if ignoreX {
			ignored = []string{"xwordone"}
		}

		res, err := c.Check(context.Background(), text, mode, ignored)
		if err != nil {
			rt.Fatalf("Check(%q, %q, %v) failed: %v", text, mode, ignored, err)
		}
		wantSpell := mode == settings.TextCheckSpell || mode == settings.TextCheckSpellGrammar
		wantGrammar := mode == settings.TextCheckGrammar || mode == settings.TextCheckSpellGrammar

		var gotCasle, gotModal, gotX bool
		for _, iss := range res.Issues {
			switch {
			case strings.Contains(iss.Message, "casle"):
				gotCasle = true
				if iss.Kind != ports.IssueSpell {
					rt.Fatalf("casle kind = %q, want spell", iss.Kind)
				}
			case strings.Contains(iss.Message, "have"):
				gotModal = true
				if iss.Kind != ports.IssueGrammar {
					rt.Fatalf("modal kind = %q, want grammar", iss.Kind)
				}
			case strings.Contains(iss.Message, "xwordone"):
				gotX = true
			default:
				rt.Fatalf("unexpected diagnostic: %+v", iss)
			}
		}
		if gotCasle != (wantSpell && hasCasle) {
			rt.Fatalf("mode=%s hasCasle=%v: gotCasle=%v issues=%+v", mode, hasCasle, gotCasle, res.Issues)
		}
		if gotModal != (wantGrammar && hasModal) {
			rt.Fatalf("mode=%s hasModal=%v: gotModal=%v issues=%+v", mode, hasModal, gotModal, res.Issues)
		}
		if gotX != (wantSpell && !ignoreX) {
			rt.Fatalf("mode=%s ignoreX=%v: gotX=%v issues=%+v", mode, ignoreX, gotX, res.Issues)
		}
	})
}
