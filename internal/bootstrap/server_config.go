package bootstrap

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

// StorageMode names where an instance stores its runtime state.
type StorageMode string

const (
	// StorageSQLite stores state on disk in SQLite.
	StorageSQLite StorageMode = "sqlite"
	// StorageBrowser keeps each visitor's state in memory and stores nothing on disk.
	StorageBrowser StorageMode = "browser"
)

// RequiresNetworkPassword reports whether this storage mode keeps server-side
// state that requires a password when listening beyond loopback.
func (m StorageMode) RequiresNetworkPassword() bool {
	return m != StorageBrowser
}

func validateStorageMode(mode StorageMode) error {
	switch mode {
	case "", StorageSQLite, StorageBrowser:
		return nil
	default:
		return fmt.Errorf("unsupported storage_mode %q (supported: %q, %q)", mode, StorageSQLite, StorageBrowser)
	}
}

type serverConfigDTO struct {
	Address                     *string   `json:"address"`
	AllowUnauthenticatedNetwork *bool     `json:"allow_unauthenticated_network"`
	StorageMode                 *string   `json:"storage_mode"`
	Database                    *string   `json:"database"`
	DataDirs                    *[]string `json:"data_dirs"`
	StartingWorld               *string   `json:"starting_world"`
	StartingPersona             *string   `json:"starting_persona"`
	StorePrompts                *bool     `json:"store_prompts"`
}

// LoadServerConfig reads and validates a JSON Server config at path. Relative
// database and data_dirs paths stay relative to the current working directory.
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
	if dto.AllowUnauthenticatedNetwork != nil {
		cfg.AllowUnauthenticatedNetwork = *dto.AllowUnauthenticatedNetwork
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
	if cfg.StorageMode == StorageBrowser {
		v := false
		cfg.StorePrompts = &v
	}
	return cfg, nil
}

// AppendDataDirs splits extraRaw using the OS path-list separator, cleans each non-empty
// entry, and appends paths not already present in base (comparing normalized paths).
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
	if isSecretFieldName(keyPath) {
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

func isSecretFieldName(keyPath string) bool {
	if strings.EqualFold(strings.TrimSpace(keyPath), "allow_unauthenticated_network") {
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
