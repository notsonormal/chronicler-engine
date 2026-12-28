package harper

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
)

type rpcMessage struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   json.RawMessage `json:"error,omitempty"`
}

func rawIDKey(raw json.RawMessage) string {
	var n int
	if err := json.Unmarshal(raw, &n); err == nil {
		return strconv.Itoa(n)
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s
	}
	return string(raw)
}

type lspSession struct {
	cmd        *exec.Cmd
	stdin      io.WriteCloser
	msgs       chan rpcMessage
	stopRead   chan struct{}
	readerDone chan struct{}
	readErr    error

	tempDir  string
	dictPath string
	wsDict   string
	fileDict string
	ignored  string
	stats    string

	nextID         int
	opened         map[string]bool
	versions       map[string]int
	currentLinters map[string]any

	closeOnce sync.Once
}

func startSession(ctx context.Context, bin string, initTimeout time.Duration, extraEnv []string) (*lspSession, error) {
	tempDir, err := os.MkdirTemp("", "chronicler-harper-*")
	if err != nil {
		return nil, fmt.Errorf("create harper temp dir: %w", err)
	}
	s := &lspSession{
		msgs:       make(chan rpcMessage, 64),
		stopRead:   make(chan struct{}),
		readerDone: make(chan struct{}),
		tempDir:    tempDir,
		dictPath:   filepath.Join(tempDir, "user-dict.txt"),
		wsDict:     filepath.Join(tempDir, "ws-dict.txt"),
		fileDict:   filepath.Join(tempDir, "file-dicts"),
		ignored:    filepath.Join(tempDir, "ignored-lints"),
		stats:      filepath.Join(tempDir, "stats.txt"),
		nextID:     1,
		opened:     make(map[string]bool),
		versions:   make(map[string]int),
	}
	if err := s.initTempFiles(); err != nil {
		_ = os.RemoveAll(tempDir)
		return nil, err
	}
	linters, err := lintersForMode(settings.TextCheckSpellGrammar)
	if err != nil {
		_ = os.RemoveAll(tempDir)
		return nil, err
	}
	s.currentLinters = linters

	cmd := exec.Command(bin, "--stdio") // binary path comes from executable dir, PATH, or explicit Config
	// Its own error output may quote the player, so only a failed start, which has seen no
	// text yet, reports it.
	stderr := &headBuffer{}
	cmd.Stderr = stderr
	// harper-ls stops at its start when it finds no profile folders, and Windows finds none under
	// a changed USERPROFILE. So it gets the real environment, and workspace/configuration names
	// each file it may write.
	cmd.Env = append(os.Environ(), extraEnv...)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		_ = os.RemoveAll(tempDir)
		return nil, fmt.Errorf("open harper stdin: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = stdin.Close()
		_ = os.RemoveAll(tempDir)
		return nil, fmt.Errorf("open harper stdout: %w", err)
	}
	if err := cmd.Start(); err != nil {
		_ = stdout.Close()
		_ = stdin.Close()
		_ = os.RemoveAll(tempDir)
		return nil, fmt.Errorf("start harper-ls: %w", err)
	}
	s.cmd = cmd
	s.stdin = stdin
	go s.readLoop(stdout)

	if _, err := s.request(ctx, "initialize", map[string]any{
		"processId":    nil,
		"rootUri":      fileURI(tempDir),
		"capabilities": map[string]any{},
	}, initTimeout); err != nil {
		s.close()
		return nil, fmt.Errorf("initialize harper-ls: %w (%s)%s", err, cmd.ProcessState, stderr)
	}
	if err := s.notify("initialized", map[string]any{}); err != nil {
		s.close()
		return nil, fmt.Errorf("notify initialized: %w", err)
	}
	return s, nil
}

// headBuffer keeps the first bytes that the helper writes to its error output.
type headBuffer struct {
	kept []byte
}

const maxKeptStderr = 1000

func (b *headBuffer) Write(p []byte) (int, error) {
	if room := maxKeptStderr - len(b.kept); room > 0 {
		b.kept = append(b.kept, p[:min(room, len(p))]...)
	}
	return len(p), nil
}

// String is safe only after the helper has been waited for.
func (b *headBuffer) String() string {
	text := strings.Join(strings.Fields(string(b.kept)), " ")
	if text == "" {
		return ""
	}
	return ": " + text
}

func (s *lspSession) initTempFiles() error {
	for _, dir := range []string{s.fileDict, s.ignored} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return fmt.Errorf("create harper dir %s: %w", dir, err)
		}
	}
	for _, path := range []string{s.dictPath, s.wsDict} {
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			return fmt.Errorf("create harper dict %s: %w", path, err)
		}
	}
	return nil
}

