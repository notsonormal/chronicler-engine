package llm_test

import (
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
)

const stubAnswer = `{"choices":[{"message":{"content":"Hello."},"finish_reason":"stop"}]}`

type capturedRequest struct {
	method  string
	path    string
	headers http.Header
	body    []byte
}

func serveCapture(t *testing.T, status int, body string, encoding string) (string, func() capturedRequest, *atomic.Int32) {
	t.Helper()
	var got capturedRequest
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		raw, _ := io.ReadAll(r.Body)
		got = capturedRequest{
			method:  r.Method,
			path:    r.URL.Path,
			headers: r.Header.Clone(),
			body:    raw,
		}
		if encoding != "" {
			w.Header().Set("Content-Encoding", encoding)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv.URL, func() capturedRequest { return got }, &hits
}

func floatPtr(v float64) *float64 { return &v }

func modelError(t *testing.T, err error) *ports.ModelError {
	t.Helper()
	var m *ports.ModelError
	if !errors.As(err, &m) {
		t.Fatalf("not a ModelError: %v", err)
	}
	return m
}

func TestProviderFamiliesMatchExactHTTPHeadersAndPayloads(t *testing.T) {
	t.Parallel()
	const wantUserAgent = "chronicler-engine" + "/" + "0.1.0"
	cases := []struct {
		name         string
		req          ports.ModelRequest
		wantBody     string
		wantHeaders  map[string]string
		absentHeader []string
	}{
		{
			name: "openrouter with routing unpinned, reasoning effort, and game session",
			req: ports.ModelRequest{
				Connection: settings.Connection{
					ID:               "conn-or",
					Provider:         settings.ProviderOpenRouter,
					Model:            "deepseek/deepseek-v4-flash",
					ReasoningEffort:  "low",
					ProviderOrder:    []string{"deepinfra", "novita"},
					PinProviderOrder: false,
				},
				APIKey:    "sk-or",
				MaxTokens: 512,
				GameID:    ident.GameID(7),
				Purpose:   "narrator",
				Messages: []ports.Message{
					{Role: ports.RoleSystem, Text: ""},
					{Role: ports.RoleSystem, Text: "<Role>sys</Role>"},
					{Role: ports.RoleUser, Text: "hi & bye"},
				},
			},
			wantBody: `{"max_tokens":512,"messages":[{"content":"<Role>sys</Role>","role":"system"},{"content":"hi & bye","role":"user"}],"model":"deepseek/deepseek-v4-flash","provider":{"allow_fallbacks":true,"order":["deepinfra","novita"]},"reasoning_effort":"low","session_id":"7d30fc87-b5d6-50d4-a2a9-4e5d581dfeaf","stream":false}`,
			wantHeaders: map[string]string{
				"Content-Type":    "application/json",
				"Accept-Encoding": "gzip, deflate",
				"User-Agent":      wantUserAgent,
				"Authorization":   "Bearer sk-or",
				"X-Title":         "Chronicler Engine",
				"HTTP-Referer":    "https://github.com/chronicler-engine",
			},
			absentHeader: []string{"x-opencode-session"},
		},
		{
			name: "nanogpt sends its key and nothing of openrouter",
			req: ports.ModelRequest{
				Connection: settings.Connection{Provider: settings.ProviderNanoGPT, Model: "m", ProviderOrder: []string{"novita"}},
				APIKey:     "sk",
				MaxTokens:  8,
				GameID:     ident.GameID(7),
			},
			wantBody:     `{"max_tokens":8,"messages":[],"model":"m","stream":false}`,
			wantHeaders:  map[string]string{"Authorization": "Bearer sk"},
			absentHeader: []string{"X-Title", "HTTP-Referer", "x-opencode-session"},
		},
		{
			name: "a custom endpoint sends the key it has",
			req: ports.ModelRequest{
				Connection: settings.Connection{Provider: settings.ProviderCustom, Model: "m", ProviderOrder: []string{"novita"}},
				APIKey:     "sk",
				MaxTokens:  8,
				GameID:     ident.GameID(7),
			},
			wantBody:     `{"max_tokens":8,"messages":[],"model":"m","stream":false}`,
			wantHeaders:  map[string]string{"Authorization": "Bearer sk"},
			absentHeader: []string{"X-Title", "HTTP-Referer", "x-opencode-session"},
		},
		{
			name: "a custom endpoint without a key sends no authorization",
			req: ports.ModelRequest{
				Connection: settings.Connection{Provider: settings.ProviderCustom, Model: "m"},
				APIKey:     "",
				MaxTokens:  8,
				GameID:     ident.GameID(7),
			},
			wantBody:     `{"max_tokens":8,"messages":[],"model":"m","stream":false}`,
			wantHeaders:  map[string]string{},
			absentHeader: []string{"Authorization", "X-Title", "HTTP-Referer", "x-opencode-session"},
		},
		{
			name: "structured answers send the schema",
			req: ports.ModelRequest{
				Connection: settings.Connection{Provider: settings.ProviderOpenCodeGo, Model: "m", StructuredAnswers: true},
				APIKey:     "sk",
				MaxTokens:  8,
				Schema:     &ports.AnswerSchema{Name: "report", Schema: json.RawMessage(`{"type":"object"}`)},
			},
			wantBody:    `{"max_tokens":8,"messages":[],"model":"m","response_format":{"json_schema":{"name":"report","schema":{"type":"object"},"strict":true},"type":"json_schema"},"stream":false}`,
			wantHeaders: map[string]string{"Authorization": "Bearer sk"},
		},
		{
			name: "no schema goes to a connection without structured answers",
			req: ports.ModelRequest{
				Connection: settings.Connection{Provider: settings.ProviderOpenCodeGo, Model: "m"},
				APIKey:     "sk",
				MaxTokens:  8,
				Schema:     &ports.AnswerSchema{Name: "report", Schema: json.RawMessage(`{"type":"object"}`)},
			},
			wantBody:    `{"max_tokens":8,"messages":[],"model":"m","stream":false}`,
			wantHeaders: map[string]string{"Authorization": "Bearer sk"},
		},
		{
			name: "openrouter picks only hosts that hold the schema",
			req: ports.ModelRequest{
				Connection: settings.Connection{Provider: settings.ProviderOpenRouter, Model: "m", StructuredAnswers: true, ProviderOrder: []string{"novita"}},
				APIKey:     "sk",
				MaxTokens:  8,
				Schema:     &ports.AnswerSchema{Name: "report", Schema: json.RawMessage(`{"type":"object"}`)},
			},
			wantBody:    `{"max_tokens":8,"messages":[],"model":"m","provider":{"allow_fallbacks":true,"order":["novita"],"require_parameters":true},"response_format":{"json_schema":{"name":"report","schema":{"type":"object"},"strict":true},"type":"json_schema"},"stream":false}`,
			wantHeaders: map[string]string{"Authorization": "Bearer sk"},
		},
		{
			name: "a schema keeps the routing of the preset",
			req: ports.ModelRequest{
				Connection: settings.Connection{Provider: settings.ProviderOpenRouter, Model: "m", StructuredAnswers: true},
				APIKey:     "sk",
				MaxTokens:  8,
				Schema:     &ports.AnswerSchema{Name: "report", Schema: json.RawMessage(`{"type":"object"}`)},
				Custom:     map[string]any{"provider": map[string]any{"sort": "price", "require_parameters": false}},
			},
			wantBody:    `{"max_tokens":8,"messages":[],"model":"m","provider":{"require_parameters":true,"sort":"price"},"response_format":{"json_schema":{"name":"report","schema":{"type":"object"},"strict":true},"type":"json_schema"},"stream":false}`,
			wantHeaders: map[string]string{"Authorization": "Bearer sk"},
		},
		{
			name: "openrouter pinned provider order and connection test without game session",
			req: ports.ModelRequest{
				Connection: settings.Connection{
					ID:               "conn-or",
					Provider:         settings.ProviderOpenRouter,
					Model:            "openai/gpt-4o-mini",
					ProviderOrder:    []string{"deepinfra"},
					PinProviderOrder: true,
				},
				APIKey:    "sk-or",
				MaxTokens: 8,
				Purpose:   "connection_test",
				Messages:  []ports.Message{{Role: ports.RoleUser, Text: "ping"}},
			},
			wantBody: `{"max_tokens":8,"messages":[{"content":"ping","role":"user"}],"model":"openai/gpt-4o-mini","provider":{"allow_fallbacks":false,"order":["deepinfra"]},"stream":false}`,
			wantHeaders: map[string]string{
				"Authorization": "Bearer sk-or",
				"X-Title":       "Chronicler Engine",
				"HTTP-Referer":  "https://github.com/chronicler-engine",
			},
			absentHeader: []string{"x-opencode-session"},
		},
		{
			name: "opencode go with game 7 quantifier session header ignores provider order",
			req: ports.ModelRequest{
				Connection: settings.Connection{
					ID:               "conn-1793000000000-a1b2c3d4",
					Provider:         settings.ProviderOpenCodeGo,
					Model:            "deepseek-v4.1-flash",
					ReasoningEffort:  "low",
					ProviderOrder:    []string{"deepinfra"},
					PinProviderOrder: true,
				},
				APIKey:    "sk-go",
				MaxTokens: 1024,
				GameID:    ident.GameID(7),
				Purpose:   "quantifier",
				Messages: []ports.Message{
					{Role: ports.RoleSystem, Text: "sys"},
					{Role: ports.RoleUser, Text: "user"},
				},
			},
			wantBody: `{"max_tokens":1024,"messages":[{"content":"sys","role":"system"},{"content":"user","role":"user"}],"model":"deepseek-v4.1-flash","reasoning_effort":"low","stream":false}`,
			wantHeaders: map[string]string{
				"Content-Type":       "application/json",
				"Accept-Encoding":    "gzip, deflate",
				"User-Agent":         wantUserAgent,
				"Authorization":      "Bearer sk-go",
				"x-opencode-session": "7d30fc87-b5d6-50d4-a2a9-4e5d581dfeaf:quantifier",
			},
			absentHeader: []string{"X-Title", "HTTP-Referer"},
		},
		{
			name: "opencode go unsaved connection test falls back to unsaved-connection",
			req: ports.ModelRequest{
				Connection: settings.Connection{
					Provider: settings.ProviderOpenCodeGo,
					Model:    "glm-5.3-flash",
				},
				APIKey:    "sk-go",
				MaxTokens: 8,
				Purpose:   "connection_test",
				Messages:  []ports.Message{},
			},
			wantBody: `{"max_tokens":8,"messages":[],"model":"glm-5.3-flash","stream":false}`,
			wantHeaders: map[string]string{
				"Authorization":      "Bearer sk-go",
				"x-opencode-session": "unsaved-connection:connection_test",
			},
			absentHeader: []string{"X-Title", "HTTP-Referer"},
		},
		{
			name: "opencode go saved connection test uses connection id",
			req: ports.ModelRequest{
				Connection: settings.Connection{
					ID:       "conn-saved",
					Provider: settings.ProviderOpenCodeGo,
					Model:    "glm-5.3-flash",
				},
				APIKey:    "sk-go",
				MaxTokens: 8,
				Purpose:   "connection_test",
				Messages:  []ports.Message{{Role: ports.RoleUser, Text: "hi"}},
			},
			wantBody: `{"max_tokens":8,"messages":[{"content":"hi","role":"user"}],"model":"glm-5.3-flash","stream":false}`,
			wantHeaders: map[string]string{
				"x-opencode-session": "conn-saved:connection_test",
			},
			absentHeader: []string{"X-Title", "HTTP-Referer"},
		},
		{
			name: "ollama strips auth even with stored key and applies samplers with engine keys winning",
			req: ports.ModelRequest{
				Connection: settings.Connection{
					ID:              "conn-local",
					Provider:        settings.ProviderOllama,
					Model:           "llama3",
					ReasoningEffort: "high",
				},
				APIKey:      "should-not-be-sent",
				MaxTokens:   321,
				Temperature: floatPtr(0.6),
				TopP:        floatPtr(0.8),
				Custom: map[string]any{
					"model":            "wrong-model",
					"messages":         []any{},
					"stream":           true,
					"max_tokens":       1,
					"temperature":      2.0,
					"reasoning_effort": "low",
					"top_k":            40,
					"stop":             []string{"END"},
				},
				GameID:  ident.GameID(7),
				Purpose: "narrator",
				Messages: []ports.Message{
					{Role: ports.RoleSystem, Text: "sys"},
					{Role: ports.RoleUser, Text: "user"},
				},
			},
			wantBody: `{"max_tokens":321,"messages":[{"content":"sys","role":"system"},{"content":"user","role":"user"}],"model":"llama3","reasoning_effort":"high","stop":["END"],"stream":false,"temperature":0.6,"top_k":40,"top_p":0.8}`,
			wantHeaders: map[string]string{
				"Content-Type":    "application/json",
				"Accept-Encoding": "gzip, deflate",
				"User-Agent":      wantUserAgent,
			},
			absentHeader: []string{"Authorization", "X-Title", "HTTP-Referer", "x-opencode-session"},
		},
		{
			name: "custom base url without api key omits authorization",
			req: ports.ModelRequest{
				Connection: settings.Connection{
					Provider: settings.ProviderOpenRouter,
					Model:    "openai/gpt-4o-mini",
				},
				MaxTokens: 16,
				Messages:  []ports.Message{{Role: ports.RoleUser, Text: "hi"}},
			},
			wantBody: `{"max_tokens":16,"messages":[{"content":"hi","role":"user"}],"model":"openai/gpt-4o-mini","stream":false}`,
			wantHeaders: map[string]string{
				"Content-Type": "application/json",
				"X-Title":      "Chronicler Engine",
				"HTTP-Referer": "https://github.com/chronicler-engine",
			},
			absentHeader: []string{"Authorization", "x-opencode-session"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			url, gotFn, hits := serveCapture(t, 200, stubAnswer, "")
			req := tc.req
			req.Connection.BaseURL = url
			reply, err := llm.New(nil).Complete(context.Background(), req)
			if err != nil {
				t.Fatalf("Complete failed: %v", err)
			}
			if hits.Load() != 1 {
				t.Fatalf("expected 1 HTTP attempt, got %d", hits.Load())
			}
			got := gotFn()
			if got.method != http.MethodPost || got.path != "/chat/completions" {
				t.Fatalf("request = %s %s, want POST /chat/completions", got.method, got.path)
			}
			for key, want := range tc.wantHeaders {
				if actual := got.headers.Get(key); actual != want {
					t.Errorf("header %s = %q, want %q", key, actual, want)
				}
			}
			for _, key := range tc.absentHeader {
				if actual := got.headers.Get(key); actual != "" {
					t.Errorf("header %s = %q, want absent", key, actual)
				}
			}
			if string(got.body) != tc.wantBody {
				t.Errorf("body mismatch:\n got: %s\nwant: %s", got.body, tc.wantBody)
			}
			if reply.RawRequest != string(got.body) {
				t.Errorf("RawRequest != sent body")
			}
			if reply.RawResponse != stubAnswer || reply.Text != "Hello." || reply.StoppedAtLimit {
				t.Errorf("unexpected reply: %+v", reply)
			}
		})
	}
}

func TestOpenCodeGoWireRequestMatchesGoldenByteForByte(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"narration.request.json", "quantifier.request.json"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join("..", "..", "application", "prompt", "testdata", "golden", name)
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var fixture struct {
				Model           string `json:"model"`
				MaxTokens       int    `json:"max_tokens"`
				ReasoningEffort string `json:"reasoning_effort"`
				Messages        []struct {
					Role    ports.ChatRole `json:"role"`
					Content string         `json:"content"`
				} `json:"messages"`
			}
			if err := json.Unmarshal(want, &fixture); err != nil {
				t.Fatal(err)
			}
			msgs := make([]ports.Message, len(fixture.Messages))
			for i, m := range fixture.Messages {
				msgs[i] = ports.Message{Role: m.Role, Text: m.Content}
			}
			url, gotFn, _ := serveCapture(t, 200, stubAnswer, "")
			req := ports.ModelRequest{
				Connection: settings.Connection{
					ID:              "opencode-go-deepseek-v4.1-flash",
					Provider:        settings.ProviderOpenCodeGo,
					Model:           fixture.Model,
					BaseURL:         url,
					ReasoningEffort: fixture.ReasoningEffort,
				},
				APIKey:    "sk-test",
				MaxTokens: fixture.MaxTokens,
				Messages:  msgs,
				Purpose:   "narrator",
			}
			if _, err := llm.New(nil).Complete(context.Background(), req); err != nil {
				t.Fatal(err)
			}
			got := gotFn().body
			if !bytes.Equal(got, want) {
				first := 0
				for first < len(got) && first < len(want) && got[first] == want[first] {
					first++
				}
				t.Fatalf("%s differs at byte %d: got len %d, want len %d\n got: %q\nwant: %q",
					name, first, len(got), len(want),
					sliceAround(got, first), sliceAround(want, first))
			}
		})
	}
}

