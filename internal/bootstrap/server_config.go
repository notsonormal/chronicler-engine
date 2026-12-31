package bootstrap

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
)

type DemoConfig struct {
	Enabled         bool
	Connection      settings.Connection
	ProviderLabel   string
	TermsURL        string
	PrivacyURL      string
	BaseURLOverride string
	AllowEmptyKey   bool
	HTTPClient      *http.Client
}

type StorageMode string

const (
	StorageSQLite  StorageMode = "sqlite"
	StorageBrowser StorageMode = "browser"
)

func validateStorageMode(mode StorageMode) error {
	switch mode {
	case "", StorageSQLite, StorageBrowser:
		return nil
	default:
		return fmt.Errorf("unsupported storage_mode %q (supported: %q, %q)", mode, StorageSQLite, StorageBrowser)
	}
}

type demoConnectionDTO struct {
	ID                *string   `json:"id"`
	Name              *string   `json:"name"`
	Provider          *string   `json:"provider"`
	Model             *string   `json:"model"`
	BaseURL           *string   `json:"base_url"`
	SingleUserMessage *bool     `json:"single_user_message"`
	MaxContextTokens  *int      `json:"max_context_tokens"`
	MaxHistoryTokens  *int      `json:"max_history_tokens"`
	MaxOutputTokens   *int      `json:"max_output_tokens"`
	CallTimeoutSecs   *int      `json:"call_timeout_secs"`
	ReasoningEffort   *string   `json:"reasoning_effort"`
	ProviderOrder     *[]string `json:"provider_order"`
	PinProviderOrder  *bool     `json:"pin_provider_order"`
	StructuredAnswers *bool     `json:"structured_answers"`
}

type demoDTO struct {
	Enabled       *bool              `json:"enabled"`
	Connection    *demoConnectionDTO `json:"connection"`
	ProviderLabel *string            `json:"provider_label"`
	TermsURL      *string            `json:"terms_url"`
	PrivacyURL    *string            `json:"privacy_url"`
}

type serverConfigDTO struct {
	Address           *string   `json:"address"`
	StorageMode       *string   `json:"storage_mode"`
	Database          *string   `json:"database"`
	DataDirs          *[]string `json:"data_dirs"`
	StartingWorld     *string   `json:"starting_world"`
	StartingPersona   *string   `json:"starting_persona"`
	StorePrompts      *bool     `json:"store_prompts"`
	EncryptionKeyFile *string   `json:"encryption_key_file"`
	Demo              *demoDTO  `json:"demo"`
}

