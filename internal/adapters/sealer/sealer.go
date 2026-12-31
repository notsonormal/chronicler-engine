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
	KeyBytes    = 32
	BinaryMagic = "CHRENC\x01"
	TextPrefix  = "enc:v1:"
)

var ErrDecrypt = errors.New("sealer: decryption failed")

type Sealer struct {
	aeads []cipher.AEAD
}

// keys[0] encrypts; Open tries keys in order.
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

func IsSealed(data []byte) bool {
	return bytes.HasPrefix(data, []byte(BinaryMagic))
}

func (s *Sealer) sealRaw(prefix, plaintext, aad []byte) ([]byte, error) {
	aead := s.aeads[0]
	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("sealer: generate nonce: %w", err)
	}
	out := make([]byte, 0, len(prefix)+len(nonce)+len(plaintext)+aead.Overhead())
	out = append(out, prefix...)
	out = append(out, nonce...)
	out = aead.Seal(out, nonce, plaintext, aad)
	return out, nil
}

func (s *Sealer) openRaw(raw, aad []byte) ([]byte, error) {
	nonceSize := s.aeads[0].NonceSize()
	if len(raw) < nonceSize+s.aeads[0].Overhead() {
		return nil, ErrDecrypt
	}
	nonce, body := raw[:nonceSize], raw[nonceSize:]
	for _, aead := range s.aeads {
		if plain, err := aead.Open(nil, nonce, body, aad); err == nil {
			return plain, nil
		}
	}
	return nil, ErrDecrypt
}

func (s *Sealer) Seal(plaintext []byte) ([]byte, error) {
	return s.sealRaw([]byte(BinaryMagic), plaintext, []byte(BinaryMagic))
}

func (s *Sealer) Open(sealed []byte) ([]byte, error) {
	if !IsSealed(sealed) {
		return nil, ErrDecrypt
	}
	return s.openRaw(sealed[len(BinaryMagic):], []byte(BinaryMagic))
}

func (s *Sealer) SealString(plaintext string) (string, error) {
	raw, err := s.sealRaw(nil, []byte(plaintext), []byte(TextPrefix))
	if err != nil {
		return "", err
	}
	return TextPrefix + base64.StdEncoding.EncodeToString(raw), nil
}

func (s *Sealer) OpenString(sealed string) (string, error) {
	payload, ok := strings.CutPrefix(sealed, TextPrefix)
	if !ok {
		return "", ErrDecrypt
	}
	raw, err := base64.StdEncoding.Strict().DecodeString(payload)
	if err != nil {
		return "", ErrDecrypt
	}
	plain, err := s.openRaw(raw, []byte(TextPrefix))
	if err != nil {
		return "", err
	}
	return string(plain), nil
}
