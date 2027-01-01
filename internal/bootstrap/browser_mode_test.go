package bootstrap_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/visitors"
	"github.com/notsonormal/chronicler-engine/internal/bootstrap"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/testkit/testimages"
)

// [docs/specs/visitors.md] SCENARIO: 1
func TestBrowserModeCreatesNoDatabaseAndIsolatesVisitors(t *testing.T) {
	t.Parallel()
	roParent := t.TempDir()
	if err := os.Chmod(roParent, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(roParent, 0o755) })

	mockDir := mockData(t)
	scriptPath := filepath.Join(t.TempDir(), "mock-script.json")
	if err := os.WriteFile(scriptPath, []byte(`{"narration":[{"status":500,"body":"simulated failure"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}

	sig := newStepSignal()
	trueVal := true
	cfg := bootstrap.Config{
		Addr:         "127.0.0.1:0",
		StorageMode:  bootstrap.StorageBrowser,
		DataDirs:     []string{mockDir},
		DBPath:       filepath.Join(roParent, "db", "never.sqlite"),
		Persona:      "leon_blackwood",
		StorePrompts: &trueVal,
		MockScript:   scriptPath,
		Observer:     sig,
	}
	addr := servingAddr.FindStringSubmatch(startEngine(t, cfg))[1]
	base := "http://" + addr

	entries, err := os.ReadDir(roParent)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected zero files in %s, got %v", roParent, entries)
	}

	jarA, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	jarB, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	clientA := &http.Client{Jar: jarA}
	clientB := &http.Client{Jar: jarB}

	if body := httpGetWithClient(t, clientA, base+"/health"); !strings.Contains(body, "ok") {
		t.Fatalf("GET /health = %q", body)
	}
	if u, _ := url.Parse(base); len(jarA.Cookies(u)) != 0 {
		t.Fatalf("GET /health set visitor cookies: %v", jarA.Cookies(u))
	}

	resA, err := clientA.Get(base + "/")
	if err != nil {
		t.Fatal(err)
	}
	_ = resA.Body.Close()
	if resA.StatusCode != http.StatusOK {
		t.Fatalf("GET / = %d", resA.StatusCode)
	}
	var cookieA *http.Cookie
	for _, c := range resA.Cookies() {
		if c.Name == visitors.VisitorCookieName {
			cookieA = c
		}
	}
	if cookieA == nil || cookieA.Value == "" || !cookieA.HttpOnly || cookieA.SameSite != http.SameSiteLaxMode || cookieA.Path != "/" || cookieA.Secure {
		t.Fatalf("Visitor A cookie = %+v, want HttpOnly, SameSite=Lax, Path=/, Secure=false", cookieA)
	}

	protoReq, err := http.NewRequestWithContext(t.Context(), http.MethodGet, base+"/", nil)
	if err != nil {
		t.Fatal(err)
	}
	protoReq.Header.Set("X-Forwarded-Proto", "https")
	protoRes, err := (&http.Client{}).Do(protoReq)
	if err != nil {
		t.Fatal(err)
	}
	_ = protoRes.Body.Close()
	var protoCookie *http.Cookie
	for _, c := range protoRes.Cookies() {
		if c.Name == visitors.VisitorCookieName {
			protoCookie = c
		}
	}
	if protoCookie == nil || !protoCookie.Secure {
		t.Fatalf("HTTPS forwarded cookie = %+v, want Secure=true", protoCookie)
	}

	var chA, chB struct {
		Server string `json:"server"`
	}
	if err := json.Unmarshal([]byte(httpGetWithClient(t, clientA, base+"/changes")), &chA); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(httpGetWithClient(t, clientB, base+"/changes")), &chB); err != nil {
		t.Fatal(err)
	}
	if chA.Server == "" || chB.Server == "" || chA.Server == chB.Server {
		t.Fatalf("expected distinct server IDs: A=%q B=%q", chA.Server, chB.Server)
	}

	if status, body := httpPostFormWithClient(t, clientA, base+"/action", url.Values{"command": {"trigger failure"}}); status != http.StatusOK {
		t.Fatalf("POST /action (failure) = (%d, %s)", status, body)
	}
	waitHTTPIdleWithClient(t, clientA, base, sig)

	if status, body := httpPostFormWithClient(t, clientA, base+"/action", url.Values{"command": {"step into hall"}}); status != http.StatusOK {
		t.Fatalf("POST /action (ok) = (%d, %s)", status, body)
	}
	waitHTTPIdleWithClient(t, clientA, base, sig)

	pngBytes := testimages.PNG("visitor-a-boot-test")
	var mp bytes.Buffer
	mw := multipart.NewWriter(&mp)
	for k, v := range map[string]string{"id": "boot_ally", "name": "Boot Ally", "description": "Test."} {
		if err := mw.WriteField(k, v); err != nil {
			t.Fatal(err)
		}
	}
	fw, err := mw.CreateFormFile("headshot_upload", "ally.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write(pngBytes); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	upReq, err := http.NewRequestWithContext(t.Context(), http.MethodPost, base+"/worlds/death_flag/characters", &mp)
	if err != nil {
		t.Fatal(err)
	}
	upReq.Header.Set("Content-Type", mw.FormDataContentType())
	upRes, err := clientA.Do(upReq)
	if err != nil {
		t.Fatal(err)
	}
	_ = upRes.Body.Close()
	if upRes.StatusCode != http.StatusOK {
		t.Fatalf("POST character upload = %d", upRes.StatusCode)
	}

	expRes, err := clientA.Get(base + "/games/1/export")
	if err != nil {
		t.Fatal(err)
	}
	gameZip, err := io.ReadAll(expRes.Body)
	_ = expRes.Body.Close()
	if err != nil || expRes.StatusCode != http.StatusOK {
		t.Fatalf("GET /games/1/export = %d, err=%v", expRes.StatusCode, err)
	}

	screenB := httpGetWithClient(t, clientB, base+"/screen?parts=story-log,settings")
	if strings.Contains(screenB, "step into hall") || strings.Contains(screenB, "Boot Ally") {
		t.Fatalf("Visitor B saw Visitor A state before import")
	}
	if !strings.Contains(screenB, `id="stop-storing-prompts-switch"`) || !strings.Contains(screenB, `disabled`) {
		t.Fatalf("browser mode did not force prompt storage locked off")
	}

	var impBuf bytes.Buffer
	impMW := multipart.NewWriter(&impBuf)
	impFW, err := impMW.CreateFormFile("game_file", "save.zip")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := impFW.Write(gameZip); err != nil {
		t.Fatal(err)
	}
	if err := impMW.Close(); err != nil {
		t.Fatal(err)
	}
	impReq, err := http.NewRequestWithContext(t.Context(), http.MethodPost, base+"/games/import", &impBuf)
	if err != nil {
		t.Fatal(err)
	}
	impReq.Header.Set("Content-Type", impMW.FormDataContentType())
	impRes, err := clientB.Do(impReq)
	if err != nil {
		t.Fatal(err)
	}
	_ = impRes.Body.Close()
	if impRes.StatusCode != http.StatusOK {
		t.Fatalf("POST /games/import = %d", impRes.StatusCode)
	}

	entriesAfter, err := os.ReadDir(roParent)
	if err != nil {
		t.Fatal(err)
	}
	if len(entriesAfter) != 0 {
		t.Fatalf("expected zero files in %s after full session, got %v", roParent, entriesAfter)
	}
}

func TestBrowserModeFailsFastOnUnknownWorld(t *testing.T) {
	t.Parallel()
	cfg := bootstrap.DefaultConfig()
	cfg.StorageMode = bootstrap.StorageBrowser
	cfg.DataDirs = []string{"../../data"}
	cfg.World = "nonexistent_world"
	if app, err := bootstrap.Build(context.Background(), cfg); err == nil {
		_ = app.Close()
		t.Fatal("expected Build to fail for unknown World in browser mode")
	}

	noDefaultDir := copyDataDir(t)
	if err := os.RemoveAll(filepath.Join(noDefaultDir, "worlds", "death_flag")); err != nil {
		t.Fatal(err)
	}
	noDefaultCfg := bootstrap.DefaultConfig()
	noDefaultCfg.StorageMode = bootstrap.StorageBrowser
	noDefaultCfg.DataDirs = []string{noDefaultDir}
	noDefaultCfg.World = ""
	if app, err := bootstrap.Build(context.Background(), noDefaultCfg); err == nil {
		_ = app.Close()
		t.Fatal("expected Build to fail when default World death_flag is missing in browser mode")
	} else if !strings.Contains(err.Error(), "death_flag") {
		t.Fatalf("missing default World error %q lacks death_flag", err)
	}
}

func subprocessTestArgs(t *testing.T, testName string) []string {
	t.Helper()
	args := []string{"-test.v", "-test.run=^" + testName + "$"}
	if testing.CoverMode() != "" {
		// Coverage runs write counters under TMPDIR unless pointed at a writable gocoverdir.
		args = append(args, "-test.gocoverdir="+t.TempDir())
	}
	return args
}

func TestBrowserModeTextCheckWritesZeroFiles(t *testing.T) {
	t.Parallel()
	if os.Getenv("GO_WANT_BROWSER_TEXTCHECK_SUBPROCESS") != "1" {
		dataDir := mockData(t)
		roTmp := t.TempDir()
		if err := os.Chmod(roTmp, 0o555); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(roTmp, 0o755) })

		cmd := exec.CommandContext(t.Context(), os.Args[0], subprocessTestArgs(t, "TestBrowserModeTextCheckWritesZeroFiles")...)
		cmd.Env = append(os.Environ(),
			"GO_WANT_BROWSER_TEXTCHECK_SUBPROCESS=1",
			"TMPDIR="+roTmp,
			"BROWSER_TEST_DATA_DIR="+dataDir,
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("subprocess failed: %v\n%s", err, out)
		}
		entries, err := os.ReadDir(roTmp)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 0 {
			t.Fatalf("expected zero files in TMPDIR %s, got %v", roTmp, entries)
		}
		return
	}

	sig := newStepSignal()
	cfg := bootstrap.Config{
		Addr:        "127.0.0.1:0",
		StorageMode: bootstrap.StorageBrowser,
		DataDirs:    []string{os.Getenv("BROWSER_TEST_DATA_DIR")},
		Persona:     "leon_blackwood",
		Observer:    sig,
	}
	app, err := bootstrap.Build(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	defer func() { _ = app.Close() }()

	srv := httptest.NewServer(app.Handler)
	defer srv.Close()
	client := newBrowserTestClient(t)

	settingsHTML := httpGetWithClient(t, client, srv.URL+"/screen?parts=settings")
	if strings.Contains(settingsHTML, "subtab-text-check") || strings.Contains(settingsHTML, "settings-text-check") {
		t.Fatalf("browser mode settings exposed Text Check controls: %s", settingsHTML)
	}

	enableCode, enableBody := httpPostFormWithClient(t, client, srv.URL+"/settings/text-check", url.Values{"check_mode": {"spell"}})
	if enableCode != http.StatusBadRequest || !strings.Contains(enableBody, "unavailable") {
		t.Fatalf("POST /settings/text-check = (%d, %q), want 400 unavailable", enableCode, enableBody)
	}

	okCode, okBody := httpPostFormWithClient(t, client, srv.URL+"/action/check", url.Values{"command": {"look at the casle"}})
	if okCode != http.StatusOK {
		t.Fatalf("POST /action/check with disabled mode = (%d, %q), want 200", okCode, okBody)
	}
	waitHTTPIdleWithClient(t, client, srv.URL, sig)

	fetched := fetchFullBrowserStorage(t, client, srv.URL)
	decoded, err := datafiles.DecodeBrowserStorageState(fetched.state, 0)
	if err != nil {
		t.Fatalf("DecodeBrowserStorageState: %v", err)
	}
	decoded.Settings.TextCheck.Mode = settings.TextCheckSpell
	encEnabled, err := datafiles.EncodeBrowserStorageState(decoded)
	if err != nil {
		t.Fatalf("EncodeBrowserStorageState: %v", err)
	}
	restoreCode, restoreBody := postRestoreMultipart(t, client, srv.URL, strconv.FormatUint(fetched.manifest.Generation+1, 10), encEnabled.Data, fetched.games, fetched.images)
	if restoreCode != http.StatusOK {
		t.Fatalf("restore with enabled text check = (%d, %s)", restoreCode, restoreBody)
	}

	checkCode, checkBody := httpPostFormWithClient(t, client, srv.URL+"/action/check", url.Values{"command": {"look at the casle"}})
	if checkCode != http.StatusBadRequest || !strings.Contains(checkBody, "unavailable") {
		t.Fatalf("POST /action/check after enabled snapshot = (%d, %q), want 400 unavailable", checkCode, checkBody)
	}
}

func TestBrowserModeMemoryAndStartupMeasurement(t *testing.T) {
	t.Parallel()
	if os.Getenv("GO_WANT_BROWSER_MEMORY_SUBPROCESS") != "1" {
		// Isolate heap measurement from parallel bootstrap tests sharing this process.
		cmd := exec.CommandContext(t.Context(), os.Args[0], subprocessTestArgs(t, "TestBrowserModeMemoryAndStartupMeasurement")...)
		cmd.Env = append(os.Environ(),
			"GO_WANT_BROWSER_MEMORY_SUBPROCESS=1",
			"BROWSER_TEST_DATA_DIR="+mockData(t),
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("subprocess failed: %v\n%s", err, out)
		}
		return
	}
	cfg := bootstrap.Config{
		Addr:               "127.0.0.1:0",
		StorageMode:        bootstrap.StorageBrowser,
		DataDirs:           []string{os.Getenv("BROWSER_TEST_DATA_DIR")},
		Persona:            "leon_blackwood",
		VisitorMaxVisitors: 64,
	}
	app, err := bootstrap.Build(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	defer func() { _ = app.Close() }()

	readRSSBytes := func() uint64 {
		raw, err := os.ReadFile("/proc/self/statm")
		if err != nil {
			return 0
		}
		fields := strings.Fields(string(raw))
		if len(fields) < 2 {
			return 0
		}
		pages, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			return 0
		}
		return pages * uint64(os.Getpagesize())
	}

	runtime.GC()
	var baseMS runtime.MemStats
	runtime.ReadMemStats(&baseMS)
	baseRSS := readRSSBytes()

	spawnVisitor := func(idx int) time.Duration {
		start := time.Now()
		rec := httptest.NewRecorder()
		app.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/screen?parts=header,story-log,visual-sidebar,status-display", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("visitor %d GET /screen = %d: %s", idx, rec.Code, rec.Body)
		}
		var cookie *http.Cookie
		for _, c := range rec.Result().Cookies() {
			if c.Name == visitors.VisitorCookieName {
				cookie = c
			}
		}
		if cookie == nil {
			t.Fatalf("visitor %d missing cookie", idx)
		}
		return time.Since(start)
	}

	var durations []time.Duration
	type checkpoint struct {
		count int
		ms    runtime.MemStats
		rss   uint64
	}
	var checkpoints []checkpoint

	for i := 1; i <= 20; i++ {
		durations = append(durations, spawnVisitor(i))
		if i == 1 || i == 10 || i == 20 {
			runtime.GC()
			var ms runtime.MemStats
			runtime.ReadMemStats(&ms)
			checkpoints = append(checkpoints, checkpoint{count: i, ms: ms, rss: readRSSBytes()})
		}
	}

	var totalDur time.Duration
	for _, d := range durations {
		totalDur += d
	}
	avgStart := totalDur / time.Duration(len(durations))
	t.Logf("baseline: HeapAlloc=%.2f MiB HeapInuse=%.2f MiB RSS=%.2f MiB avgVisitorStart=%s",
		float64(baseMS.HeapAlloc)/(1024*1024),
		float64(baseMS.HeapInuse)/(1024*1024),
		float64(baseRSS)/(1024*1024),
		avgStart,
	)
	for _, cp := range checkpoints {
		t.Logf("visitors=%2d: HeapAlloc=%.2f MiB HeapInuse=%.2f MiB RSS=%.2f MiB",
			cp.count,
			float64(cp.ms.HeapAlloc)/(1024*1024),
			float64(cp.ms.HeapInuse)/(1024*1024),
			float64(cp.rss)/(1024*1024),
		)
		if cp.count == 10 && cp.ms.HeapInuse >= 256*1024*1024 {
			t.Fatalf("10 visitors HeapInuse = %.2f MiB, exceeds 256 MiB budget", float64(cp.ms.HeapInuse)/(1024*1024))
		}
	}
}

func httpGetWithClient(t *testing.T, c *http.Client, rawURL string) string {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, rawURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET %s = %d: %s", rawURL, res.StatusCode, body)
	}
	return string(body)
}

func httpPostFormWithClient(t *testing.T, c *http.Client, rawURL string, form url.Values) (int, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, rawURL, strings.NewReader(form.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, string(body)
}

func waitHTTPIdleWithClient(t *testing.T, c *http.Client, base string, sig *stepSignal) {
	t.Helper()
	for {
		ch := sig.next()
		if httpGetWithClient(t, c, base+"/debug/is_busy") == "false" {
			return
		}
		<-ch
	}
}
