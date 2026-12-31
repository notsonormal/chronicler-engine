package sealer_test

import (
	"bytes"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/sealer"
)

func testKeyBytes(seed byte) []byte {
	k := make([]byte, sealer.KeyBytes)
	for i := range k {
		k[i] = seed + byte(i)
	}
	return k
}

func TestSealerBinaryAndStringRoundTripFreshNonceAndRotation(t *testing.T) {
	t.Parallel()
	oldKey := testKeyBytes(0x10)
	newKey := testKeyBytes(0x80)

	oldSealer, err := sealer.New([][]byte{oldKey})
	if err != nil {
		t.Fatalf("New(old): %v", err)
	}

	plainBytes := []byte("secret browser storage payload with utf8 — text")
	sealed1, err := oldSealer.Seal(plainBytes)
	if err != nil {
		t.Fatalf("Seal 1: %v", err)
	}
	sealed2, err := oldSealer.Seal(plainBytes)
	if err != nil {
		t.Fatalf("Seal 2: %v", err)
	}
	if !sealer.IsSealed(sealed1) {
		t.Fatal("IsSealed(sealed1) = false")
	}
	if bytes.Equal(sealed1, sealed2) {
		t.Fatal("expected distinct ciphertexts due to fresh random nonce")
	}
	if bytes.Contains(sealed1, plainBytes) {
		t.Fatal("sealed payload contains plaintext")
	}

	gotBytes, err := oldSealer.Open(sealed1)
	if err != nil || !bytes.Equal(gotBytes, plainBytes) {
		t.Fatalf("Open(sealed1) = (%q, %v), want %q", gotBytes, err, plainBytes)
	}

	const secretText = "sk-or-v1-super-secret-api-key"
	enc1, err := oldSealer.SealString(secretText)
	if err != nil {
		t.Fatalf("SealString 1: %v", err)
	}
	enc2, err := oldSealer.SealString(secretText)
	if err != nil {
		t.Fatalf("SealString 2: %v", err)
	}
	if !strings.HasPrefix(enc1, sealer.TextPrefix) {
		t.Fatalf("unexpected SealString prefix: %q", enc1)
	}
	if enc1 == enc2 {
		t.Fatal("expected distinct string ciphertexts due to fresh random nonce")
	}
	if strings.Contains(enc1, secretText) {
		t.Fatal("sealed string contains plaintext")
	}
	gotText, err := oldSealer.OpenString(enc1)
	if err != nil || gotText != secretText {
		t.Fatalf("OpenString(enc1) = (%q, %v), want %q", gotText, err, secretText)
	}

	// Rotate: newKey first, oldKey second.
	rotated, err := sealer.New([][]byte{newKey, oldKey})
	if err != nil {
		t.Fatalf("New(rotated): %v", err)
	}
	if got, err := rotated.Open(sealed1); err != nil || !bytes.Equal(got, plainBytes) {
		t.Fatalf("rotated Open(old) = (%q, %v)", got, err)
	}
	if got, err := rotated.OpenString(enc1); err != nil || got != secretText {
		t.Fatalf("rotated OpenString(old) = (%q, %v)", got, err)
	}

	// New seals use newKey[0], so oldSealer alone cannot open them while newOnly can.
	newOnly, err := sealer.New([][]byte{newKey})
	if err != nil {
		t.Fatalf("New(newOnly): %v", err)
	}
	reSealedBytes, err := rotated.Seal(plainBytes)
	if err != nil {
		t.Fatalf("rotated Seal: %v", err)
	}
	reSealedText, err := rotated.SealString(secretText)
	if err != nil {
		t.Fatalf("rotated SealString: %v", err)
	}
	if _, err := oldSealer.Open(reSealedBytes); !errors.Is(err, sealer.ErrDecrypt) {
		t.Fatalf("oldSealer opened new-key payload: %v", err)
	}
	if _, err := oldSealer.OpenString(reSealedText); !errors.Is(err, sealer.ErrDecrypt) {
		t.Fatalf("oldSealer opened new-key string: %v", err)
	}
	if got, err := newOnly.Open(reSealedBytes); err != nil || !bytes.Equal(got, plainBytes) {
		t.Fatalf("newOnly Open = (%q, %v)", got, err)
	}
	if got, err := newOnly.OpenString(reSealedText); err != nil || got != secretText {
		t.Fatalf("newOnly OpenString = (%q, %v)", got, err)
	}
}

