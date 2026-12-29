package bootstrap

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// StorageMode names where an instance stores its runtime state.
type StorageMode string

const (
	// StorageSQLite stores state on disk in SQLite.
	StorageSQLite StorageMode = "sqlite"
)

func validateStorageMode(mode StorageMode) error {
	switch mode {
	case "", StorageSQLite:
		return nil
	default:
		return fmt.Errorf("unsupported storage_mode %q (supported: %q)", mode, StorageSQLite)
	}
}

type instanceFileDTO struct {
	Address         *string   `json:"address"`
	StorageMode     *string   `json:"storage_mode"`
	Database        *string   `json:"database"`
	DataDirs        *[]string `json:"data_dirs"`
	StartingWorld   *string   `json:"starting_world"`
	StartingPersona *string   `json:"starting_persona"`
	StorePrompts    *bool     `json:"store_prompts"`
}

// LoadInstanceFile reads and validates a JSON Instance file at path, resolving relative
// database and data_dirs paths relative to the file's directory.
func LoadInstanceFile(path string) (Config, error) {
	if strings.TrimSpace(path) == "" {
		return Config{}, fmt.Errorf("read instance file %q: path must not be empty", path)
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return Config{}, fmt.Errorf("read instance file %s: %w", path, err)
	}
	info, err := os.Stat(absPath)
	if err != nil {
		return Config{}, fmt.Errorf("read instance file %s: %w", path, err)
	}
	if info.IsDir() {
		return Config{}, fmt.Errorf("read instance file %s: path is a directory", path)
	}
	raw, err := os.ReadFile(absPath)
	if err != nil {
		return Config{}, fmt.Errorf("read instance file %s: %w", path, err)
	}

	dec := json.NewDecoder(bytes.NewReader(raw))
	var rawObj map[string]json.RawMessage
	if err := dec.Decode(&rawObj); err != nil {
		return Config{}, fmt.Errorf("read instance file %s: invalid JSON: %w", path, err)
	}
	if rawObj == nil {
		return Config{}, fmt.Errorf("read instance file %s: expected a JSON object", path)
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		return Config{}, fmt.Errorf("read instance file %s: unexpected trailing JSON data", path)
	}

	keys := make([]string, 0, len(rawObj))
	for k := range rawObj {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if err := checkNoSecrets(k, rawObj[k]); err != nil {
			return Config{}, fmt.Errorf("read instance file %s: %w", path, err)
		}
		if bytes.Equal(bytes.TrimSpace(rawObj[k]), []byte("null")) {
			return Config{}, fmt.Errorf("read instance file %s: field %q must not be null", path, k)
		}
	}

	strict := json.NewDecoder(bytes.NewReader(raw))
	strict.DisallowUnknownFields()
	var dto instanceFileDTO
	if err := strict.Decode(&dto); err != nil {
		return Config{}, fmt.Errorf("read instance file %s: %w", path, err)
	}

	cfg := DefaultConfig()
	baseDir := filepath.Dir(absPath)
	if dto.Address != nil {
		addr := strings.TrimSpace(*dto.Address)
		if addr == "" {
			return Config{}, fmt.Errorf("read instance file %s: address must not be empty", path)
		}
		cfg.Addr = addr
	}
	if dto.StorageMode != nil {
		modeRaw := strings.TrimSpace(*dto.StorageMode)
		if modeRaw == "" {
			return Config{}, fmt.Errorf("read instance file %s: storage_mode must not be empty (supported: %q)", path, StorageSQLite)
		}
		mode := StorageMode(modeRaw)
		if err := validateStorageMode(mode); err != nil {
			return Config{}, fmt.Errorf("read instance file %s: %w", path, err)
		}
		cfg.StorageMode = mode
	}
	if dto.Database != nil {
		db := strings.TrimSpace(*dto.Database)
		if db == "" {
			return Config{}, fmt.Errorf("read instance file %s: database must not be empty", path)
		}
		if db == ":memory:" {
			return Config{}, fmt.Errorf("read instance file %s: database cannot be %q", path, ":memory:")
		}
		cfg.DBPath = resolveInstancePath(baseDir, db)
	}
	if dto.DataDirs != nil {
		if len(*dto.DataDirs) == 0 {
			return Config{}, fmt.Errorf("read instance file %s: data_dirs must not be empty", path)
		}
		dirs := make([]string, len(*dto.DataDirs))
		for i, rawDir := range *dto.DataDirs {
			d := strings.TrimSpace(rawDir)
			if d == "" {
				return Config{}, fmt.Errorf("read instance file %s: data_dirs must not contain an empty path", path)
			}
			dirs[i] = resolveInstancePath(baseDir, d)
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
	return cfg, nil
}

func resolveInstancePath(baseDir, p string) string {
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	return filepath.Clean(filepath.Join(baseDir, p))
}

func checkNoSecrets(keyPath string, raw json.RawMessage) error {
	if isSecretFieldName(keyPath) {
		return fmt.Errorf("secret field %q is not allowed; API keys and passwords must come from environment variables or .env, not the instance file", keyPath)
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