// Relative database and data_dirs paths stay relative to the current working directory.
func LoadServerConfig(path string) (Config, error) {
	if strings.TrimSpace(path) == "" {
		return Config{}, fmt.Errorf("read server config %q: path must not be empty", path)
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return Config{}, fmt.Errorf("read server config %s: %w", path, err)
	}
	info, err := os.Stat(absPath)
	if err != nil {
		return Config{}, fmt.Errorf("read server config %s: %w", path, err)
	}
	if info.IsDir() {
		return Config{}, fmt.Errorf("read server config %s: path is a directory", path)
	}
	raw, err := os.ReadFile(absPath)
	if err != nil {
		return Config{}, fmt.Errorf("read server config %s: %w", path, err)
	}

	dec := json.NewDecoder(bytes.NewReader(raw))
	var rawObj map[string]json.RawMessage
	if err := dec.Decode(&rawObj); err != nil {
		return Config{}, fmt.Errorf("read server config %s: invalid JSON: %w", path, err)
	}
	if rawObj == nil {
		return Config{}, fmt.Errorf("read server config %s: expected a JSON object", path)
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		return Config{}, fmt.Errorf("read server config %s: unexpected trailing JSON data", path)
	}

	keys := make([]string, 0, len(rawObj))
	for k := range rawObj {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if err := checkNoSecrets(k, rawObj[k]); err != nil {
			return Config{}, fmt.Errorf("read server config %s: %w", path, err)
		}
		if bytes.Equal(bytes.TrimSpace(rawObj[k]), []byte("null")) {
			return Config{}, fmt.Errorf("read server config %s: field %q must not be null", path, k)
		}
	}

	strict := json.NewDecoder(bytes.NewReader(raw))
	strict.DisallowUnknownFields()
	var dto serverConfigDTO
	if err := strict.Decode(&dto); err != nil {
		return Config{}, fmt.Errorf("read server config %s: %w", path, err)
	}

	cfg := DefaultConfig()
	if dto.Address != nil {
		addr := strings.TrimSpace(*dto.Address)
		if addr == "" {
			return Config{}, fmt.Errorf("read server config %s: address must not be empty", path)
		}
		cfg.Addr = addr
	}
	if dto.StorageMode != nil {
		modeRaw := strings.TrimSpace(*dto.StorageMode)
		if modeRaw == "" {
			return Config{}, fmt.Errorf("read server config %s: storage_mode must not be empty (supported: %q, %q)", path, StorageSQLite, StorageBrowser)
		}
		mode := StorageMode(modeRaw)
		if err := validateStorageMode(mode); err != nil {
			return Config{}, fmt.Errorf("read server config %s: %w", path, err)
		}
		cfg.StorageMode = mode
	}
	if dto.Database != nil {
		db := strings.TrimSpace(*dto.Database)
		if db == "" {
			return Config{}, fmt.Errorf("read server config %s: database must not be empty", path)
		}
		if db == ":memory:" {
			return Config{}, fmt.Errorf("read server config %s: database cannot be %q", path, ":memory:")
		}
		cfg.DBPath = filepath.Clean(db)
	}
	if dto.DataDirs != nil {
		if len(*dto.DataDirs) == 0 {
			return Config{}, fmt.Errorf("read server config %s: data_dirs must not be empty", path)
		}
		dirs := make([]string, len(*dto.DataDirs))
		for i, rawDir := range *dto.DataDirs {
			d := strings.TrimSpace(rawDir)
			if d == "" {
				return Config{}, fmt.Errorf("read server config %s: data_dirs must not contain an empty path", path)
			}
			dirs[i] = filepath.Clean(d)
		}
		cfg.DataDirs = dirs
	}
	if dto.StartingWorld != nil {
		cfg.World = *dto.StartingWorld
	}
	if dto.StartingPersona != nil {
		cfg.Persona = *dto.StartingPersona
	}
	if dto.StorePrompts != nil {
		v := *dto.StorePrompts
		cfg.StorePrompts = &v
	}
	if dto.EncryptionKeyFile != nil {
		keyFile := strings.TrimSpace(*dto.EncryptionKeyFile)
		if keyFile == "" {
			return Config{}, fmt.Errorf("read server config %s: encryption_key_file must not be empty", path)
		}
		cfg.EncryptionKeyFile = filepath.Clean(keyFile)
	}
	if dto.Demo != nil {
		demoCfg, err := parseDemoDTO(dto.Demo)
		if err != nil {
			return Config{}, fmt.Errorf("read server config %s: %w", path, err)
		}
		cfg.Demo = demoCfg
	}
	if cfg.Demo.Enabled {
		cfg.StorageMode = StorageBrowser
		v := false
		cfg.StorePrompts = &v
	} else if cfg.StorageMode == StorageBrowser {
		v := false
		cfg.StorePrompts = &v
	}
	return cfg, nil
}