func TestSealerRejectsTamperedAndWrongKeyPayloads(t *testing.T) {
	t.Parallel()
	s1, err := sealer.New([][]byte{testKeyBytes(0x01)})
	if err != nil {
		t.Fatal(err)
	}
	s2, err := sealer.New([][]byte{testKeyBytes(0x02)})
	if err != nil {
		t.Fatal(err)
	}

	sealed, err := s1.Seal([]byte("hello"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s2.Open(sealed); !errors.Is(err, sealer.ErrDecrypt) {
		t.Fatalf("wrong key Open = %v, want ErrDecrypt", err)
	}

	tampered := append([]byte(nil), sealed...)
	tampered[len(tampered)-1] ^= 0xff
	if _, err := s1.Open(tampered); !errors.Is(err, sealer.ErrDecrypt) {
		t.Fatalf("tampered Open = %v, want ErrDecrypt", err)
	}
	if _, err := s1.Open([]byte("CHRENC\x01short")); !errors.Is(err, sealer.ErrDecrypt) {
		t.Fatalf("short Open = %v, want ErrDecrypt", err)
	}
	if _, err := s1.Open([]byte("not-sealed")); !errors.Is(err, sealer.ErrDecrypt) {
		t.Fatalf("unprefixed Open = %v, want ErrDecrypt", err)
	}

	encStr, err := s1.SealString("secret")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s2.OpenString(encStr); !errors.Is(err, sealer.ErrDecrypt) {
		t.Fatalf("wrong key OpenString = %v, want ErrDecrypt", err)
	}
	if _, err := s1.OpenString("plain-key"); !errors.Is(err, sealer.ErrDecrypt) {
		t.Fatalf("unprefixed OpenString = %v, want ErrDecrypt", err)
	}
	if _, err := s1.OpenString("enc:v1:!!!not-base64!!!"); !errors.Is(err, sealer.ErrDecrypt) {
		t.Fatalf("bad base64 OpenString = %v, want ErrDecrypt", err)
	}
	encEmpty, err := s1.SealString("")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s1.OpenString(strings.TrimRight(encEmpty, "=")); !errors.Is(err, sealer.ErrDecrypt) {
		t.Fatalf("unpadded base64 OpenString = %v, want ErrDecrypt", err)
	}
	// Flip an unused trailing padding bit in a 28-byte (== padded) sealed string:
	// non-strict StdEncoding ignores it and would decrypt successfully, while Strict() rejects it.
	const b64Alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	nonCanonical := []byte(encEmpty)
	pos := len(nonCanonical) - 3
	nonCanonical[pos] = b64Alphabet[strings.IndexByte(b64Alphabet, nonCanonical[pos])^1]
	if _, err := s1.OpenString(string(nonCanonical)); !errors.Is(err, sealer.ErrDecrypt) {
		t.Fatalf("non-canonical padding bits OpenString = %v, want ErrDecrypt", err)
	}
}

func TestParseKeysFormatsAndValidation(t *testing.T) {
	t.Parallel()
	k1 := testKeyBytes(0x33)
	k2 := testKeyBytes(0x77)
	// Ensure key bytes exercise URL-safe chars (-, _) as well as standard (+, /).
	k2[0] = 0xfb
	k2[1] = 0xff

	formats := []struct {
		name string
		raw  string
	}{
		{"std_comma", base64.StdEncoding.EncodeToString(k1) + ", " + base64.StdEncoding.EncodeToString(k2)},
		{"raw_std_newline", "\n  " + base64.RawStdEncoding.EncodeToString(k1) + "\r\n\n" + base64.RawStdEncoding.EncodeToString(k2) + "\n"},
		{"url_padded", base64.URLEncoding.EncodeToString(k1) + "," + base64.URLEncoding.EncodeToString(k2)},
		{"raw_url", base64.RawURLEncoding.EncodeToString(k1) + "\n" + base64.RawURLEncoding.EncodeToString(k2)},
	}

	s1, _ := sealer.New([][]byte{k1})
	s2, _ := sealer.New([][]byte{k2})
	encFrom2, err := s2.SealString("from-k2")
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range formats {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			parsed, err := sealer.ParseKeys(tc.raw, "CHRONICLER_ENCRYPTION_KEY")
			if err != nil {
				t.Fatalf("ParseKeys: %v", err)
			}
			if got, err := parsed.OpenString(encFrom2); err != nil || got != "from-k2" {
				t.Fatalf("OpenString(k2) = (%q, %v)", got, err)
			}
			encFrom1, err := parsed.SealString("from-k1")
			if err != nil {
				t.Fatal(err)
			}
			if got, err := s1.OpenString(encFrom1); err != nil || got != "from-k1" {
				t.Fatalf("s1 OpenString = (%q, %v)", got, err)
			}
		})
	}

	shortKey := base64.StdEncoding.EncodeToString(make([]byte, 16))
	longKey := base64.StdEncoding.EncodeToString(make([]byte, 64))
	badCases := []struct {
		name string
		raw  string
		want string
	}{
		{"empty", "", "CHRONICLER_ENCRYPTION_KEY"},
		{"whitespace_only", "  \n , \t ", "CHRONICLER_ENCRYPTION_KEY"},
		{"short_key", shortKey, "32"},
		{"long_key", longKey, "32"},
		{"malformed_base64", "not valid base64!", "CHRONICLER_ENCRYPTION_KEY"},
		{"second_key_bad", base64.StdEncoding.EncodeToString(k1) + "," + shortKey, "key 2"},
	}
	for _, tc := range badCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := sealer.ParseKeys(tc.raw, "CHRONICLER_ENCRYPTION_KEY")
			if err == nil {
				t.Fatal("expected error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %q lacks %q", err, tc.want)
			}
			if tc.raw != "" && strings.Contains(err.Error(), shortKey) {
				t.Fatalf("error %q leaked raw key material", err)
			}
		})
	}
}

