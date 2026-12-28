// Package llm is the chat-completions client shared by OpenRouter, OpenCode Go, and
// Ollama. It sends one non-streaming POST with provider-specific headers and routing,
// decodes compressed bodies, parses choices and token usage, and maps errors to
// ports.ModelError. Model-specific prompt and answer adjustments live in workarounds.go.
package llm

import (
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"context"
	"crypto/sha1"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
)

const (
	// failureBodyHeadBytes is how much of the body of a refused call the failure line keeps.
	failureBodyHeadBytes = 500
	// engineVersion accompanies userAgentProduct in the User-Agent header requested by OpenCode Go.
	userAgentProduct = "chronicler-engine"
	engineVersion    = "0.1.0"
	userAgent        = userAgentProduct + "/" + engineVersion
	// openRouterReferer accompanies X-Title for OpenRouter usage rankings.
	openRouterReferer = "https://github.com/chronicler-engine"
	// maxResponseBytes bounds decoded HTTP response bodies so compressed payloads cannot exhaust memory.
	maxResponseBytes = 16 << 20
	// defaultConnectTimeout bounds TCP dial time separately from the per-call context deadline.
	defaultConnectTimeout = 20 * time.Second
	defaultKeepAlive      = 30 * time.Second
	// unsavedConnectionOwner matches the session-header fallback when testing an unsaved form.
	unsavedConnectionOwner = "unsaved-connection"
)

// gameSessionNamespace is fixed so a Game keeps the same UUIDv5 session ID across restarts.
var gameSessionNamespace = [16]byte{
	0x63, 0x68, 0x72, 0x6f, 0x6e, 0x69, 0x63, 0x6c,
	0x65, 0x72, 0x2d, 0x67, 0x61, 0x6d, 0x65, 0x31,
}

// Client makes the calls. One Client serves every Connection so connections are pooled.
type Client struct {
	http *http.Client
}

// New returns a Client. When h is nil, it builds a shared pooled transport with an explicit
// dial timeout and no client-level Timeout so CallTimeoutSecs on the context governs each call.
func New(h *http.Client) *Client {
	if h == nil {
		h = &http.Client{Transport: defaultTransport()}
	}
	return &Client{http: h}
}

func defaultTransport() *http.Transport {
	dialer := &net.Dialer{
		Timeout:   defaultConnectTimeout,
		KeepAlive: defaultKeepAlive,
	}
	if base, ok := http.DefaultTransport.(*http.Transport); ok {
		tr := base.Clone()
		tr.DialContext = dialer.DialContext
		return tr
	}
	return &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           dialer.DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
}

// Fields are declared in alphabetical order to match sorted-key JSON output.
type chatMessage struct {
	Content string `json:"content"`
	Role    string `json:"role"`
}

type providerRouting struct {
	AllowFallbacks bool     `json:"allow_fallbacks"`
	Order          []string `json:"order"`
}

// Complete posts one non-streaming chat-completions request. A context cancellation or
// deadline comes back as the context error so the caller can distinguish timeout from Stop.
func (c *Client) Complete(ctx context.Context, req ports.ModelRequest) (ports.ModelReply, error) {
	conn := req.Connection
	raw, err := buildPayload(req)
	if err != nil {
		return ports.ModelReply{}, err
	}
	reply := ports.ModelReply{RawRequest: string(raw), Backend: conn.ProviderLabel(), Model: conn.Model}
	url := conn.BaseURLOrDefault() + "/chat/completions"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return reply, &ports.ModelError{Kind: ports.ErrNetwork, URL: url, Detail: err.Error(), RawRequest: reply.RawRequest}
	}
	setRequestHeaders(httpReq, req)
	response, err := c.http.Do(httpReq)
	if err != nil {
		return reply, transportFailure(ctx, err, url, "Request failed", reply.RawRequest)
	}
	defer func() { _ = response.Body.Close() }()
	data, err := readResponseBody(response)
	if err != nil {
		return reply, transportFailure(ctx, err, url, "Failed to read response body", reply.RawRequest)
	}
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return reply, &ports.ModelError{
			Kind:       ports.ErrHTTP,
			Status:     response.StatusCode,
			Detail:     head(string(data)),
			RetryAfter: parseRetryAfter(response.Header.Get("Retry-After"), time.Now()),
			RawRequest: reply.RawRequest,
		}
	}
	reply.RawResponse = string(data)
	parsed, err := Parse(reply.RawResponse)
	if err != nil {
		var model *ports.ModelError
		if errors.As(err, &model) {
			model.RawRequest, model.RawResponse = reply.RawRequest, reply.RawResponse
		}
		return reply, err
	}
	reply.Text = parsed.Text
	reply.StoppedAtLimit = parsed.StoppedAtLimit
	reply.Usage = parsed.Usage
	return reply, nil
}

