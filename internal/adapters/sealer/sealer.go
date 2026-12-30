// Package sealer provides AES-256-GCM sealing and key rotation for stored
// browser-storage payloads and database secrets.
package sealer

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

const (
	// KeyBytes is the required decoded length of each AES-256 key.
	KeyBytes = 32
	// BinaryMagic prefixes sealed binary payloads (version 1).
	BinaryMagic = "CHRENC\x01"
	// TextPrefix prefixes sealed string values (version 1).
	TextPrefix = "enc:v1:"
)

// ErrDecrypt reports that a sealed payload or string could not be authenticated
// with any configured key or had an invalid envelope.
var ErrDecrypt = errors.New("sealer: decryption failed")

// Sealer seals new values with the primary key and opens values sealed with
// any configured key, supporting key rotation.
type Sealer struct {
	aeads []cipher.AEAD
}

// New constructs a Sealer from one or more 32-byte keys. Encryption uses keys[0];
// decryption tries keys in order.
func New(keys [][]byte) (*Sealer, error) {
	if len(keys) == 0 {
		return nil, errors.New("sealer: at least one encryption key is required")
	}
	aeads := make([]cipher.AEAD, len(keys))
	for i, key := range keys {
		if len(key) != KeyBytes {
			return nil, fmt.Errorf("sealer: key %d has length %d, expected %d bytes", i+1, len(key), KeyBytes)
		}
		block, err := aes.NewCipher(key)
		if err != nil {
			return nil, fmt.Errorf("sealer: key %d: %w", i+1, err)
		}
		aead, err := cipher.NewGCM(block)
		if err != nil {
			return nil, fmt.Errorf("sealer: key %d: %w", i+1, err)
		}
		aeads[i] = aead
	}
	return &Sealer{aeads: aeads}, nil
}

// ParseKeys parses one or more base64-encoded 32-byte keys separated by commas
// or newlines. Empty lines and surrounding whitespace are ignored.
func ParseKeys(raw, source string) (*Sealer, error) {
	if strings.TrimSpace(source) == "" {
		source = "encryption key input"
	}
	tokens := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == '\n' || r == '\r'
	})
	var keys [][]byte
	for _, tok := range tokens {
		trimmed := strings.TrimSpace(tok)
		if trimmed == "" {
			continue
		}
		key, err := decodeKeyToken(trimmed)
		if err != nil {
			return nil, fmt.Errorf("load encryption keys from %s: key %d: %w", source, len(keys)+1, err)
		}
		keys = append(keys, key)
	}
	if len(keys) == 0 {
		return nil, fmt.Errorf("load encryption keys from %s: no keys found", source)
	}
	return New(keys)
}

// LoadFile reads and parses encryption keys from a file path.
func LoadFile(path string) (*Sealer, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("load encryption keys: file path must not be empty")
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("read encryption key file %s: %w", path, err)
	}
	if info.IsDir() {
		return nil, fmt.Errorf("read encryption key file %s: path is a directory", path)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read encryption key file %s: %w", path, err)
	}
	return ParseKeys(string(raw), path)
}

func decodeKeyToken(tok string) ([]byte, error) {
	urlSafe := strings.ContainsAny(tok, "-_")
	padded := strings.Contains(tok, "=")
	var enc *base64.Encoding
	switch {
	case urlSafe && padded:
		enc = base64.URLEncoding.Strict()
	case urlSafe && !padded:
		enc = base64.RawURLEncoding.Strict()
	case !urlSafe && padded:
		enc = base64.StdEncoding.Strict()
	default:
		enc = base64.RawStdEncoding.Strict()
	}
	decoded, err := enc.DecodeString(tok)
	if err != nil {
		return nil, fmt.Errorf("invalid base64 (%w)", err)
	}
	if len(decoded) != KeyBytes {
		return nil, fmt.Errorf("expected %d bytes, got %d", KeyBytes, len(decoded))
	}
	return decoded, nil
}

// IsSealed reports whether data carries the binary sealing envelope header.
func IsSealed(data []byte) bool {
	return bytes.HasPrefix(data, []byte(BinaryMagic))
}

// Seal encrypts plaintext into a versioned binary envelope with a fresh random nonce.
func (s *Sealer) Seal(plaintext []byte) ([]byte, error) {
	aead := s.aeads[0]
	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("sealer: generate nonce: %w", err)
	}
	out := make([]byte, 0, len(BinaryMagic)+len(nonce)+len(plaintext)+aead.Overhead())
	out = append(out, BinaryMagic...)
	out = append(out, nonce...)
	out = aead.Seal(out, nonce, plaintext, []byte(BinaryMagic))
	return out, nil
}

// Open decrypts a binary envelope sealed by Seal using any configured key.
func (s *Sealer) Open(sealed []byte) ([]byte, error) {
	if !IsSealed(sealed) {
		return nil, ErrDecrypt
	}
	rest := sealed[len(BinaryMagic):]
	nonceSize := s.aeads[0].NonceSize()
	if len(rest) < nonceSize+s.aeads[0].Overhead() {
		return nil, ErrDecrypt
	}
	nonce, body := rest[:nonceSize], rest[nonceSize:]
	for _, aead := range s.aeads {
		if plain, err := aead.Open(nil, nonce, body, []byte(BinaryMagic)); err == nil {
			return plain, nil
		}
	}
	return nil, ErrDecrypt
}

// SealString encrypts plaintext into an "enc:v1:" base64 envelope with a fresh random nonce.
func (s *Sealer) SealString(plaintext string) (string, error) {
	aead := s.aeads[0]
	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("sealer: generate nonce: %w", err)
	}
	buf := make([]byte, 0, len(nonce)+len(plaintext)+aead.Overhead())
	buf = append(buf, nonce...)
	buf = aead.Seal(buf, nonce, []byte(plaintext), []byte(TextPrefix))
	return TextPrefix + base64.StdEncoding.EncodeToString(buf), nil
}

// OpenString decrypts an "enc:v1:" string sealed by SealString using any configured key.
func (s *Sealer) OpenString(sealed string) (string, error) {
	payload, ok := strings.CutPrefix(sealed, TextPrefix)
	if !ok {
		return "", ErrDecrypt
	}
	raw, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return "", ErrDecrypt
	}
	nonceSize := s.aeads[0].NonceSize()
	if len(raw) < nonceSize+s.aeads[0].Overhead() {
		return "", ErrDecrypt
	}
	nonce, body := raw[:nonceSize], raw[nonceSize:]
	for _, aead := range s.aeads {
		if plain, err := aead.Open(nil, nonce, body, []byte(TextPrefix)); err == nil {
			return string(plain), nil
		}
	}
	return "", ErrDecrypt
}