func sliceAround(b []byte, idx int) string {
	start := max(0, idx-30)
	end := min(len(b), idx+30)
	return string(b[start:end])
}

func TestOllamaDefaultContextWindowStaysAt8192(t *testing.T) {
	t.Parallel()
	conn := settings.Connection{Provider: settings.ProviderOllama, Model: "llama3"}
	if got := conn.ResolveMaxContextTokens(); got != 8_192 {
		t.Fatalf("Ollama default max context = %d, want 8192", got)
	}
	if got := conn.BaseURLOrDefault(); got != "http://localhost:11434/v1" {
		t.Fatalf("Ollama default base URL = %q", got)
	}
}

func TestCompressedResponsesAreDecoded(t *testing.T) {
	t.Parallel()
	t.Run("gzip", func(t *testing.T) {
		var buf bytes.Buffer
		gw := gzip.NewWriter(&buf)
		_, _ = gw.Write([]byte(stubAnswer))
		_ = gw.Close()
		url, _, _ := serveCapture(t, 200, buf.String(), "gzip")
		reply, err := llm.New(nil).Complete(context.Background(), ports.ModelRequest{
			Connection: settings.Connection{Provider: settings.ProviderOpenCodeGo, Model: "m1", BaseURL: url},
			APIKey:     "k", MaxTokens: 32, Purpose: "narrator",
			Messages: []ports.Message{{Role: ports.RoleUser, Text: "hi"}},
		})
		if err != nil || reply.Text != "Hello." || reply.RawResponse != stubAnswer {
			t.Fatalf("%+v %v", reply, err)
		}
	})
	t.Run("deflate", func(t *testing.T) {
		var buf bytes.Buffer
		zw := zlib.NewWriter(&buf)
		_, _ = zw.Write([]byte(stubAnswer))
		_ = zw.Close()
		url, _, _ := serveCapture(t, 200, buf.String(), "deflate")
		reply, err := llm.New(nil).Complete(context.Background(), ports.ModelRequest{
			Connection: settings.Connection{Provider: settings.ProviderOpenCodeGo, Model: "m1", BaseURL: url},
			APIKey:     "k", MaxTokens: 32, Purpose: "narrator",
			Messages: []ports.Message{{Role: ports.RoleUser, Text: "hi"}},
		})
		if err != nil || reply.Text != "Hello." || reply.RawResponse != stubAnswer {
			t.Fatalf("%+v %v", reply, err)
		}
	})
}