func buildPayload(req ports.ModelRequest) ([]byte, error) {
	conn := req.Connection
	messages := make([]chatMessage, 0, len(req.Messages))
	for _, m := range req.Messages {
		if m.Role == ports.RoleSystem && m.Text == "" {
			continue
		}
		messages = append(messages, chatMessage{Content: m.Text, Role: string(m.Role)})
	}
	body := make(map[string]any, len(req.Custom)+8)
	maps.Copy(body, req.Custom)
	body["model"] = conn.Model
	body["messages"] = messages
	body["stream"] = false
	body["max_tokens"] = req.MaxTokens
	if req.Temperature != nil {
		body["temperature"] = *req.Temperature
	}
	if req.TopP != nil {
		body["top_p"] = *req.TopP
	}
	if conn.SendsGameSession() && req.GameID != 0 {
		body["session_id"] = gameSession(req.GameID)
	}
	if conn.ReasoningEffort != "" {
		body["reasoning_effort"] = conn.ReasoningEffort
	}
	if conn.SupportsRouting() && len(conn.ProviderOrder) > 0 {
		body["provider"] = providerRouting{
			AllowFallbacks: !conn.PinProviderOrder,
			Order:          conn.ProviderOrder,
		}
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	// Keep XML prompt tags (<Role>, <PlayerInput>, etc.) literal rather than \u003c-escaped.
	enc.SetEscapeHTML(false)
	if err := enc.Encode(body); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

func setRequestHeaders(httpReq *http.Request, req ports.ModelRequest) {
	conn := req.Connection
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept-Encoding", "gzip, deflate")
	httpReq.Header.Set("User-Agent", userAgent)
	// Providers without a key environment variable never receive an Authorization header,
	// even when a key happens to be stored on the Connection.
	if conn.APIKeyEnvVar() != "" && req.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+req.APIKey)
	}
	if title := conn.AttributionTitle(); title != "" {
		httpReq.Header.Set("X-Title", title)
		httpReq.Header.Set("HTTP-Referer", openRouterReferer)
	}
	if header := conn.SessionHeader(); header != "" {
		httpReq.Header.Set(header, sessionHeaderValue(conn, req.GameID, req.Purpose))
	}
}

func sessionHeaderValue(conn settings.Connection, gameID ident.GameID, purpose string) string {
	owner := unsavedConnectionOwner
	if gameID != 0 {
		owner = gameSession(gameID)
	} else if conn.ID != "" {
		owner = string(conn.ID)
	}
	return owner + ":" + purpose
}

