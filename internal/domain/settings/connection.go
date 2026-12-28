package settings

import (
	"errors"
	"strconv"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
)

// The defaults of a Connection that leaves a limit out.
const (
	DefaultMaxHistoryTokens = 24_576
	DefaultMaxOutputTokens  = 32_768
	DefaultCallTimeoutSecs  = 180
)

// ReasoningEffort values accepted by OpenRouter-compatible chat-completions providers.
const (
	EffortOff     = "none"
	EffortMinimal = "minimal"
	EffortLow     = "low"
	EffortMedium  = "medium"
	EffortHigh    = "high"
	EffortXHigh   = "xhigh"
	EffortMax     = "max"
)

// AllReasoningEfforts lists the valid reasoning effort values in form order.
var AllReasoningEfforts = []string{
	EffortOff,
	EffortMinimal,
	EffortLow,
	EffortMedium,
	EffortHigh,
	EffortXHigh,
	EffortMax,
}

// SelectableProviders lists the providers offered by the Connection form, in order.
// ProviderMock is reserved for tests.
var SelectableProviders = []string{
	ProviderOpenRouter,
	ProviderOpenCodeGo,
	ProviderOllama,
}

type provider struct {
	wireID           string
	label            string
	baseURL          string
	apiKeyEnv        string
	maxContextTokens int
	attributionTitle string
	supportsRouting  bool
	sendsGameSession bool
	sessionHeader    string
}

var providers = map[string]provider{
	ProviderOpenRouter: {
		wireID:           "openrouter",
		label:            "OpenRouter",
		baseURL:          "https://openrouter.ai/api/v1",
		apiKeyEnv:        "OPENROUTER_API_KEY",
		maxContextTokens: 32_768,
		attributionTitle: "Chronicler Engine",
		supportsRouting:  true,
		sendsGameSession: true,
	},
	ProviderOpenCodeGo: {
		wireID:           "opencode-go",
		label:            "OpenCode Go",
		baseURL:          "https://opencode.ai/zen/go/v1",
		apiKeyEnv:        "OPENCODE_GO_API_KEY",
		maxContextTokens: 32_768,
		sessionHeader:    "x-opencode-session",
	},
	ProviderOllama: {
		wireID:           "ollama",
		label:            "Ollama",
		baseURL:          "http://localhost:11434/v1",
		maxContextTokens: 8_192,
	},
	ProviderMock: {
		wireID:           "mock",
		label:            "Mock",
		maxContextTokens: 4_096,
	},
}

// ParseProvider maps a form wire ID to its stored provider name.
// Unknown values fail so a typo cannot silently fall back to Mock.
func ParseProvider(wireID string) (string, error) {
	for name, p := range providers {
		if p.wireID == wireID {
			return name, nil
		}
	}
	return "", errtext.Errorf("Unknown LLM backend '%s'", wireID)
}

// ProviderWireID returns the form wire ID for provider, or provider if unknown.
func ProviderWireID(provider string) string {
	if p, ok := providers[provider]; ok {
		return p.wireID
	}
	return provider
}

// ProviderLabelOf returns the display label for provider, or provider if unknown.
func ProviderLabelOf(provider string) string {
	if p, ok := providers[provider]; ok {
		return p.label
	}
	return provider
}

// ReasoningEffortLabel returns the form option label for a reasoning effort value.
func ReasoningEffortLabel(value string) string {
	switch value {
	case EffortOff:
		return "None (reasoning off)"
	case EffortMinimal:
		return "Minimal"
	case EffortLow:
		return "Low"
	case EffortMedium:
		return "Medium"
	case EffortHigh:
		return "High"
	case EffortXHigh:
		return "Extra high"
	case EffortMax:
		return "Max"
	default:
		return value
	}
}