func TestHTTPFailureStatusesKeepStatusBodyHeadAndSingleAttempt(t *testing.T) {
	t.Parallel()
	longBody := strings.Repeat("a", 499) + "é and more"
	cases := []struct {
		name       string
		status     int
		body       string
		wantDetail string
	}{
		{"401", 401, `{"error":"bad key"}`, `{"error":"bad key"}`},
		{"402", 402, `{"error":"no credit"}`, `{"error":"no credit"}`},
		{"403", 403, `{"error":"forbidden"}`, `{"error":"forbidden"}`},
		{"429", 429, `{"error":"rate limited"}`, `{"error":"rate limited"}`},
		{"500", 500, `{"error":"down"}`, `{"error":"down"}`},
		{"exact 500 bytes", 500, strings.Repeat("b", 500), strings.Repeat("b", 500)},
		{"501 bytes truncated", 500, strings.Repeat("c", 501), strings.Repeat("c", 500) + "..."},
		{"utf8 boundary", 500, longBody, strings.Repeat("a", 499) + "..."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			url, gotFn, hits := serveCapture(t, tc.status, tc.body, "")
			_, err := llm.New(nil).Complete(context.Background(), ports.ModelRequest{
				Connection: settings.Connection{Provider: settings.ProviderOpenRouter, Model: "m1", BaseURL: url},
				APIKey:     "k", MaxTokens: 50,
				Messages: []ports.Message{{Role: ports.RoleUser, Text: "hi"}},
			})
			m := modelError(t, err)
			if hits.Load() != 1 {
				t.Fatalf("expected 1 HTTP attempt (no transport retry), got %d", hits.Load())
			}
			if m.Kind != ports.ErrHTTP || m.Status != tc.status || m.Detail != tc.wantDetail {
				t.Fatalf("got %+v, want status=%d detail=%q", m, tc.status, tc.wantDetail)
			}
			if m.RawRequest != string(gotFn().body) {
				t.Fatal("failed call must preserve the raw request body")
			}
		})
	}
}

