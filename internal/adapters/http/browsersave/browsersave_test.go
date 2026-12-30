package browsersave_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/browsersave"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/visitors"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

type stubSaveSession struct {
	serverID string
	rev      atomic.Uint32
	snap     visitors.SaveSnapshot
	calls    atomic.Int32
}

func (s *stubSaveSession) Revision() uint32 { return s.rev.Load() }
func (s *stubSaveSession) ServerID() string { return s.serverID }
func (s *stubSaveSession) SaveSnapshot() (visitors.SaveSnapshot, error) {
	s.calls.Add(1)
	return s.snap, nil
}

func TestEndpointsAndMultipartValidation(t *testing.T) {
	t.Parallel()

	imgHash := strings.Repeat("a", 64)
	saveSess := &stubSaveSession{
		serverID: "srv-1",
		snap: visitors.SaveSnapshot{
			ServerID:    "srv-1",
			State:       []byte(`{"state":1}`),
			StateHash:   strings.Repeat("b", 64),
			Games:       map[ident.GameID]visitors.SaveBlob{1: {Data: []byte(`{"game":1}`), Hash: strings.Repeat("c", 64)}},
			ImageHashes: []string{imgHash},
			Images:      map[string][]byte{imgHash: []byte("CHRIMG\x01\x00\x09image/pngPNG")},
		},
	}
	saveSess.rev.Store(3)

	mgr, err := visitors.New(visitors.Config{
		Factory: func(context.Context) (visitors.Session, error) {
			return visitors.Session{
				Save:    saveSess,
				Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }),
			}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = mgr.Close() })

	var restoreCalls atomic.Int32
	h, err := browsersave.New(browsersave.Deps{
		SchemaVersion: 1,
		Visitors:      mgr,
		MaxBytes:      2048,
		Restore: func(_ context.Context, state []byte, games map[ident.GameID][]byte, images map[string][]byte) (visitors.Session, error) {
			restoreCalls.Add(1)
			if bytes.Contains(state, []byte("bad")) {
				return visitors.Session{}, fmt.Errorf("%w: tampered state", errtext.ErrInvalidInput)
			}
			if bytes.Contains(state, []byte("limit")) {
				return visitors.Session{}, errtext.ErrStorageLimit
			}
			if len(games) == 0 || len(images) == 0 {
				return visitors.Session{}, fmt.Errorf("%w: missing parts", errtext.ErrInvalidInput)
			}
			rs := &stubSaveSession{serverID: "srv-restored"}
			rs.rev.Store(0)
			return visitors.Session{
				Save:    rs,
				Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }),
			}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Acquire cookie via manifest.
	mRec := httptest.NewRecorder()
	h.ServeHTTP(mRec, httptest.NewRequest(http.MethodGet, "/browser-save/manifest", nil))
	if mRec.Code != http.StatusOK {
		t.Fatalf("GET manifest = %d: %s", mRec.Code, mRec.Body)
	}
	if got := mRec.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", got)
	}
	cookie := mRec.Result().Cookies()[0]

	// Missing game/image return 404.
	for _, path := range []string{"/browser-save/games/99", "/browser-save/games/abc", "/browser-save/images/badhash", "/browser-save/images/" + strings.Repeat("d", 64)} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.AddCookie(cookie)
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET %s = %d, want 404", path, rec.Code)
		}
	}

	// Valid game & state headers.
	gRec := httptest.NewRecorder()
	gReq := httptest.NewRequest(http.MethodGet, "/browser-save/games/1", nil)
	gReq.AddCookie(cookie)
	h.ServeHTTP(gRec, gReq)
	if gRec.Code != http.StatusOK || gRec.Header().Get("X-Browser-Save-Hash") != strings.Repeat("c", 64) {
		t.Fatalf("GET game = (%d, hash=%q)", gRec.Code, gRec.Header().Get("X-Browser-Save-Hash"))
	}

	// Malformed multipart parts return 400.
	buildMP := func(fields map[string][]byte) (string, *bytes.Buffer) {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		for k, v := range fields {
			w, _ := mw.CreateFormField(k)
			_, _ = w.Write(v)
		}
		_ = mw.Close()
		return mw.FormDataContentType(), &buf
	}
	for name, fields := range map[string]map[string][]byte{
		"missing_generation": {"state": []byte(`{}`)},
		"bad_generation":     {"generation": []byte("abc"), "state": []byte(`{}`)},
		"unknown_part":       {"generation": []byte("2"), "state": []byte(`{}`), "extra": []byte("x")},
		"bad_game_id":        {"generation": []byte("2"), "state": []byte(`{}`), "game:0": []byte(`{}`)},
		"bad_image_hash":     {"generation": []byte("2"), "state": []byte(`{}`), "image:nothex": []byte("x")},
	} {
		ct, body := buildMP(fields)
		req := httptest.NewRequest(http.MethodPost, "/browser-save/restore", body)
		req.Header.Set("Content-Type", ct)
		req.AddCookie(cookie)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("%s: status = %d, want 400: %s", name, rec.Code, rec.Body)
		}
	}

	// Oversized multipart body returns 413.
	ctBig, bigBody := buildMP(map[string][]byte{
		"generation": []byte("2"),
		"state":      bytes.Repeat([]byte("x"), 300*1024),
	})
	bigReq := httptest.NewRequest(http.MethodPost, "/browser-save/restore", bigBody)
	bigReq.Header.Set("Content-Type", ctBig)
	bigReq.AddCookie(cookie)
	bigRec := httptest.NewRecorder()
	h.ServeHTTP(bigRec, bigReq)
	if bigRec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized restore = %d, want 413: %s", bigRec.Code, bigRec.Body)
	}

	// ErrStorageLimit from Restore returns 413.
	ctLim, limBody := buildMP(map[string][]byte{"generation": []byte("2"), "state": []byte("limit")})
	limReq := httptest.NewRequest(http.MethodPost, "/browser-save/restore", limBody)
	limReq.Header.Set("Content-Type", ctLim)
	limReq.AddCookie(cookie)
	limRec := httptest.NewRecorder()
	h.ServeHTTP(limRec, limReq)
	if limRec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("storage limit restore = %d, want 413", limRec.Code)
	}

	// Valid restore advances generation to 5.
	ctOK, okBody := buildMP(map[string][]byte{
		"generation":       []byte("5"),
		"state":            []byte(`{"ok":true}`),
		"game:1":           []byte(`{"id":1}`),
		"image:" + imgHash: []byte("img"),
	})
	okReq := httptest.NewRequest(http.MethodPost, "/browser-save/restore", okBody)
	okReq.Header.Set("Content-Type", ctOK)
	okReq.AddCookie(cookie)
	okRec := httptest.NewRecorder()
	h.ServeHTTP(okRec, okReq)
	if okRec.Code != http.StatusOK {
		t.Fatalf("valid restore = %d: %s", okRec.Code, okRec.Body)
	}
	var okResp struct {
		Server     string `json:"server"`
		Revision   uint32 `json:"revision"`
		Generation uint64 `json:"generation"`
	}
	if err := json.Unmarshal(okRec.Body.Bytes(), &okResp); err != nil {
		t.Fatal(err)
	}
	if okResp.Server != "srv-restored" || okResp.Generation != 5 {
		t.Fatalf("unexpected restore response: %+v", okResp)
	}

	// Forget clears active visitor.
	fReq := httptest.NewRequest(http.MethodPost, "/browser-save/forget", nil)
	fReq.AddCookie(cookie)
	fRec := httptest.NewRecorder()
	h.ServeHTTP(fRec, fReq)
	if fRec.Code != http.StatusOK || mgr.ActiveCount() != 0 {
		t.Fatalf("forget = (%d, active=%d)", fRec.Code, mgr.ActiveCount())
	}
}