func (s *lspSession) readLoop(stdout io.Reader) {
	defer close(s.readerDone)
	r := bufio.NewReaderSize(stdout, 1<<16)
	for {
		contentLen := -1
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				s.readErr = err
				return
			}
			line = strings.TrimRight(line, "\r\n")
			if line == "" {
				break
			}
			if k, v, ok := strings.Cut(line, ":"); ok && strings.EqualFold(strings.TrimSpace(k), "content-length") {
				n, err := strconv.Atoi(strings.TrimSpace(v))
				if err != nil || n < 0 {
					s.readErr = fmt.Errorf("invalid Content-Length header %q", v)
					return
				}
				contentLen = n
			}
		}
		if contentLen <= 0 {
			continue
		}
		buf := make([]byte, contentLen)
		if _, err := io.ReadFull(r, buf); err != nil {
			s.readErr = err
			return
		}
		var m rpcMessage
		if err := json.Unmarshal(buf, &m); err != nil {
			s.readErr = fmt.Errorf("decode harper-ls message: %w", err)
			return
		}
		select {
		case s.msgs <- m:
		case <-s.stopRead:
			return
		}
	}
}

func (s *lspSession) writeMsg(v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(s.stdin, "Content-Length: %d\r\n\r\n", len(b)); err != nil {
		return err
	}
	_, err = s.stdin.Write(b)
	return err
}

func (s *lspSession) respondServerRequest(m rpcMessage) error {
	if m.Method == "workspace/configuration" {
		var p struct {
			Items []any `json:"items"`
		}
		_ = json.Unmarshal(m.Params, &p)
		cfg := map[string]any{
			"harper-ls": map[string]any{
				"linters":           s.currentLinters,
				"userDictPath":      s.dictPath,
				"workspaceDictPath": s.wsDict,
				"fileDictPath":      s.fileDict,
				"ignoredLintsPath":  s.ignored,
				"statsPath":         s.stats,
				"diagnosticDelayMs": 0,
			},
		}
		result := make([]any, len(p.Items))
		for i := range result {
			result[i] = cfg
		}
		return s.writeMsg(map[string]any{"jsonrpc": "2.0", "id": m.ID, "result": result})
	}
	return s.writeMsg(map[string]any{"jsonrpc": "2.0", "id": m.ID, "result": nil})
}

func (s *lspSession) waitFor(ctx context.Context, timeout time.Duration, pred func(rpcMessage) bool) (rpcMessage, error) {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	for {
		select {
		case m := <-s.msgs:
			if m.Method != "" && len(m.ID) > 0 {
				if err := s.respondServerRequest(m); err != nil {
					return rpcMessage{}, err
				}
				continue
			}
			if pred(m) {
				return m, nil
			}
		case <-s.readerDone:
			if s.readErr != nil {
				return rpcMessage{}, fmt.Errorf("harper-ls disconnected: %w", s.readErr)
			}
			return rpcMessage{}, errors.New("harper-ls disconnected")
		case <-ctx.Done():
			return rpcMessage{}, ctx.Err()
		case <-timer.C:
			return rpcMessage{}, fmt.Errorf("harper-ls timed out after %s", timeout)
		}
	}
}

func (s *lspSession) request(ctx context.Context, method string, params any, timeout time.Duration) (rpcMessage, error) {
	id := s.nextID
	s.nextID++
	msg := map[string]any{"jsonrpc": "2.0", "id": id, "method": method}
	if params != nil {
		msg["params"] = params
	}
	if err := s.writeMsg(msg); err != nil {
		return rpcMessage{}, err
	}
	wantID := strconv.Itoa(id)
	resp, err := s.waitFor(ctx, timeout, func(m rpcMessage) bool {
		return m.Method == "" && rawIDKey(m.ID) == wantID
	})
	if err != nil {
		return rpcMessage{}, err
	}
	if len(resp.Error) > 0 && string(resp.Error) != "null" {
		return rpcMessage{}, fmt.Errorf("harper-ls %s error: %s", method, string(resp.Error))
	}
	return resp, nil
}

func (s *lspSession) notify(method string, params any) error {
	return s.writeMsg(map[string]any{"jsonrpc": "2.0", "method": method, "params": params})
}

type lspDiagnostic struct {
	Code    json.RawMessage `json:"code"`
	Message string          `json:"message"`
	Range   lspRange        `json:"range"`
}

type lspRange struct {
	Start lspPos `json:"start"`
	End   lspPos `json:"end"`
}

type lspPos struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