func TestParseHandlesUsageLimitsErrorsAndMalformedBodies(t *testing.T) {
	t.Parallel()
	int64Ptr := func(v int64) *int64 { return &v }
	cases := []struct {
		name           string
		body           string
		wantText       string
		wantCut        bool
		wantUsage      ports.TokenUsage
		wantErrKind    ports.ModelErrorKind
		wantFormat     string
		wantFinish     string
		wantDetail     string
		wantErrMissing string
	}{
		{
			name:     "normal with cached and reasoning usage",
			body:     `{"choices":[{"message":{"content":"Hello."},"finish_reason":"stop"}],"usage":{"prompt_tokens":400,"completion_tokens":120,"prompt_tokens_details":{"cached_tokens":256},"completion_tokens_details":{"reasoning_tokens":80}}}`,
			wantText: "Hello.",
			wantUsage: ports.TokenUsage{
				Prompt:     int64Ptr(400),
				Completion: int64Ptr(120),
				Cached:     int64Ptr(256),
				Reasoning:  int64Ptr(80),
			},
		},
		{
			name:     "cut with content",
			body:     `{"choices":[{"message":{"content":"the door creaks"},"finish_reason":"length"}]}`,
			wantText: "the door creaks",
			wantCut:  true,
		},
		{
			name:           "reasoning channel never becomes the answer",
			body:           `{"choices":[{"message":{"content":null,"reasoning":"Open the gate."},"finish_reason":"stop"}]}`,
			wantErrKind:    ports.ErrEmpty,
			wantFinish:     "stop",
			wantErrMissing: "Open the gate.",
		},
		{
			name:           "reasoning_content channel never becomes the answer",
			body:           `{"choices":[{"message":{"content":null,"reasoning_content":"Open the gate."},"finish_reason":"stop"}]}`,
			wantErrKind:    ports.ErrEmpty,
			wantFinish:     "stop",
			wantErrMissing: "Open the gate.",
		},
		{
			name:        "non-string content treated as empty",
			body:        `{"choices":[{"message":{"content":123},"finish_reason":"stop"}]}`,
			wantErrKind: ports.ErrEmpty,
			wantFinish:  "stop",
		},
		{
			name:        "content_filter finish reason kept on empty response",
			body:        `{"choices":[{"message":{"content":""},"finish_reason":"content_filter"}]}`,
			wantErrKind: ports.ErrEmpty,
			wantFinish:  "content_filter",
		},
		{
			name:        "budget spent with completion and reasoning counts",
			body:        `{"choices":[{"message":{"content":""},"finish_reason":"length"}],"usage":{"completion_tokens":120,"completion_tokens_details":{"reasoning_tokens":80}}}`,
			wantErrKind: ports.ErrBudgetSpent,
			wantDetail:  " (120 completion tokens, 80 of them reasoning)",
		},
		{
			name:        "budget spent with completion count only",
			body:        `{"choices":[{"message":{"content":null},"finish_reason":"length"}],"usage":{"completion_tokens":300}}`,
			wantErrKind: ports.ErrBudgetSpent,
			wantDetail:  " (300 completion tokens)",
		},
		{
			name:        "budget spent without usage",
			body:        `{"choices":[{"message":{"content":""},"finish_reason":"length"}]}`,
			wantErrKind: ports.ErrBudgetSpent,
		},
		{
			name:        "200 error object with message",
			body:        `{"error":{"message":"rate limited"}}`,
			wantErrKind: ports.ErrHTTP,
			wantDetail:  "rate limited",
		},
		{
			name:        "200 empty error object",
			body:        `{"error":{}}`,
			wantErrKind: ports.ErrHTTP,
			wantDetail:  "Unknown API error",
		},
		{
			name:        "missing choices key",
			body:        `{"id":"gen-1"}`,
			wantErrKind: ports.ErrParse,
			wantFormat:  "choices[0].message.content",
		},
		{
			name:        "empty object",
			body:        `{}`,
			wantErrKind: ports.ErrParse,
			wantFormat:  "choices[0].message.content",
		},
		{
			name:        "empty choices array",
			body:        `{"choices":[]}`,
			wantErrKind: ports.ErrParse,
			wantFormat:  "choices[0].message.content",
		},
		{
			name:        "choice missing message",
			body:        `{"choices":[{"finish_reason":"stop"}]}`,
			wantErrKind: ports.ErrParse,
			wantFormat:  "choices[0].message.content",
		},
		{
			name:        "choice null message",
			body:        `{"choices":[{"message":null}]}`,
			wantErrKind: ports.ErrParse,
			wantFormat:  "choices[0].message.content",
		},
		{
			name:        "choice non-object message",
			body:        `{"choices":[{"message":"oops"}]}`,
			wantErrKind: ports.ErrParse,
			wantFormat:  "choices[0].message.content",
		},
		{
			name:        "not json",
			body:        `not json`,
			wantErrKind: ports.ErrParse,
			wantFormat:  "valid JSON",
		},
		{
			name:        "whitespace only",
			body:        "   \n\t  ",
			wantErrKind: ports.ErrParse,
			wantFormat:  "valid JSON",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			parsed, err := llm.Parse(tc.body)
			if tc.wantErrKind == 0 {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if parsed.Text != tc.wantText || parsed.StoppedAtLimit != tc.wantCut {
					t.Fatalf("got (%q, %v), want (%q, %v)", parsed.Text, parsed.StoppedAtLimit, tc.wantText, tc.wantCut)
				}
				if !equalPtr(parsed.Usage.Prompt, tc.wantUsage.Prompt) ||
					!equalPtr(parsed.Usage.Completion, tc.wantUsage.Completion) ||
					!equalPtr(parsed.Usage.Reasoning, tc.wantUsage.Reasoning) ||
					!equalPtr(parsed.Usage.Cached, tc.wantUsage.Cached) {
					t.Fatalf("usage = %+v, want %+v", parsed.Usage, tc.wantUsage)
				}
				return
			}
			m := modelError(t, err)
			if m.Kind != tc.wantErrKind {
				t.Fatalf("kind = %d, want %d (%v)", m.Kind, tc.wantErrKind, m)
			}
			if tc.wantFormat != "" && m.ExpectedFormat != tc.wantFormat {
				t.Errorf("ExpectedFormat = %q, want %q", m.ExpectedFormat, tc.wantFormat)
			}
			if tc.wantFinish != "" && m.FinishReason != tc.wantFinish {
				t.Errorf("FinishReason = %q, want %q", m.FinishReason, tc.wantFinish)
			}
			if tc.wantDetail != "" && m.Detail != tc.wantDetail {
				t.Errorf("Detail = %q, want %q", m.Detail, tc.wantDetail)
			}
			if tc.wantErrMissing != "" && strings.Contains(m.Error(), tc.wantErrMissing) {
				t.Errorf("error leaked hidden channel text: %q", m.Error())
			}
		})
	}
}