func TestLoadFileValidation(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	missing := filepath.Join(dir, "missing.key")
	if _, err := sealer.LoadFile(missing); err == nil || !strings.Contains(err.Error(), missing) {
		t.Fatalf("missing file err = %v, want path %q", err, missing)
	}
	if _, err := sealer.LoadFile(dir); err == nil || !strings.Contains(err.Error(), dir) {
		t.Fatalf("directory err = %v, want path %q", err, dir)
	}

	emptyFile := filepath.Join(dir, "empty.key")
	if err := os.WriteFile(emptyFile, []byte("\n  \n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := sealer.LoadFile(emptyFile); err == nil || !strings.Contains(err.Error(), emptyFile) {
		t.Fatalf("empty file err = %v, want path %q", err, emptyFile)
	}

	if os.Geteuid() != 0 {
		unreadable := filepath.Join(dir, "unreadable.key")
		if err := os.WriteFile(unreadable, []byte(base64.StdEncoding.EncodeToString(testKeyBytes(0x55))), 0o000); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(unreadable, 0o600) })
		if _, err := sealer.LoadFile(unreadable); err == nil || !strings.Contains(err.Error(), unreadable) {
			t.Fatalf("unreadable file err = %v, want path %q", err, unreadable)
		}
	}

	valid := filepath.Join(dir, "valid.key")
	k := base64.StdEncoding.EncodeToString(testKeyBytes(0x42))
	if err := os.WriteFile(valid, []byte(k+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := sealer.LoadFile(valid)
	if err != nil {
		t.Fatalf("LoadFile(valid): %v", err)
	}
	enc, err := s.SealString("ok")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := s.OpenString(enc); err != nil || got != "ok" {
		t.Fatalf("OpenString = (%q, %v)", got, err)
	}
}
