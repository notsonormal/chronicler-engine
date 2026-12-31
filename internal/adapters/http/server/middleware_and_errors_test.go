package server

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/render"
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/observe"
	"github.com/notsonormal/chronicler-engine/internal/application/revision"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

func TestStaticMiddlewareRoutesStaticRootFilesAndBrowserStorage(t *testing.T) {
	t.Parallel()
	dataDir := t.TempDir()
	imgDir := filepath.Join(dataDir, "images")
	if err := os.MkdirAll(imgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(imgDir, "hero.png"), []byte("PNG"), 0o644); err != nil {
		t.Fatal(err)
	}

	assetsFS := fstest.MapFS{
		"index.html": {Data: []byte("<html>shell</html>")},
		"styles.css": {Data: []byte("body{}")},
		"app.js":     {Data: []byte("console.log(1)")},
	}

	var nextCalls, bsCalls int
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalls++
		_, _ = w.Write([]byte("next:" + r.Method + " " + r.URL.Path))
	})
	bs := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bsCalls++
		_, _ = w.Write([]byte("bs:" + r.URL.Path))
	})

	h := NewStaticMiddleware(StaticDeps{
		Assets:   assetsFS,
		DataDirs: []string{dataDir},
		ResolveStaticImage: func(roots []string, rel string) (string, bool, error) {
			p := filepath.Join(roots[0], rel)
			if _, err := os.Stat(p); err == nil {
				return p, true, nil
			}
			return "", false, nil
		},
		BrowserStorage: bs,
	}, next)

	for _, tc := range []struct {
		method string
		path   string
		code   int
		want   string
	}{
		{http.MethodGet, "/health", http.StatusOK, "ok\n"},
		{http.MethodGet, "/assets/app.js", http.StatusOK, "console.log(1)"},
		{http.MethodGet, "/styles.css", http.StatusOK, "body{}"},
		{http.MethodGet, "/data/images/hero.png", http.StatusOK, "PNG"},
		{http.MethodGet, "/favicon.ico", http.StatusNotFound, ""},
		{http.MethodGet, "/robots.txt", http.StatusNotFound, ""},
		{http.MethodPost, "/wp-admin", http.StatusNotFound, ""},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
		if rec.Code != tc.code {
			t.Errorf("%s %s = %d, want %d (%q)", tc.method, tc.path, rec.Code, tc.code, rec.Body.String())
		}
		if tc.want != "" && rec.Body.String() != tc.want {
			t.Errorf("%s %s body = %q, want %q", tc.method, tc.path, rec.Body.String(), tc.want)
		}
	}
	for _, path := range []string{"/health", "/assets/app.js", "/data/images/hero.png", "/styles.css"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, nil))
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("POST %s = %d, want 405", path, rec.Code)
		}
		if got := rec.Header().Get("Allow"); got != "GET, HEAD" {
			t.Errorf("POST %s Allow = %q, want %q", path, got, "GET, HEAD")
		}
	}
	crossHealth := httptest.NewRequest(http.MethodPost, "/health", nil)
	crossHealth.Host = "example.com"
	crossHealth.Header.Set("Origin", "https://evil.example")
	crossHealthRec := httptest.NewRecorder()
	h.ServeHTTP(crossHealthRec, crossHealth)
	if crossHealthRec.Code != http.StatusForbidden {
		t.Fatalf("cross-site POST /health = %d, want 403", crossHealthRec.Code)
	}
	if nextCalls != 0 || bsCalls != 0 {
		t.Fatalf("static/unknown routes reached next=%d bs=%d", nextCalls, bsCalls)
	}

	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/"},
		{http.MethodGet, "/screen"},
		{http.MethodGet, "/action"},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
		if rec.Code != http.StatusOK || rec.Body.String() != "next:"+tc.method+" "+tc.path {
			t.Errorf("app route %s %s = %d %q", tc.method, tc.path, rec.Code, rec.Body.String())
		}
	}

	bsReq := httptest.NewRequest(http.MethodGet, "/browser-storage/manifest", nil)
	bsRec := httptest.NewRecorder()
	h.ServeHTTP(bsRec, bsReq)
	if bsRec.Code != http.StatusOK || bsRec.Body.String() != "bs:/browser-storage/manifest" {
		t.Fatalf("browser-storage route = %d %q", bsRec.Code, bsRec.Body.String())
	}

	crossSite := httptest.NewRequest(http.MethodPost, "/browser-storage/forget", nil)
	crossSite.Host = "example.com"
	crossSite.Header.Set("Origin", "https://evil.example")
	crossRec := httptest.NewRecorder()
	h.ServeHTTP(crossRec, crossSite)
	if crossRec.Code != http.StatusForbidden {
		t.Fatalf("cross-site browser-storage POST = %d, want 403", crossRec.Code)
	}
	if bsCalls != 1 {
		t.Fatalf("bsCalls = %d, want 1 (cross-site POST should be blocked)", bsCalls)
	}
}

