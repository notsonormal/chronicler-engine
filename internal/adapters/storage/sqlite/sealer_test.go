package sqlite_test

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/sqlite"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storesuite"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

type testAESSealer struct {
	aeads []cipher.AEAD
}

func newTestAESSealer(keys ...[]byte) *testAESSealer {
	aeads := make([]cipher.AEAD, len(keys))
	for i, k := range keys {
		blk, err := aes.NewCipher(k)
		if err != nil {
			panic(err)
		}
		aead, err := cipher.NewGCM(blk)
		if err != nil {
			panic(err)
		}
		aeads[i] = aead
	}
	return &testAESSealer{aeads: aeads}
}

func (s *testAESSealer) SealString(plain string) (string, error) {
	aead := s.aeads[0]
	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := aead.Seal(nonce, nonce, []byte(plain), []byte("enc:v1:"))
	return "enc:v1:" + base64.StdEncoding.EncodeToString(sealed), nil
}

func (s *testAESSealer) OpenString(enc string) (string, error) {
	rest, ok := strings.CutPrefix(enc, "enc:v1:")
	if !ok {
		return "", errors.New("missing prefix")
	}
	raw, err := base64.StdEncoding.DecodeString(rest)
	if err != nil {
		return "", err
	}
	ns := s.aeads[0].NonceSize()
	if len(raw) < ns+s.aeads[0].Overhead() {
		return "", errors.New("short ciphertext")
	}
	nonce, body := raw[:ns], raw[ns:]
	for _, aead := range s.aeads {
		if plain, err := aead.Open(nil, nonce, body, []byte("enc:v1:")); err == nil {
			return string(plain), nil
		}
	}
	return "", errors.New("decrypt failed")
}

func key32(b byte) []byte {
	k := make([]byte, 32)
	for i := range k {
		k[i] = b + byte(i)
	}
	return k
}

func sealedTestDesign() storetest.Design {
	slr := newTestAESSealer(key32(0x21))
	return storetest.Design{
		OpenSQLite: func(ctx context.Context, path string, opts ports.Options) (ports.Store, error) {
			return sqlite.OpenSQLite(ctx, path, opts, sqlite.WithSealer(slr))
		},
		OpenMemory:   memstore.Open,
		Migrations:   sqlite.Migrations,
		ReopenMemory: reopenMemory,
	}
}

func TestContractWithSealer(t *testing.T) {
	t.Parallel()
	storesuite.Run(t, sealedTestDesign())
}

func TestSQLiteAPIKeySealingRotationAndSkipAPIKeys(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "sealed.db")
	k1 := key32(0x11)
	k2 := key32(0x44)
	s1 := newTestAESSealer(k1)
	sRotated := newTestAESSealer(k2, k1)
	s2Only := newTestAESSealer(k2)
	sWrong := newTestAESSealer(key32(0x99))

	const secretKey = "sk-sqlite-api-key-secret"

	st1, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: storetest.DefaultShipped()}, sqlite.WithSealer(s1))
	storetest.WantOK(t, "OpenSQLite s1", err)
	cfg, err := st1.Settings(ctx)
	storetest.WantOK(t, "Settings", err)
	cfg.Connections[0].APIKey = secretKey
	storetest.WantOK(t, "SaveSettings", st1.SaveSettings(ctx, cfg))
	storetest.WantOK(t, "Close st1", st1.Close())

	rawDB, err := sql.Open("sqlite", dbPath)
	storetest.WantOK(t, "open raw sqlite", err)
	var storedRaw string
	storetest.WantOK(t, "query raw api_key", rawDB.QueryRowContext(ctx, "SELECT api_key FROM connections WHERE id=?", cfg.Connections[0].ID).Scan(&storedRaw))
	storetest.WantOK(t, "close raw sqlite", rawDB.Close())
	if !strings.HasPrefix(storedRaw, "enc:v1:") || strings.Contains(storedRaw, secretKey) {
		t.Fatalf("stored api_key = %q, want enc:v1: without plaintext", storedRaw)
	}

	if bad, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: storetest.DefaultShipped()}); err == nil {
		_ = bad.Close()
		t.Fatal("expected OpenSQLite without sealer to fail")
	} else if !strings.Contains(err.Error(), "encryption key") {
		t.Fatalf("missing key error = %q, want mention of encryption key", err)
	}
	if bad, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: storetest.DefaultShipped()}, sqlite.WithSealer(sWrong)); err == nil {
		_ = bad.Close()
		t.Fatal("expected OpenSQLite wrong sealer to fail")
	} else if !strings.Contains(err.Error(), "encryption key") {
		t.Fatalf("wrong key error = %q, want mention of encryption key", err)
	}

	roSkip, err := sqlite.OpenReadOnly(ctx, dbPath, ports.Options{Shipped: storetest.DefaultShipped()}, sqlite.SkipAPIKeys())
	storetest.WantOK(t, "OpenReadOnly SkipAPIKeys", err)
	roCfg, err := roSkip.Settings(ctx)
	storetest.WantOK(t, "Settings SkipAPIKeys", err)
	if roCfg.Connections[0].APIKey != "" {
		t.Fatalf("SkipAPIKeys APIKey = %q, want empty", roCfg.Connections[0].APIKey)
	}
	storetest.WantOK(t, "Close roSkip", roSkip.Close())

	stRot, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: storetest.DefaultShipped()}, sqlite.WithSealer(sRotated))
	storetest.WantOK(t, "OpenSQLite rotated", err)
	gotRot, err := stRot.Settings(ctx)
	storetest.WantOK(t, "Settings rotated", err)
	if gotRot.Connections[0].APIKey != secretKey {
		t.Fatalf("rotated APIKey = %q, want %q", gotRot.Connections[0].APIKey, secretKey)
	}
	storetest.WantOK(t, "SaveSettings re-seal with k2", stRot.SaveSettings(ctx, gotRot))
	storetest.WantOK(t, "Close stRot", stRot.Close())

	st2, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: storetest.DefaultShipped()}, sqlite.WithSealer(s2Only))
	storetest.WantOK(t, "OpenSQLite k2Only", err)
	got2, err := st2.Settings(ctx)
	storetest.WantOK(t, "Settings k2Only", err)
	if got2.Connections[0].APIKey != secretKey {
		t.Fatalf("k2Only APIKey = %q, want %q", got2.Connections[0].APIKey, secretKey)
	}
	storetest.WantOK(t, "Close st2", st2.Close())
}