func (s *lspSession) check(ctx context.Context, text string, mode settings.TextCheckMode, linters map[string]any, words []string, timeout time.Duration) (ports.TextCheckResult, error) {
	// harper-ls only rebuilds a document's linter when its dictionary changes, so
	// each check mode owns a separate document URI.
	docURI := fileURI(filepath.Join(s.tempDir, "doc-"+string(mode)+".txt"))
	s.currentLinters = linters

	dictBody := ""
	if len(words) > 0 {
		dictBody = strings.Join(words, "\n") + "\n"
	}
	if err := os.WriteFile(s.dictPath, []byte(dictBody), 0o600); err != nil {
		return ports.TextCheckResult{}, fmt.Errorf("write harper user dict: %w", err)
	}

	ver := s.versions[docURI] + 1
	s.versions[docURI] = ver
	if !s.opened[docURI] {
		if err := s.notify("textDocument/didOpen", map[string]any{
			"textDocument": map[string]any{
				"uri": docURI, "languageId": "plaintext", "version": ver, "text": text,
			},
		}); err != nil {
			return ports.TextCheckResult{}, err
		}
		s.opened[docURI] = true
	} else {
		if err := s.notify("textDocument/didChange", map[string]any{
			"textDocument":   map[string]any{"uri": docURI, "version": ver},
			"contentChanges": []any{map[string]any{"text": text}},
		}); err != nil {
			return ports.TextCheckResult{}, err
		}
	}

	diagMsg, err := s.waitFor(ctx, timeout, func(m rpcMessage) bool {
		if m.Method != "textDocument/publishDiagnostics" {
			return false
		}
		var p struct {
			URI     string `json:"uri"`
			Version *int   `json:"version"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			return false
		}
		return p.URI == docURI && (p.Version == nil || *p.Version == ver)
	})
	if err != nil {
		return ports.TextCheckResult{}, err
	}

	var diagParams struct {
		Diagnostics []lspDiagnostic `json:"diagnostics"`
	}
	if err := json.Unmarshal(diagMsg.Params, &diagParams); err != nil {
		return ports.TextCheckResult{}, fmt.Errorf("decode diagnostics: %w", err)
	}
	if len(diagParams.Diagnostics) == 0 {
		return ports.TextCheckResult{Original: text, Corrected: text}, nil
	}

	issues := make([]ports.TextIssue, 0, len(diagParams.Diagnostics))
	sugs := make([]lspSuggestion, 0, len(diagParams.Diagnostics))
	for _, d := range diagParams.Diagnostics {
		iss, sug, err := s.resolveDiagnostic(ctx, docURI, text, d, timeout)
		if err != nil {
			return ports.TextCheckResult{}, err
		}
		issues = append(issues, iss)
		sugs = append(sugs, sug)
	}
	corrected := applyFirstSuggestions(text, issues, sugs)
	return ports.TextCheckResult{Original: text, Corrected: corrected, Issues: issues}, nil
}

func (s *lspSession) resolveDiagnostic(ctx context.Context, docURI, text string, d lspDiagnostic, timeout time.Duration) (ports.TextIssue, lspSuggestion, error) {
	params := map[string]any{
		"textDocument": map[string]any{"uri": docURI},
		"range":        d.Range,
		"context": map[string]any{
			"diagnostics": []any{map[string]any{
				"code":    d.Code,
				"message": d.Message,
				"source":  "Harper",
				"range":   d.Range,
			}},
		},
	}
	resp, err := s.request(ctx, "textDocument/codeAction", params, timeout)
	if err != nil {
		return ports.TextIssue{}, lspSuggestion{}, err
	}
	var actions []struct {
		Title     string            `json:"title"`
		Command   string            `json:"command"`
		Arguments []json.RawMessage `json:"arguments"`
	}
	_ = json.Unmarshal(resp.Result, &actions)
	var lintJSON struct {
		LintKind    string          `json:"lint_kind"`
		Message     string          `json:"message"`
		Suggestions []lspSuggestion `json:"suggestions"`
	}
	found := false
	for _, a := range actions {
		if a.Command == "HarperIgnoreLint" && len(a.Arguments) >= 2 {
			if err := json.Unmarshal(a.Arguments[1], &lintJSON); err == nil {
				found = true
				break
			}
		}
	}

	startByte := lspPosToByte(text, d.Range.Start.Line, d.Range.Start.Character)
	endByte := lspPosToByte(text, d.Range.End.Line, d.Range.End.Character)
	if endByte < startByte {
		endByte = startByte
	}
	kind := ports.IssueOther
	msg := d.Message
	var first *string
	var firstRaw lspSuggestion
	if found {
		kind = lintKindToIssueKind(lintJSON.LintKind)
		if lintJSON.Message != "" {
			msg = lintJSON.Message
		}
		if len(lintJSON.Suggestions) > 0 {
			firstRaw = lintJSON.Suggestions[0]
			switch {
			case firstRaw.Remove:
				first = nil
			case firstRaw.InsertAfter != nil:
				val := string(firstRaw.InsertAfter)
				first = &val
			case firstRaw.ReplaceWith != nil:
				val := string(firstRaw.ReplaceWith)
				first = &val
			}
		}
	}
	return ports.TextIssue{
		SpanStart:  startByte,
		SpanEnd:    endByte,
		Message:    msg,
		Suggestion: first,
		Kind:       kind,
	}, firstRaw, nil
}

func (s *lspSession) close() {
	s.closeOnce.Do(func() {
		close(s.stopRead)
		if s.stdin != nil {
			_ = s.stdin.Close()
		}
		if s.cmd != nil && s.cmd.Process != nil {
			_ = s.cmd.Process.Kill()
		}
		<-s.readerDone
		if s.cmd != nil {
			_ = s.cmd.Wait()
		}
		if s.tempDir != "" {
			_ = os.RemoveAll(s.tempDir)
		}
	})
}