func equalPtr(a, b *int64) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func TestAnUnreachableServerIsANetworkFailure(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()
	_, err := llm.New(nil).Complete(context.Background(), ports.ModelRequest{
		Connection: settings.Connection{Provider: settings.ProviderOllama, Model: "llama3", BaseURL: url},
		MaxTokens:  16,
		Messages:   []ports.Message{{Role: ports.RoleUser, Text: "hi"}},
	})
	if m := modelError(t, err); m.Kind != ports.ErrNetwork || !strings.Contains(m.URL, "/chat/completions") {
		t.Fatalf("%+v", m)
	}
}

func TestADeadlineComesBackAsTheContextError(t *testing.T) {
	t.Parallel()
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	t.Cleanup(func() { close(release); srv.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, err := llm.New(nil).Complete(ctx, ports.ModelRequest{
		Connection: settings.Connection{Provider: settings.ProviderOllama, Model: "llama3", BaseURL: srv.URL},
		MaxTokens:  16,
		Messages:   []ports.Message{{Role: ports.RoleUser, Text: "hi"}},
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("%v", err)
	}
}

func TestOversizedGzipResponseIsRejected(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	chunk := bytes.Repeat([]byte("a"), 64<<10)
	for written := 0; written <= 16<<20; written += len(chunk) {
		if _, err := gw.Write(chunk); err != nil {
			t.Fatal(err)
		}
	}
	if err := gw.Close(); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(buf.Bytes())
	}))
	t.Cleanup(srv.Close)

	_, err := llm.New(nil).Complete(context.Background(), ports.ModelRequest{
		Connection: settings.Connection{Provider: settings.ProviderOllama, Model: "llama3", BaseURL: srv.URL},
		MaxTokens:  16,
		Messages:   []ports.Message{{Role: ports.RoleUser, Text: "hi"}},
	})
	m := modelError(t, err)
	if m.Kind != ports.ErrNetwork || !strings.Contains(m.Detail, "exceeded") {
		t.Fatalf("unexpected error: %+v", m)
	}
}