// ParseReasoningEffort validates a reasoning effort form value. Empty or whitespace means
// the provider default ("").
func ParseReasoningEffort(raw string) (string, error) {
	typed := strings.TrimSpace(raw)
	if typed == "" {
		return "", nil
	}
	for _, effort := range AllReasoningEfforts {
		if typed == effort {
			return effort, nil
		}
	}
	return "", errtext.New("Reasoning effort must be one of the listed values, or empty for the provider default")
}

// ParseProviderOrder splits a comma-separated provider order list, trimming entries and dropping blanks.
func ParseProviderOrder(raw string) []string {
	var out []string
	for part := range strings.SplitSeq(raw, ",") {
		if host := strings.TrimSpace(part); host != "" {
			out = append(out, host)
		}
	}
	return out
}

// ParseOptionalPositiveInt parses an optional positive whole-number form field.
// Empty or whitespace returns 0; invalid input returns refusal.
func ParseOptionalPositiveInt(raw, refusal string) (int, error) {
	typed := strings.TrimSpace(raw)
	if typed == "" {
		return 0, nil
	}
	n, err := strconv.ParseUint(typed, 10, 32)
	if err != nil || n == 0 {
		return 0, errors.New(refusal)
	}
	return int(n), nil
}

// ProviderLabel is the name that the dashboard and the call records show.
func (c Connection) ProviderLabel() string { return ProviderLabelOf(c.Provider) }

// BaseURLOrDefault is the address of the Connection: its own, else its provider's.
func (c Connection) BaseURLOrDefault() string {
	if c.BaseURL != "" {
		return c.BaseURL
	}
	return providers[c.Provider].baseURL
}

// APIKeyEnvVar is the variable that holds the key of the provider, empty for a provider
// that takes none.
func (c Connection) APIKeyEnvVar() string { return providers[c.Provider].apiKeyEnv }

// APIKeyEnvVarAtDefaultAddress is APIKeyEnvVar, but empty when the Connection uses another
// address than its provider's: the variable goes only to the default address.
func (c Connection) APIKeyEnvVarAtDefaultAddress() string {
	if c.BaseURLOrDefault() != providers[c.Provider].baseURL {
		return ""
	}
	return c.APIKeyEnvVar()
}

// DefaultBaseURL is the address of the provider.
func (c Connection) DefaultBaseURL() string { return providers[c.Provider].baseURL }

// AttributionTitle returns the X-Title header value sent with HTTP-Referer, or empty if unused.
func (c Connection) AttributionTitle() string { return providers[c.Provider].attributionTitle }

// SupportsRouting reports whether the provider accepts OpenRouter-style provider order routing.
func (c Connection) SupportsRouting() bool { return providers[c.Provider].supportsRouting }

// SendsGameSession reports whether the provider accepts a session_id field in the JSON body.
func (c Connection) SendsGameSession() bool { return providers[c.Provider].sendsGameSession }

// SessionHeader returns the session header name required by the provider, or empty if unused.
func (c Connection) SessionHeader() string { return providers[c.Provider].sessionHeader }

// Label names the Connection in a line: its name, else its id.
func (c Connection) Label() string {
	if c.Name != "" {
		return c.Name
	}
	return string(c.ID)
}

func (c Connection) ResolveMaxContextTokens() int {
	if c.MaxContextTokens > 0 {
		return c.MaxContextTokens
	}
	return providers[c.Provider].maxContextTokens
}

func (c Connection) ResolveMaxHistoryTokens() int {
	if c.MaxHistoryTokens > 0 {
		return c.MaxHistoryTokens
	}
	return DefaultMaxHistoryTokens
}

func (c Connection) ResolveMaxOutputTokens() int {
	if c.MaxOutputTokens > 0 {
		return c.MaxOutputTokens
	}
	return DefaultMaxOutputTokens
}

func (c Connection) ResolveCallTimeoutSecs() int {
	if c.CallTimeoutSecs > 0 {
		return c.CallTimeoutSecs
	}
	return DefaultCallTimeoutSecs
}