func gameSession(gameID ident.GameID) string {
	var name [8]byte
	binary.BigEndian.PutUint64(name[:], uint64(gameID))
	h := sha1.New()
	_, _ = h.Write(gameSessionNamespace[:])
	_, _ = h.Write(name[:])
	var sum [20]byte
	h.Sum(sum[:0])
	// Stamp UUIDv5 version (5) and RFC 9562 variant (10xx).
	sum[6] = (sum[6] & 0x0f) | 0x50
	sum[8] = (sum[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		sum[0:4], sum[4:6], sum[6:8], sum[8:10], sum[10:16])
}

// readResponseBody decodes gzip and deflate responses explicitly because setting
// Accept-Encoding on the request disables net/http's automatic decompression,
// capping the decoded stream at maxResponseBytes.
func readResponseBody(resp *http.Response) ([]byte, error) {
	var reader io.Reader = resp.Body
	switch strings.ToLower(strings.TrimSpace(resp.Header.Get("Content-Encoding"))) {
	case "", "identity":
	case "gzip":
		gr, err := gzip.NewReader(resp.Body)
		if err != nil {
			return nil, err
		}
		defer func() { _ = gr.Close() }()
		reader = gr
	case "deflate":
		zr, err := zlib.NewReader(resp.Body)
		if err != nil {
			return nil, err
		}
		defer func() { _ = zr.Close() }()
		reader = zr
	default:
		return nil, fmt.Errorf("unsupported Content-Encoding %q", resp.Header.Get("Content-Encoding"))
	}
	data, err := io.ReadAll(io.LimitReader(reader, maxResponseBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxResponseBytes {
		return nil, fmt.Errorf("response body exceeded %d bytes", maxResponseBytes)
	}
	return data, nil
}

// parseRetryAfter parses a Retry-After header as delta-seconds or an HTTP-date relative to now.
// Missing, invalid, or non-positive values return 0.
func parseRetryAfter(header string, now time.Time) time.Duration {
	s := strings.TrimSpace(header)
	if s == "" {
		return 0
	}
	if !strings.HasPrefix(s, "+") {
		secs, err := strconv.ParseInt(s, 10, 64)
		if err == nil {
			if secs <= 0 {
				return 0
			}
			const maxSecs = math.MaxInt64 / int64(time.Second)
			if secs > maxSecs {
				return time.Duration(math.MaxInt64)
			}
			return time.Duration(secs) * time.Second
		}
		if errors.Is(err, strconv.ErrRange) && isASCIIDigits(s) {
			return time.Duration(math.MaxInt64)
		}
	}
	if when, err := http.ParseTime(s); err == nil {
		if d := when.Sub(now); d > 0 {
			return d
		}
	}
	return 0
}

func isASCIIDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// transportFailure keeps a context error as it is, so the caller can tell a timeout from a Stop.
func transportFailure(ctx context.Context, err error, url, step, rawRequest string) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return &ports.ModelError{Kind: ports.ErrNetwork, URL: url, Detail: step + ": " + err.Error(), RawRequest: rawRequest}
}

// head is the start of a body, cut at a character boundary.
func head(body string) string {
	if len(body) <= failureBodyHeadBytes {
		return body
	}
	end := failureBodyHeadBytes
	for end > 0 && !isBoundary(body, end) {
		end--
	}
	return body[:end] + "..."
}

func isBoundary(s string, i int) bool { return i >= len(s) || s[i]&0xC0 != 0x80 }

// ParsedAnswer is the extracted text, cutoff flag, and token usage from a 200 response.
type ParsedAnswer struct {
	Text           string
	StoppedAtLimit bool
	Usage          ports.TokenUsage
}

type responseUsage struct {
	PromptTokens        *int64 `json:"prompt_tokens"`
	CompletionTokens    *int64 `json:"completion_tokens"`
	PromptTokensDetails *struct {
		CachedTokens *int64 `json:"cached_tokens"`
	} `json:"prompt_tokens_details"`
	CompletionTokensDetails *struct {
		ReasoningTokens *int64 `json:"reasoning_tokens"`
	} `json:"completion_tokens_details"`
}

func (u *responseUsage) toTokenUsage() ports.TokenUsage {
	if u == nil {
		return ports.TokenUsage{}
	}
	out := ports.TokenUsage{
		Prompt:     u.PromptTokens,
		Completion: u.CompletionTokens,
	}
	if u.PromptTokensDetails != nil {
		out.Cached = u.PromptTokensDetails.CachedTokens
	}
	if u.CompletionTokensDetails != nil {
		out.Reasoning = u.CompletionTokensDetails.ReasoningTokens
	}
	return out
}

type response struct {
	Error   json.RawMessage `json:"error"`
	Choices []struct {
		Message      json.RawMessage `json:"message"`
		FinishReason *string         `json:"finish_reason"`
	} `json:"choices"`
	Usage *responseUsage `json:"usage"`
}

// Parse reads the body of a 200 answer. Only string `choices[0].message.content` can
// become the answer: reasoning and reasoning_content channels are ignored.
func Parse(raw string) (ParsedAnswer, error) {
	trimmed := strings.TrimLeftFunc(raw, unicode.IsSpace)
	var r response
	if err := json.Unmarshal([]byte(trimmed), &r); err != nil {
		return ParsedAnswer{}, &ports.ModelError{Kind: ports.ErrParse, ExpectedFormat: "valid JSON", Detail: err.Error()}
	}
	if len(r.Error) > 0 && string(bytes.TrimSpace(r.Error)) != "null" {
		var e struct {
			Message string `json:"message"`
		}
		message := "Unknown API error"
		if json.Unmarshal(r.Error, &e) == nil && e.Message != "" {
			message = e.Message
		}
		return ParsedAnswer{}, &ports.ModelError{Kind: ports.ErrHTTP, Status: 200, Detail: message}
	}
	if len(r.Choices) == 0 {
		return ParsedAnswer{}, missingMessageError()
	}
	rawMsg := bytes.TrimSpace(r.Choices[0].Message)
	if len(rawMsg) == 0 || rawMsg[0] != '{' {
		return ParsedAnswer{}, missingMessageError()
	}
	var msg struct {
		Content json.RawMessage `json:"content"`
	}
	if err := json.Unmarshal(rawMsg, &msg); err != nil {
		return ParsedAnswer{}, missingMessageError()
	}
	finish := ""
	if r.Choices[0].FinishReason != nil {
		finish = *r.Choices[0].FinishReason
	}
	usage := r.Usage.toTokenUsage()
	var content string
	if len(msg.Content) > 0 && json.Unmarshal(msg.Content, &content) == nil && strings.TrimSpace(content) != "" {
		return ParsedAnswer{Text: content, StoppedAtLimit: finish == "length", Usage: usage}, nil
	}
	if finish == "length" {
		return ParsedAnswer{}, &ports.ModelError{Kind: ports.ErrBudgetSpent, Detail: usage.String()}
	}
	return ParsedAnswer{}, &ports.ModelError{Kind: ports.ErrEmpty, FinishReason: finish}
}

func missingMessageError() *ports.ModelError {
	return &ports.ModelError{
		Kind:           ports.ErrParse,
		ExpectedFormat: "choices[0].message.content",
		Detail:         "the response has no choices[0].message",
	}
}