func TestRetryAfterHeaderParsing(t *testing.T) {
	t.Parallel()
	futureDate := time.Now().Add(20 * time.Second).UTC().Format(http.TimeFormat)
	pastDate := time.Now().Add(-10 * time.Second).UTC().Format(http.TimeFormat)

	cases := []struct {
		name      string
		status    int
		header    string
		hasHeader bool
		check     func(t *testing.T, d time.Duration)
	}{
		{
			name:      "delta seconds",
			status:    429,
			header:    "7",
			hasHeader: true,
			check: func(t *testing.T, d time.Duration) {
				if d != 7*time.Second {
					t.Fatalf("RetryAfter = %v, want 7s", d)
				}
			},
		},
		{
			name:      "trimmed delta seconds on 503",
			status:    503,
			header:    "  12  ",
			hasHeader: true,
			check: func(t *testing.T, d time.Duration) {
				if d != 12*time.Second {
					t.Fatalf("RetryAfter = %v, want 12s", d)
				}
			},
		},
		{
			name:      "future http date",
			status:    429,
			header:    futureDate,
			hasHeader: true,
			check: func(t *testing.T, d time.Duration) {
				if d < 10*time.Second || d > 21*time.Second {
					t.Fatalf("RetryAfter = %v, want between 10s and 21s", d)
				}
			},
		},
		{
			name:      "zero",
			status:    429,
			header:    "0",
			hasHeader: true,
			check: func(t *testing.T, d time.Duration) {
				if d != 0 {
					t.Fatalf("RetryAfter = %v, want 0", d)
				}
			},
		},
		{
			name:      "negative",
			status:    429,
			header:    "-5",
			hasHeader: true,
			check: func(t *testing.T, d time.Duration) {
				if d != 0 {
					t.Fatalf("RetryAfter = %v, want 0", d)
				}
			},
		},
		{
			name:      "past http date",
			status:    429,
			header:    pastDate,
			hasHeader: true,
			check: func(t *testing.T, d time.Duration) {
				if d != 0 {
					t.Fatalf("RetryAfter = %v, want 0", d)
				}
			},
		},
		{
			name:      "garbage",
			status:    429,
			header:    "soon",
			hasHeader: true,
			check: func(t *testing.T, d time.Duration) {
				if d != 0 {
					t.Fatalf("RetryAfter = %v, want 0", d)
				}
			},
		},
		{
			name:      "missing header",
			status:    429,
			hasHeader: false,
			check: func(t *testing.T, d time.Duration) {
				if d != 0 {
					t.Fatalf("RetryAfter = %v, want 0", d)
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var hits atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				hits.Add(1)
				if tc.hasHeader {
					w.Header().Set("Retry-After", tc.header)
				}
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(`{"error":"busy"}`))
			}))
			t.Cleanup(srv.Close)

			_, err := llm.New(nil).Complete(context.Background(), ports.ModelRequest{
				Connection: settings.Connection{Provider: settings.ProviderOpenRouter, Model: "m1", BaseURL: srv.URL},
				APIKey:     "k",
				MaxTokens:  16,
				Messages:   []ports.Message{{Role: ports.RoleUser, Text: "hi"}},
			})
			if hits.Load() != 1 {
				t.Fatalf("expected 1 HTTP attempt, got %d", hits.Load())
			}
			m := modelError(t, err)
			if m.Kind != ports.ErrHTTP || m.Status != tc.status {
				t.Fatalf("got %+v, want ErrHTTP %d", m, tc.status)
			}
			tc.check(t, m.RetryAfter)
		})
	}
}

func TestParseRetryAfterExact(t *testing.T) {
	t.Parallel()
	fixedNow := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name   string
		header string
		want   time.Duration
	}{
		{"delta seconds", "15", 15 * time.Second},
		{"trimmed delta seconds", "  42  ", 42 * time.Second},
		{"overflow digits", "999999999999999999999999", time.Duration(math.MaxInt64)},
		{"plus prefix rejected", "+5", 0},
		{"zero", "0", 0},
		{"negative", "-5", 0},
		{"negative overflow", "-999999999999999999999999", 0},
		{"exact future http date", "Mon, 01 Jun 2026 12:00:25 GMT", 25 * time.Second},
		{"exact current http date", "Mon, 01 Jun 2026 12:00:00 GMT", 0},
		{"exact past http date", "Mon, 01 Jun 2026 11:59:45 GMT", 0},
		{"invalid string", "not-a-delay", 0},
		{"decimal string", "1.5", 0},
		{"empty", "", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := llm.ParseRetryAfter(tc.header, fixedNow); got != tc.want {
				t.Fatalf("ParseRetryAfter(%q) = %v, want %v", tc.header, got, tc.want)
			}
		})
	}
}
