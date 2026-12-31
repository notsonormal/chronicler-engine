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
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
)

const (
	failureBodyHeadBytes = 500
	// OpenCode Go requires a User-Agent header.
	userAgentProduct = "chronicler-engine"
	engineVersion    = "0.1.0"
	userAgent        = userAgentProduct + "/" + engineVersion
	// OpenRouter uses HTTP-Referer alongside X-Title for usage rankings.
	openRouterReferer      = "https://github.com/chronicler-engine"
	maxResponseBytes       = 16 << 20
	defaultConnectTimeout  = 20 * time.Second
	defaultKeepAlive       = 30 * time.Second
	unsavedConnectionOwner = "unsaved-connection"
)

var ErrRedirectsDisabled = errors.New("HTTP redirects are disabled")

var gameSessionNamespace = [16]byte{
	0x63, 0x68, 0x72, 0x6f, 0x6e, 0x69, 0x63, 0x6c,
	0x65, 0x72, 0x2d, 0x67, 0x61, 0x6d, 0x65, 0x31,
}

type Client struct {
	http                  *http.Client
	blockRedirects        bool
	demo                  settings.DemoPolicy
	lockedBaseURLOverride string
}

type Option func(*Client)

func WithBlockRedirects() Option {
	return func(c *Client) { c.blockRedirects = true }
}

func WithDemoPolicy(policy settings.DemoPolicy) Option {
	return func(c *Client) { c.demo = policy }
}

func WithLockedBaseURLOverride(baseURL string) Option {
	return func(c *Client) { c.lockedBaseURLOverride = strings.TrimSpace(baseURL) }
}

// Leave http.Client.Timeout unset so each call's context deadline governs it.
func New(h *http.Client) *Client {
	return NewWithOptions(h)
}

func NewWithOptions(h *http.Client, opts ...Option) *Client {
	c := &Client{}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	var hc http.Client
	if h != nil {
		hc = *h
	} else {
		hc = http.Client{Transport: defaultTransport()}
	}
	if c.blockRedirects {
		hc.CheckRedirect = func(*http.Request, []*http.Request) error {
			return ErrRedirectsDisabled
		}
	}
	c.http = &hc
	return c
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

type responseFormat struct {
	JSONSchema jsonSchema `json:"json_schema"`
	Type       string     `json:"type"`
}

type jsonSchema struct {
	Name   string          `json:"name"`
	Schema json.RawMessage `json:"schema"`
	Strict bool            `json:"strict"`
}

func (c *Client) Complete(ctx context.Context, req ports.ModelRequest) (ports.ModelReply, error) {
	conn := req.Connection
	raw, err := buildPayload(req)
	if err != nil {
		return ports.ModelReply{}, err
	}
	reply := ports.ModelReply{RawRequest: string(raw), Backend: conn.ProviderLabel(), Model: conn.Model}
	baseURL, err := c.resolveBaseURL(conn)
	targetURL := baseURL + "/chat/completions"
	if err != nil {
		return reply, &ports.ModelError{Kind: ports.ErrNetwork, URL: targetURL, Detail: err.Error(), RawRequest: reply.RawRequest}
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(raw))
	if err != nil {
		return reply, &ports.ModelError{Kind: ports.ErrNetwork, URL: targetURL, Detail: err.Error(), RawRequest: reply.RawRequest}
	}
	setRequestHeaders(httpReq, req)
	response, err := c.http.Do(httpReq)
	if err != nil {
		if response != nil && response.Body != nil {
			_ = response.Body.Close()
		}
		return reply, transportFailure(ctx, err, targetURL, "Request failed", reply.RawRequest)
	}
	defer func() { _ = response.Body.Close() }()
	data, err := readResponseBody(response)
	if err != nil {
		return reply, transportFailure(ctx, err, targetURL, "Failed to read response body", reply.RawRequest)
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

func (c *Client) resolveBaseURL(conn settings.Connection) (string, error) {
	baseURL := conn.BaseURLOrDefault()
	if !c.demo.Enabled {
		return baseURL, nil
	}
	if err := c.demo.ValidateCallConnection(conn); err != nil {
		return baseURL, err
	}
	if c.demo.IsLockedConnection(conn.ID) && c.lockedBaseURLOverride != "" {
		return strings.TrimRight(c.lockedBaseURLOverride, "/"), nil
	}
	if baseURL != conn.DefaultBaseURL() {
		return baseURL, fmt.Errorf("demo mode refuses custom base URL %q", baseURL)
	}
	parsed, err := url.Parse(baseURL)
	if err != nil || parsed.Scheme != "https" || parsed.User != nil {
		return baseURL, fmt.Errorf("demo mode refuses invalid destination URL %q", baseURL)
	}
	if parsed.Host != "openrouter.ai" && parsed.Host != "opencode.ai" {
		return baseURL, fmt.Errorf("demo mode refuses disallowed host %q", parsed.Host)
	}
	return baseURL, nil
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
		body["provider"] = map[string]any{
			"allow_fallbacks": !conn.PinProviderOrder,
			"order":           conn.ProviderOrder,
		}
	}
	if conn.StructuredAnswers && req.Schema != nil {
		body["response_format"] = responseFormat{
			Type:       "json_schema",
			JSONSchema: jsonSchema{Name: req.Schema.Name, Schema: req.Schema.Schema, Strict: true},
		}
		if conn.SupportsRouting() {
			// Without this, OpenRouter can pick a host that ignores the schema.
			routing := map[string]any{}
			if set, ok := body["provider"].(map[string]any); ok {
				maps.Copy(routing, set)
			}
			routing["require_parameters"] = true
			body["provider"] = routing
		}
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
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
	if conn.TakesAPIKey() && req.APIKey != "" {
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
	sum[6] = (sum[6] & 0x0f) | 0x50
	sum[8] = (sum[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		sum[0:4], sum[4:6], sum[6:8], sum[8:10], sum[10:16])
}

// Setting Accept-Encoding disables net/http's automatic decompression.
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

// Return ctx.Err() unwrapped so the caller can distinguish timeout from Stop.
func transportFailure(ctx context.Context, err error, url, step, rawRequest string) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return &ports.ModelError{Kind: ports.ErrNetwork, URL: url, Detail: step + ": " + err.Error(), RawRequest: rawRequest}
}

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

func Parse(raw string) (ParsedAnswer, error) {
	trimmed := strings.TrimLeftFunc(raw, unicode.IsSpace)
	var r response
	if err := json.Unmarshal([]byte(trimmed), &r); err != nil {
		return ParsedAnswer{}, &ports.ModelError{Kind: ports.ErrParse, ExpectedFormat: ports.ParseFormatValidJSON, Detail: err.Error()}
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
		ExpectedFormat: ports.ParseFormatChoiceContent,
		Detail:         "the response has no choices[0].message",
	}
}