func parseDemoDTO(dto *demoDTO) (DemoConfig, error) {
	if dto == nil || dto.Enabled == nil || !*dto.Enabled {
		return DemoConfig{}, nil
	}
	if dto.Connection == nil {
		return DemoConfig{}, fmt.Errorf("demo.connection is required when demo.enabled is true")
	}
	c := dto.Connection
	reqString := func(field string, p *string) (string, error) {
		if p == nil || strings.TrimSpace(*p) == "" {
			return "", fmt.Errorf("demo.connection.%s is required when demo.enabled is true", field)
		}
		return strings.TrimSpace(*p), nil
	}
	id, err := reqString("id", c.ID)
	if err != nil {
		return DemoConfig{}, err
	}
	name, err := reqString("name", c.Name)
	if err != nil {
		return DemoConfig{}, err
	}
	rawProvider, err := reqString("provider", c.Provider)
	if err != nil {
		return DemoConfig{}, err
	}
	provider, err := settings.ParseProvider(rawProvider)
	if err != nil {
		return DemoConfig{}, fmt.Errorf("demo.connection.provider: %w", err)
	}
	model, err := reqString("model", c.Model)
	if err != nil {
		return DemoConfig{}, err
	}
	conn := settings.Connection{
		ID:       ident.ConnectionID(id),
		Name:     name,
		Provider: provider,
		Model:    model,
	}
	if c.BaseURL != nil {
		conn.BaseURL = strings.TrimSpace(*c.BaseURL)
	}
	if c.SingleUserMessage != nil {
		conn.SingleUserMessage = *c.SingleUserMessage
	}
	optPositive := func(field string, p *int) (int, error) {
		if p == nil {
			return 0, nil
		}
		if *p <= 0 {
			return 0, fmt.Errorf("demo.connection.%s must be a positive whole number", field)
		}
		return *p, nil
	}
	if conn.MaxContextTokens, err = optPositive("max_context_tokens", c.MaxContextTokens); err != nil {
		return DemoConfig{}, err
	}
	if conn.MaxHistoryTokens, err = optPositive("max_history_tokens", c.MaxHistoryTokens); err != nil {
		return DemoConfig{}, err
	}
	if conn.MaxOutputTokens, err = optPositive("max_output_tokens", c.MaxOutputTokens); err != nil {
		return DemoConfig{}, err
	}
	if conn.CallTimeoutSecs, err = optPositive("call_timeout_secs", c.CallTimeoutSecs); err != nil {
		return DemoConfig{}, err
	}
	if c.ReasoningEffort != nil {
		effort, err := settings.ParseReasoningEffort(*c.ReasoningEffort)
		if err != nil {
			return DemoConfig{}, fmt.Errorf("demo.connection.reasoning_effort: %w", err)
		}
		conn.ReasoningEffort = effort
	}
	if c.ProviderOrder != nil {
		for _, host := range *c.ProviderOrder {
			if trimmed := strings.TrimSpace(host); trimmed != "" {
				conn.ProviderOrder = append(conn.ProviderOrder, trimmed)
			}
		}
	}
	if c.PinProviderOrder != nil {
		conn.PinProviderOrder = *c.PinProviderOrder
	}
	if c.StructuredAnswers != nil {
		conn.StructuredAnswers = *c.StructuredAnswers
	}
	demoCfg := DemoConfig{
		Enabled:    true,
		Connection: conn,
	}
	if dto.ProviderLabel != nil {
		demoCfg.ProviderLabel = strings.TrimSpace(*dto.ProviderLabel)
	}
	if dto.TermsURL != nil {
		demoCfg.TermsURL = strings.TrimSpace(*dto.TermsURL)
	}
	if dto.PrivacyURL != nil {
		demoCfg.PrivacyURL = strings.TrimSpace(*dto.PrivacyURL)
	}
	if _, err := validateDemoConfig(demoCfg); err != nil {
		return DemoConfig{}, err
	}
	return demoCfg, nil
}