func TestSettingsErrorMappingHandlesStorageLimitAndSentinels(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		err        error
		notFound   bool
		wantStatus int
		wantReason string
		wantText   string
	}{
		{err: fmt.Errorf("%w: cap reached", errtext.ErrStorageLimit), wantStatus: http.StatusRequestEntityTooLarge, wantReason: "storage-limit", wantText: "cap reached."},
		{err: fmt.Errorf("%w: The Game file is larger than 50 MB", games.ErrGameFileTooLarge), wantStatus: http.StatusRequestEntityTooLarge, wantReason: "file-too-large", wantText: "The Game file is larger than 50 MB."},
		{err: fmt.Errorf("%w: The World file is larger than 50 MB", catalogue.ErrWorldFileTooLarge), wantStatus: http.StatusRequestEntityTooLarge, wantReason: "file-too-large", wantText: "The World file is larger than 50 MB."},
		{err: fmt.Errorf("%w: missing", errtext.ErrNotFound), notFound: true, wantStatus: http.StatusNotFound, wantReason: "not-found", wantText: "missing."},
		{err: fmt.Errorf("%w: missing", errtext.ErrNotFound), notFound: false, wantStatus: http.StatusBadRequest, wantReason: "not-found", wantText: "missing."},
		{err: &games.InvalidError{Reason: "World not found"}, wantStatus: http.StatusBadRequest, wantReason: "invalid", wantText: "World not found."},
	} {
		status, reason, msg, matched := classifyError(tc.err, tc.notFound)
		if !matched || status != tc.wantStatus || reason != tc.wantReason || msg+"." != tc.wantText {
			t.Errorf("classifyError(%v, %v) = (%d, %q, %q, %v), want (%d, %q, %q, true)",
				tc.err, tc.notFound, status, reason, msg, matched, tc.wantStatus, tc.wantReason, tc.wantText)
		}

		var logBuf bytes.Buffer
		log := slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))
		s := &server{Deps: Deps{Ledger: revision.New(nil)}}
		rec := httptest.NewRecorder()
		observeRequests(log, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			s.writeSettingsError(w, http.MethodPost, gameWords, "", tc.err, tc.notFound)
		})).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/games", nil))
		if rec.Code != tc.wantStatus {
			t.Errorf("writeSettingsError(%v) status = %d, want %d", tc.err, rec.Code, tc.wantStatus)
		}
		if !strings.Contains(rec.Body.String(), tc.wantText) {
			t.Errorf("writeSettingsError(%v) body = %q, want %q", tc.err, rec.Body.String(), tc.wantText)
		}
		if tc.wantStatus == http.StatusBadRequest && !strings.Contains(logBuf.String(), "reason="+tc.wantReason) {
			t.Errorf("writeSettingsError(%v) log = %q, want reason=%s", tc.err, logBuf.String(), tc.wantReason)
		}
	}
}

type stampDialogObserver struct {
	dialogs []bool
}

func (o *stampDialogObserver) Step(action string, fields observe.Fields) {
	if action == observe.ActPostStamp {
		v, _ := fields[observe.FieldDialog].(bool)
		o.dialogs = append(o.dialogs, v)
	}
}

type stubGames struct{}

func (stubGames) Initial(context.Context) (ident.GameID, bool, error) { return 0, false, nil }
func (stubGames) Exists(context.Context, ident.GameID) (bool, error)  { return false, nil }
func (stubGames) Create(context.Context, games.CreateRequest) (ident.GameID, error) {
	return 42, nil
}
func (stubGames) ExpandUser(context.Context, ident.GameID, string) (string, error) {
	return "", nil
}
func (stubGames) Export(context.Context, ident.GameID) (games.GameExportResult, error) {
	return games.GameExportResult{}, nil
}
func (stubGames) Import(context.Context, []byte) (ident.GameID, error) {
	return 43, nil
}

func TestStampPostsMarksDialogRoutesFromRouteTable(t *testing.T) {
	t.Parallel()
	obs := &stampDialogObserver{}
	renderer, err := render.New()
	if err != nil {
		t.Fatal(err)
	}
	srv := New(Deps{
		Ledger:   revision.New(obs),
		Games:    stubGames{},
		Renderer: renderer,
	})

	postForm := func(path string, form url.Values) int {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		return rec.Code
	}

	validGameForm := url.Values{
		"world_key":                 {"tower"},
		"persona_key":               {"amy"},
		"narrator_mode":             {"novel"},
		"narrative_perspective":     {"third"},
		"narrative_tense":           {"past"},
		"system_preset_id":          {"sys"},
		"quantifier_preset_id":      {"quant"},
		"objective_check_preset_id": {"obj"},
		"impersonate_preset_id":     {"imp"},
		"options_preset_id":         {"opt"},
	}

	if code := postForm("/games", validGameForm); code != http.StatusOK {
		t.Fatalf("POST /games valid = %d", code)
	}
	if code := postForm("/games", url.Values{}); code != http.StatusBadRequest {
		t.Fatalf("POST /games invalid = %d", code)
	}

	var mp bytes.Buffer
	mw := multipart.NewWriter(&mp)
	fw, err := mw.CreateFormFile(gameFileUploadField, "game.zip")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = fw.Write([]byte("zipbytes"))
	_ = mw.Close()
	impReq := httptest.NewRequest(http.MethodPost, "/games/import", &mp)
	impReq.Header.Set("Content-Type", mw.FormDataContentType())
	impRec := httptest.NewRecorder()
	srv.ServeHTTP(impRec, impReq)
	if impRec.Code != http.StatusOK {
		t.Fatalf("POST /games/import = %d: %s", impRec.Code, impRec.Body.String())
	}

	if code := postForm("/games/import", url.Values{}); code != http.StatusBadRequest {
		t.Fatalf("POST /games/import bad multipart = %d", code)
	}
	if code := postForm("/games/bad/switch", url.Values{}); code != http.StatusBadRequest {
		t.Fatalf("POST /games/bad/switch = %d", code)
	}

	want := []bool{true, false, true, false, false}
	if len(obs.dialogs) != len(want) {
		t.Fatalf("dialogs = %v, want %v", obs.dialogs, want)
	}
	for i := range want {
		if obs.dialogs[i] != want[i] {
			t.Errorf("dialogs[%d] = %v, want %v", i, obs.dialogs[i], want[i])
		}
	}
}
