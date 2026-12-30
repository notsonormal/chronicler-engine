package browserstorage_test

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

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/browserstorage"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/visitors"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

type stubSaveSession struct {
	serverID string
	rev      atomic.Uint32
	ver      atomic.Uint64
	snap     visitors.SaveSnapshot
	calls    atomic.Int32
}

func (s *stubSaveSession) Revision() uint32    { return s.rev.Load() }
func (s *stubSaveSession) DataVersion() uint64 { return s.ver.Load() }
func (s *stubSaveSession) ServerID() string    { return s.serverID }
func (s *stubSaveSession) SaveSnapshot() (visitors.SaveSnapshot, error) {
	s.calls.Add(1)
	return s.snap, nil
}

func TestEndpointsAndMultipartValidation(t *testing.T) {
	t.Parallel()

	imgHash := strings.Repeat("a", 64)
	imgWireHash := strings.Repeat("e", 64)
	saveSess := &stubSaveSession{
		serverID: "srv-1",
		snap: visitors.SaveSnapshot{
			ServerID:    "srv-1",
			Revision:    3,
			Generation:  1,
			Fresh:       false,
			State:       []byte(`{"state":1}`),
			StateHash:   strings.Repeat("b", 64),
			Games:       map[ident.GameID]visitors.SaveBlob{1: {Data: []byte(`{"game":1}`), Hash: strings.Repeat("c", 64)}},
			ImageHashes: []string{imgHash},
			Images:      map[string]visitors.SaveBlob{imgHash: {Data: []byte("CHRIMG\x01\x00\x09image/pngPNG"), Hash: imgWireHash}},
		},
	}
	saveSess.rev.Store(3)
	saveSess.ver.Store(1)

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
	h, err := browserstorage.New(browserstorage.Deps{
		SchemaVersion: 1,
		Visitors:      mgr,
		MaxBytes:      2048,
		Restore: func(_ context.Context, generation uint64, req browserstorage.RestoreRequest) (visitors.Session, error) {
			restoreCalls.Add(1)
			if generation == 0 {
				return visitors.Session{}, fmt.Errorf("%w: zero generation", errtext.ErrInvalidInput)
			}
			if bytes.Contains(req.State, []byte("bad")) {
				return visitors.Session{}, fmt.Errorf("%w: tampered state", errtext.ErrInvalidInput)
			}
			if bytes.Contains(req.State, []byte("limit")) {
				return visitors.Session{}, errtext.ErrStorageLimit
			}
			if len(req.Games) == 0 || len(req.Images) == 0 {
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

	mRec := httptest.NewRecorder()
	h.ServeHTTP(mRec, httptest.NewRequest(http.MethodGet, "/browser-storage/manifest", nil))
	if mRec.Code != http.StatusOK {
		t.Fatalf("GET manifest = %d: %s", mRec.Code, mRec.Body)
	}
	if got := mRec.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", got)
	}
	cookie := mRec.Result().Cookies()[0]

	for _, path := range []string{"/browser-storage/game?id=99", "/browser-storage/game?id=abc", "/browser-storage/image?hash=badhash", "/browser-storage/image?hash=" + strings.Repeat("d", 64)} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.AddCookie(cookie)
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET %s = %d, want 404", path, rec.Code)
		}
	}

	gRec := httptest.NewRecorder()
	gReq := httptest.NewRequest(http.MethodGet, "/browser-storage/game?id=1", nil)
	gReq.AddCookie(cookie)
	h.ServeHTTP(gRec, gReq)
	if gRec.Code != http.StatusOK || gRec.Header().Get("X-Browser-Storage-Hash") != strings.Repeat("c", 64) {
		t.Fatalf("GET game = (%d, hash=%q)", gRec.Code, gRec.Header().Get("X-Browser-Storage-Hash"))
	}
	imgRec := httptest.NewRecorder()
	imgReq := httptest.NewRequest(http.MethodGet, "/browser-storage/image?hash="+imgHash, nil)
	imgReq.AddCookie(cookie)
	h.ServeHTTP(imgRec, imgReq)
	if imgRec.Code != http.StatusOK || imgRec.Header().Get("X-Browser-Storage-Hash") != imgWireHash {
		t.Fatalf("GET image = (%d, hash=%q)", imgRec.Code, imgRec.Header().Get("X-Browser-Storage-Hash"))
	}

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
		req := httptest.NewRequest(http.MethodPost, "/browser-storage/restore", body)
		req.Header.Set("Content-Type", ct)
		req.AddCookie(cookie)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("%s: status = %d, want 400: %s", name, rec.Code, rec.Body)
		}
	}

	ctBig, bigBody := buildMP(map[string][]byte{
		"generation": []byte("2"),
		"state":      bytes.Repeat([]byte("x"), 300*1024),
	})
	bigReq := httptest.NewRequest(http.MethodPost, "/browser-storage/restore", bigBody)
	bigReq.Header.Set("Content-Type", ctBig)
	bigReq.AddCookie(cookie)
	bigRec := httptest.NewRecorder()
	h.ServeHTTP(bigRec, bigReq)
	if bigRec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized restore = %d, want 413: %s", bigRec.Code, bigRec.Body)
	}

	ctLim, limBody := buildMP(map[string][]byte{"generation": []byte("2"), "state": []byte("limit")})
	limReq := httptest.NewRequest(http.MethodPost, "/browser-storage/restore", limBody)
	limReq.Header.Set("Content-Type", ctLim)
	limReq.AddCookie(cookie)
	limRec := httptest.NewRecorder()
	h.ServeHTTP(limRec, limReq)
	if limRec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("storage limit restore = %d, want 413", limRec.Code)
	}

	ctOK, okBody := buildMP(map[string][]byte{
		"generation":       []byte("5"),
		"state":            []byte(`{"ok":true}`),
		"game:1":           []byte(`{"id":1}`),
		"image:" + imgHash: []byte("img"),
	})
	okReq := httptest.NewRequest(http.MethodPost, "/browser-storage/restore", okBody)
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

	fReq := httptest.NewRequest(http.MethodPost, "/browser-storage/forget", nil)
	fReq.AddCookie(cookie)
	fRec := httptest.NewRecorder()
	h.ServeHTTP(fRec, fReq)
	if fRec.Code != http.StatusOK || mgr.ActiveCount() != 0 {
		t.Fatalf("forget = (%d, active=%d)", fRec.Code, mgr.ActiveCount())
	}
}