func validateDemoConfig(demo DemoConfig) (settings.DemoPolicy, error) {
	if !demo.Enabled {
		return settings.DemoPolicy{}, nil
	}
	c := demo.Connection
	id := strings.TrimSpace(string(c.ID))
	if id == "" {
		return settings.DemoPolicy{}, fmt.Errorf("demo.connection.id must not be empty")
	}
	if strings.ContainsAny(id, "/?# \t\r\n") {
		return settings.DemoPolicy{}, fmt.Errorf("demo.connection.id must not contain path, query, fragment, or whitespace characters")
	}
	if strings.TrimSpace(c.Name) == "" {
		return settings.DemoPolicy{}, fmt.Errorf("demo.connection.name must not be empty")
	}
	if c.Provider != settings.ProviderOpenRouter {
		return settings.DemoPolicy{}, fmt.Errorf("demo.connection.provider must be openrouter")
	}
	if strings.TrimSpace(c.Model) == "" {
		return settings.DemoPolicy{}, fmt.Errorf("demo.connection.model must not be empty")
	}
	if strings.TrimSpace(c.APIKey) != "" {
		return settings.DemoPolicy{}, fmt.Errorf("demo.connection must not embed an api_key")
	}
	base := strings.TrimSpace(c.BaseURL)
	if base != "" && base != c.DefaultBaseURL() {
		return settings.DemoPolicy{}, fmt.Errorf("demo.connection.base_url must be empty or %q", c.DefaultBaseURL())
	}
	if c.MaxContextTokens < 0 || c.MaxHistoryTokens < 0 || c.MaxOutputTokens < 0 || c.CallTimeoutSecs < 0 {
		return settings.DemoPolicy{}, fmt.Errorf("demo.connection token and timeout limits must not be negative")
	}
	if _, err := settings.ParseReasoningEffort(c.ReasoningEffort); err != nil {
		return settings.DemoPolicy{}, fmt.Errorf("demo.connection.reasoning_effort: %w", err)
	}
	providerLabel := strings.TrimSpace(demo.ProviderLabel)
	if providerLabel == "" {
		providerLabel = "OpenRouter"
	}
	termsURL := strings.TrimSpace(demo.TermsURL)
	if termsURL == "" {
		termsURL = "https://openrouter.ai/terms"
	}
	if err := validateDemoHTTPURL("demo.terms_url", termsURL); err != nil {
		return settings.DemoPolicy{}, err
	}
	privacyURL := strings.TrimSpace(demo.PrivacyURL)
	if privacyURL == "" {
		privacyURL = "https://openrouter.ai/privacy"
	}
	if err := validateDemoHTTPURL("demo.privacy_url", privacyURL); err != nil {
		return settings.DemoPolicy{}, err
	}
	c.ID = ident.ConnectionID(strings.TrimSpace(string(c.ID)))
	c.Name = strings.TrimSpace(c.Name)
	c.BaseURL = ""
	c.APIKey = ""
	return settings.DemoPolicy{
		Enabled:          true,
		LockedConnection: c,
		ProviderLabel:    providerLabel,
		TermsURL:         termsURL,
		PrivacyURL:       privacyURL,
	}, nil
}

func validateDemoHTTPURL(field, raw string) error {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return fmt.Errorf("%s must be a valid http or https URL", field)
	}
	return nil
}

func AppendDataDirs(base []string, extraRaw string) []string {
	out := slices.Clone(base)
	if strings.TrimSpace(extraRaw) == "" {
		return out
	}
	seen := make(map[string]struct{}, len(out))
	for _, d := range out {
		seen[normalizeDataDir(d)] = struct{}{}
	}
	for _, raw := range filepath.SplitList(extraRaw) {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		cleaned := filepath.Clean(trimmed)
		norm := normalizeDataDir(cleaned)
		if _, exists := seen[norm]; exists {
			continue
		}
		seen[norm] = struct{}{}
		out = append(out, cleaned)
	}
	return out
}

func normalizeDataDir(p string) string {
	if abs, err := filepath.Abs(p); err == nil {
		return abs
	}
	return filepath.Clean(p)
}

func checkNoSecrets(keyPath string, raw json.RawMessage) error {
	if isSecretFieldName(keyPath) && !isAllowedTokenCountField(keyPath) {
		return fmt.Errorf("secret field %q is not allowed; API keys and passwords must come from environment variables or .env, not the server config", keyPath)
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil
	}
	switch trimmed[0] {
	case '{':
		var obj map[string]json.RawMessage
		if err := json.Unmarshal(trimmed, &obj); err != nil {
			return fmt.Errorf("invalid JSON: %w", err)
		}
		keys := make([]string, 0, len(obj))
		for k := range obj {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if err := checkNoSecrets(keyPath+"."+k, obj[k]); err != nil {
				return err
			}
		}
	case '[':
		var arr []json.RawMessage
		if err := json.Unmarshal(trimmed, &arr); err != nil {
			return fmt.Errorf("invalid JSON: %w", err)
		}
		for i, elem := range arr {
			if err := checkNoSecrets(fmt.Sprintf("%s[%d]", keyPath, i), elem); err != nil {
				return err
			}
		}
	}
	return nil
}

func isAllowedTokenCountField(keyPath string) bool {
	switch keyPath {
	case "demo.connection.max_context_tokens",
		"demo.connection.max_history_tokens",
		"demo.connection.max_output_tokens":
		return true
	default:
		return false
	}
}

func isSecretFieldName(keyPath string) bool {
	if keyPath == "encryption_key_file" {
		return false
	}
	last := keyPath
	if idx := strings.LastIndexByte(last, '.'); idx >= 0 {
		last = last[idx+1:]
	}
	lower := strings.ToLower(strings.TrimSpace(last))
	for _, marker := range []string{"key", "secret", "password", "passwd", "token", "credential", "auth"} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}