type failingReader struct {
	err error
}

func (f failingReader) Read([]byte) (int, error) { return 0, f.err }

func TestEarlyRestorePrecheckRejectsStaleAndCapacityBeforeBuffering(t *testing.T) {
	t.Parallel()

	saveSess := &stubSaveSession{serverID: "srv-1"}
	saveSess.rev.Store(3)
	saveSess.ver.Store(2)

	var restoreCalls atomic.Int32
	mgr, err := visitors.New(visitors.Config{
		MaxVisitors: 1,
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

	h, err := browserstorage.New(browserstorage.Deps{
		SchemaVersion: 1,
		Visitors:      mgr,
		MaxBytes:      2048,
		Restore: func(context.Context, uint64, browserstorage.RestoreRequest) (visitors.Session, error) {
			restoreCalls.Add(1)
			return visitors.Session{}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	mRec := httptest.NewRecorder()
	h.ServeHTTP(mRec, httptest.NewRequest(http.MethodGet, "/browser-storage/manifest", nil))
	cookie := mRec.Result().Cookies()[0]
	saveSess.ver.Store(3)

	hdrStaleReq := httptest.NewRequest(http.MethodPost, "/browser-storage/restore", failingReader{err: fmt.Errorf("body should not be read")})
	hdrStaleReq.Header.Set("Content-Type", "multipart/form-data; boundary=abc")
	hdrStaleReq.Header.Set("X-Browser-Storage-Generation", "1")
	hdrStaleReq.AddCookie(cookie)
	hdrStaleRec := httptest.NewRecorder()
	h.ServeHTTP(hdrStaleRec, hdrStaleReq)
	if hdrStaleRec.Code != http.StatusConflict {
		t.Fatalf("header stale status = %d, want 409: %s", hdrStaleRec.Code, hdrStaleRec.Body)
	}

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	gw, _ := mw.CreateFormField("generation")
	_, _ = gw.Write([]byte("1"))
	sw, _ := mw.CreateFormField("state")
	_, _ = sw.Write(bytes.Repeat([]byte("z"), 64*1024))
	_ = mw.Close()

	partStaleReq := httptest.NewRequest(http.MethodPost, "/browser-storage/restore", &buf)
	partStaleReq.Header.Set("Content-Type", mw.FormDataContentType())
	partStaleReq.AddCookie(cookie)
	partStaleRec := httptest.NewRecorder()
	h.ServeHTTP(partStaleRec, partStaleReq)
	if partStaleRec.Code != http.StatusConflict {
		t.Fatalf("first-part stale status = %d, want 409 (not 413): %s", partStaleRec.Code, partStaleRec.Body)
	}

	capReq := httptest.NewRequest(http.MethodPost, "/browser-storage/restore", failingReader{err: fmt.Errorf("body should not be read")})
	capReq.Header.Set("Content-Type", "multipart/form-data; boundary=abc")
	capRec := httptest.NewRecorder()
	h.ServeHTTP(capRec, capReq)
	if capRec.Code != http.StatusServiceUnavailable {
		t.Fatalf("capacity precheck status = %d, want 503: %s", capRec.Code, capRec.Body)
	}
	if restoreCalls.Load() != 0 {
		t.Fatalf("restore callback ran %d times, want 0", restoreCalls.Load())
	}
}
