package bootstrap_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/visitors"
	"github.com/notsonormal/chronicler-engine/internal/bootstrap"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/testimages"
)

type browserStorageManifest struct {
	SchemaVersion   int               `json:"schema_version"`
	Server          string            `json:"server"`
	Revision        uint32            `json:"revision"`
	Generation      uint64            `json:"generation"`
	Fresh           bool              `json:"fresh"`
	StateHash       string            `json:"state_hash"`
	Games           map[string]string `json:"games"`
	Images          []string          `json:"images"`
	ImageWireHashes map[string]string `json:"image_wire_hashes"`
}

type fetchedBrowserStorage struct {
	manifest browserStorageManifest
	state    []byte
	games    map[string][]byte
	images   map[string][]byte
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func newBrowserTestClient(t *testing.T) *http.Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &http.Client{Jar: jar}
}

func getManifestWithClient(t *testing.T, c *http.Client, base string) (browserStorageManifest, http.Header) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, base+"/browser-storage/manifest", nil)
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
		t.Fatalf("GET /browser-storage/manifest = %d: %s", res.StatusCode, body)
	}
	var m browserStorageManifest
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatalf("decode manifest: %v (%s)", err, body)
	}
	return m, res.Header
}

func getBytesWithClient(t *testing.T, c *http.Client, rawURL string) (int, http.Header, []byte) {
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
	return res.StatusCode, res.Header, body
}

func fetchFullBrowserStorage(t *testing.T, c *http.Client, base string) fetchedBrowserStorage {
	t.Helper()
	m, _ := getManifestWithClient(t, c, base)
	status, hdr, stateBytes := getBytesWithClient(t, c, base+"/browser-storage/state")
	if status != http.StatusOK {
		t.Fatalf("GET /browser-storage/state = %d: %s", status, stateBytes)
	}
	if got := hdr.Get("X-Browser-Storage-Hash"); got != m.StateHash {
		t.Fatalf("state X-Browser-Storage-Hash = %q, want %q", got, m.StateHash)
	}
	if sha256Hex(stateBytes) != m.StateHash {
		t.Fatalf("state SHA-256 mismatch")
	}

	games := make(map[string][]byte, len(m.Games))
	for id, wantHash := range m.Games {
		gs, ghdr, gBytes := getBytesWithClient(t, c, base+"/browser-storage/game?id="+id)
		if gs != http.StatusOK {
			t.Fatalf("GET /browser-storage/game?id=%s = %d", id, gs)
		}
		if got := ghdr.Get("X-Browser-Storage-Hash"); got != wantHash {
			t.Fatalf("game %s X-Browser-Storage-Hash = %q, want %q", id, got, wantHash)
		}
		if sha256Hex(gBytes) != wantHash {
			t.Fatalf("game %s SHA-256 mismatch", id)
		}
		games[id] = gBytes
	}

	images := make(map[string][]byte, len(m.Images))
	for _, hash := range m.Images {
		is, ihdr, iBytes := getBytesWithClient(t, c, base+"/browser-storage/image?hash="+hash)
		if is != http.StatusOK {
			t.Fatalf("GET /browser-storage/image?hash=%s = %d", hash, is)
		}
		wantWireHash := m.ImageWireHashes[hash]
		if wantWireHash == "" {
			t.Fatalf("manifest missing image_wire_hashes entry for %s", hash)
		}
		if got := ihdr.Get("X-Browser-Storage-Hash"); got != wantWireHash {
			t.Fatalf("image %s X-Browser-Storage-Hash = %q, want %q", hash, got, wantWireHash)
		}
		if sha256Hex(iBytes) != wantWireHash {
			t.Fatalf("image %s SHA-256 mismatch", hash)
		}
		images[hash] = iBytes
	}

	return fetchedBrowserStorage{manifest: m, state: stateBytes, games: games, images: images}
}

func postRestoreMultipart(t *testing.T, c *http.Client, base string, gen string, state []byte, games, images map[string][]byte) (int, []byte) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if gen != "" {
		w, err := mw.CreateFormField("generation")
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(gen))
	}
	if state != nil {
		w, err := mw.CreateFormField("state")
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write(state)
	}
	for id, gBytes := range games {
		w, err := mw.CreateFormField("game:" + id)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write(gBytes)
	}
	for hash, iBytes := range images {
		w, err := mw.CreateFormField("image:" + hash)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write(iBytes)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, base+"/browser-storage/restore", &buf)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, body
}

// [docs/specs/visitor_storage.md] SCENARIO: 1
func TestBrowserStorageManifestAndDeltaFetching(t *testing.T) {
	t.Parallel()
	sig := newStepSignal()
	cfg := bootstrap.Config{
		Addr:        "127.0.0.1:0",
		StorageMode: bootstrap.StorageBrowser,
		DataDirs:    []string{mockData(t)},
		Persona:     "leon_blackwood",
		Observer:    sig,
	}
	base := "http://" + servingAddr.FindStringSubmatch(startEngine(t, cfg))[1]
	c := newBrowserTestClient(t)

	freshManifest, hdr := getManifestWithClient(t, c, base)
	if hdr.Get("Cache-Control") != "no-store" {
		t.Fatalf("manifest Cache-Control = %q, want no-store", hdr.Get("Cache-Control"))
	}
	if freshManifest.SchemaVersion != datafiles.BrowserStorageSchemaVersion || !freshManifest.Fresh || freshManifest.Generation != 0 {
		t.Fatalf("unexpected fresh manifest: %+v", freshManifest)
	}

	if status, body := httpPostFormWithClient(t, c, base+"/action", url.Values{"command": {"step inside"}}); status != http.StatusOK {
		t.Fatalf("POST /action = (%d, %s)", status, body)
	}
	waitHTTPIdleWithClient(t, c, base, sig)

	if status, body := httpPostFormWithClient(t, c, base+"/worlds", url.Values{
		"key": {"save_world"}, "name": {"Save World"}, "description": {"Custom."},
		"narrator_mode": {"novel"}, "narrative_perspective": {"third"}, "narrative_tense": {"past"},
		"map_json":       {`{"overworld":{"id":"overworld","name":"Overworld","regions":[{"id":"main","name":"Main","rooms":[{"id":"start","name":"Start","description":"Start."}]}]}}`},
		"scenarios_json": {`[]`},
	}); status != http.StatusOK {
		t.Fatalf("POST /worlds = (%d, %s)", status, body)
	}

	pngBytes := testimages.PNG("browser-storage-portrait")
	var mp bytes.Buffer
	mw := multipart.NewWriter(&mp)
	for k, v := range map[string]string{"id": "save_ally", "name": "Save Ally", "description": "Ally."} {
		_ = mw.WriteField(k, v)
	}
	fw, _ := mw.CreateFormFile("headshot_upload", "ally.png")
	_, _ = fw.Write(pngBytes)
	_ = mw.Close()
	upReq, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, base+"/worlds/death_flag/characters", &mp)
	upReq.Header.Set("Content-Type", mw.FormDataContentType())
	upRes, err := c.Do(upReq)
	if err != nil || upRes.StatusCode != http.StatusOK {
		t.Fatalf("POST character upload err=%v status=%v", err, upRes)
	}
	_ = upRes.Body.Close()

	save := fetchFullBrowserStorage(t, c, base)
	if save.manifest.Fresh || save.manifest.Generation == 0 {
		t.Fatalf("expected non-fresh manifest with generation >= 1, got %+v", save.manifest)
	}
	if len(save.manifest.Games) != 1 || len(save.manifest.Images) != 1 {
		t.Fatalf("manifest games=%v images=%v", save.manifest.Games, save.manifest.Images)
	}
	imgHash := sha256Hex(pngBytes)
	if save.manifest.Images[0] != imgHash {
		t.Fatalf("image hash = %q, want %q", save.manifest.Images[0], imgHash)
	}

	stStatus, stHdr, _ := getBytesWithClient(t, c, base+"/browser-storage/state")
	if stStatus != http.StatusOK || stHdr.Get("Cache-Control") != "no-store" || stHdr.Get("X-Browser-Storage-Generation") != strconv.FormatUint(save.manifest.Generation, 10) {
		t.Fatalf("state headers = %v (status %d)", stHdr, stStatus)
	}
	gStatus, gHdr, _ := getBytesWithClient(t, c, base+"/browser-storage/game?id=1")
	if gStatus != http.StatusOK || gHdr.Get("Cache-Control") != "no-store" || gHdr.Get("X-Browser-Storage-Generation") != strconv.FormatUint(save.manifest.Generation, 10) {
		t.Fatalf("game headers = %v (status %d)", gHdr, gStatus)
	}

	if code, _, _ := getBytesWithClient(t, c, base+"/browser-storage/game?id=99999"); code != http.StatusNotFound {
		t.Fatalf("missing game = %d, want 404", code)
	}
	if code, _, _ := getBytesWithClient(t, c, base+"/browser-storage/image?hash=missing"); code != http.StatusNotFound {
		t.Fatalf("missing image = %d, want 404", code)
	}
}

type recordedLLMCall struct {
	auth string
	body []byte
}

func startStubLLMServer(t *testing.T) (*httptest.Server, *[]recordedLLMCall, *sync.Mutex) {
	t.Helper()
	var mu sync.Mutex
	var calls []recordedLLMCall
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		mu.Lock()
		calls = append(calls, recordedLLMCall{auth: r.Header.Get("Authorization"), body: raw})
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"The chandelier sways gently above the hall."},"finish_reason":"stop"}]}`))
	}))
	t.Cleanup(srv.Close)
	return srv, &calls, &mu
}

// [docs/specs/visitor_storage.md] SCENARIO: 2
func TestBrowserStorageRestorePreservesIDsPromptParityAndConnectionAPIKey(t *testing.T) {
	t.Parallel()

	llmSrv, llmCalls, llmMu := startStubLLMServer(t)
	dataDir := mockData(t)

	sigA := newStepSignal()
	cfgA := bootstrap.Config{
		Addr:        "127.0.0.1:0",
		StorageMode: bootstrap.StorageBrowser,
		DataDirs:    []string{dataDir},
		Persona:     "leon_blackwood",
		Observer:    sigA,
	}
	baseA := "http://" + servingAddr.FindStringSubmatch(startEngine(t, cfgA))[1]
	clientA := newBrowserTestClient(t)

	const secretKey = "sk-visitor-restore-secret"
	if status, body := httpPostFormWithClient(t, clientA, baseA+"/connections/add", url.Values{
		"conn_name":     {"Visitor LLM"},
		"conn_provider": {"openrouter"},
		"conn_model":    {"openai/gpt-4o-mini"},
		"conn_api_key":  {secretKey},
		"conn_base_url": {llmSrv.URL},
	}); status != http.StatusOK {
		t.Fatalf("POST /connections/add = (%d, %s)", status, body)
	}
	settingsHTML := httpGetWithClient(t, clientA, baseA+"/screen?parts=settings")
	if strings.Contains(settingsHTML, secretKey) {
		t.Fatal("settings HTML leaked visitor API key")
	}
	const prefix = `id="connection-edit-open-`
	idx := strings.LastIndex(settingsHTML, prefix)
	if idx < 0 {
		t.Fatalf("could not find created connection id in settings HTML")
	}
	rest := settingsHTML[idx+len(prefix):]
	connID, _, ok := strings.Cut(rest, `"`)
	if !ok || connID == "" {
		t.Fatalf("could not parse connection id from %q", rest[:min(len(rest), 40)])
	}
	if status, body := httpPostFormWithClient(t, clientA, baseA+"/connections/set-narrator", url.Values{"connection_id": {connID}}); status != http.StatusOK {
		t.Fatalf("set-narrator = (%d, %s)", status, body)
	}

	if status, body := httpPostFormWithClient(t, clientA, baseA+"/action", url.Values{"command": {"step into the foyer"}}); status != http.StatusOK {
		t.Fatalf("POST /action 1 = (%d, %s)", status, body)
	}
	waitHTTPIdleWithClient(t, clientA, baseA, sigA)

	if status, body := httpPostFormWithClient(t, clientA, baseA+"/games", url.Values{
		"world_key": {"death_flag"}, "persona_key": {"leon_blackwood"}, "display_name": {"Second Story"},
		"narrator_mode": {"novel"}, "narrative_perspective": {"third"}, "narrative_tense": {"past"},
		"system_preset_id": {"system_default"}, "quantifier_preset_id": {"quantifier_default"},
		"objective_check_preset_id": {"objective_check_default"},
		"impersonate_preset_id":     {"impersonate_default"}, "options_preset_id": {"options_default"},
	}); status != http.StatusOK {
		t.Fatalf("POST /games = (%d, %s)", status, body)
	}

	if status, body := httpPostFormWithClient(t, clientA, baseA+"/games/1/switch", url.Values{}); status != http.StatusOK {
		t.Fatalf("POST /games/1/switch = (%d, %s)", status, body)
	}

	save := fetchFullBrowserStorage(t, clientA, baseA)
	if len(save.games) != 2 {
		t.Fatalf("expected 2 saved games in snapshot, got %d", len(save.games))
	}

	if status, body := httpPostFormWithClient(t, clientA, baseA+"/action", url.Values{"command": {"inspect the chandelier"}}); status != http.StatusOK {
		t.Fatalf("POST /action compare A = (%d, %s)", status, body)
	}
	waitHTTPIdleWithClient(t, clientA, baseA, sigA)

	llmMu.Lock()
	wantCallCount := len(*llmCalls)
	wantReq := (*llmCalls)[wantCallCount-1]
	llmMu.Unlock()

	sigB := newStepSignal()
	cfgB := bootstrap.Config{
		Addr:        "127.0.0.1:0",
		StorageMode: bootstrap.StorageBrowser,
		DataDirs:    []string{dataDir},
		Persona:     "leon_blackwood",
		Observer:    sigB,
	}
	baseB := "http://" + servingAddr.FindStringSubmatch(startEngine(t, cfgB))[1]
	clientB := newBrowserTestClient(t)

	status, body := postRestoreMultipart(t, clientB, baseB, strconv.FormatUint(save.manifest.Generation, 10), save.state, save.games, save.images)
	if status != http.StatusOK {
		t.Fatalf("POST /browser-storage/restore = %d: %s", status, body)
	}
	var restoreResp struct {
		Server     string `json:"server"`
		Revision   uint32 `json:"revision"`
		Generation uint64 `json:"generation"`
	}
	if err := json.Unmarshal(body, &restoreResp); err != nil {
		t.Fatalf("decode restore response: %v", err)
	}
	if restoreResp.Generation != save.manifest.Generation {
		t.Fatalf("restored generation = %d, want %d", restoreResp.Generation, save.manifest.Generation)
	}

	mB, _ := getManifestWithClient(t, clientB, baseB)
	if mB.Fresh || mB.Generation != save.manifest.Generation {
		t.Fatalf("post-restore manifest = %+v, want fresh=false gen=%d", mB, save.manifest.Generation)
	}

	if status, body := httpPostFormWithClient(t, clientB, baseB+"/action", url.Values{"command": {"inspect the chandelier"}}); status != http.StatusOK {
		t.Fatalf("POST /action compare B = (%d, %s)", status, body)
	}
	waitHTTPIdleWithClient(t, clientB, baseB, sigB)

	llmMu.Lock()
	if len(*llmCalls) != wantCallCount+1 {
		llmMu.Unlock()
		t.Fatalf("expected 1 new LLM call on restored server, got %d total", len(*llmCalls))
	}
	gotReq := (*llmCalls)[len(*llmCalls)-1]
	llmMu.Unlock()

	if gotReq.auth != "Bearer "+secretKey {
		t.Fatalf("restored call Authorization = %q, want %q", gotReq.auth, "Bearer "+secretKey)
	}
	if !bytes.Equal(gotReq.body, wantReq.body) {
		t.Fatalf("next-Action prompt mismatch after restore:\ngot:  %s\nwant: %s", gotReq.body, wantReq.body)
	}

	screenB := httpGetWithClient(t, clientB, baseB+"/screen?parts=settings,games,story-log")
	editFormB := httpGetWithClient(t, clientB, baseB+"/fragment/connections/"+connID+"/edit")
	_, _, exportZipB := getBytesWithClient(t, clientB, baseB+"/games/1/export")
	for name, content := range map[string]string{
		"screen":    screenB,
		"edit-form": editFormB,
		"export":    string(exportZipB),
	} {
		if strings.Contains(content, secretKey) {
			t.Fatalf("%s leaked API key after restore", name)
		}
	}
	if !strings.Contains(editFormB, `id="conn_api_key_status"`) {
		t.Fatalf("restored connection edit form does not show stored API key status")
	}
}

// [docs/specs/visitor_storage.md] SCENARIO: 3
func TestBrowserStorageStaleGenerationReturns409AndKeepsEngineIntact(t *testing.T) {
	t.Parallel()
	sig := newStepSignal()
	cfg := bootstrap.Config{
		Addr:        "127.0.0.1:0",
		StorageMode: bootstrap.StorageBrowser,
		DataDirs:    []string{mockData(t)},
		Persona:     "leon_blackwood",
		Observer:    sig,
	}
	base := "http://" + servingAddr.FindStringSubmatch(startEngine(t, cfg))[1]
	c := newBrowserTestClient(t)

	if status, _ := httpPostFormWithClient(t, c, base+"/action", url.Values{"command": {"step one"}}); status != http.StatusOK {
		t.Fatalf("action 1 = %d", status)
	}
	waitHTTPIdleWithClient(t, c, base, sig)
	olderSave := fetchFullBrowserStorage(t, c, base)

	if status, _ := httpPostFormWithClient(t, c, base+"/action", url.Values{"command": {"step two"}}); status != http.StatusOK {
		t.Fatalf("action 2 = %d", status)
	}
	waitHTTPIdleWithClient(t, c, base, sig)
	newerManifest, _ := getManifestWithClient(t, c, base)
	if newerManifest.Generation <= olderSave.manifest.Generation {
		t.Fatalf("newer gen %d <= older gen %d", newerManifest.Generation, olderSave.manifest.Generation)
	}

	code, body := postRestoreMultipart(t, c, base, strconv.FormatUint(olderSave.manifest.Generation, 10), olderSave.state, olderSave.games, olderSave.images)
	if code != http.StatusConflict {
		t.Fatalf("stale restore status = %d, want 409: %s", code, body)
	}
	var conflict struct {
		Server     string `json:"server"`
		Revision   uint32 `json:"revision"`
		Generation uint64 `json:"generation"`
	}
	if err := json.Unmarshal(body, &conflict); err != nil {
		t.Fatalf("decode 409 body: %v", err)
	}
	if conflict.Generation != newerManifest.Generation || conflict.Server != newerManifest.Server {
		t.Fatalf("409 response = %+v, want server=%s gen=%d", conflict, newerManifest.Server, newerManifest.Generation)
	}

	curSave := fetchFullBrowserStorage(t, c, base)
	codeEq, _ := postRestoreMultipart(t, c, base, strconv.FormatUint(curSave.manifest.Generation, 10), curSave.state, curSave.games, curSave.images)
	if codeEq != http.StatusConflict {
		t.Fatalf("equal generation restore status = %d, want 409", codeEq)
	}

	storyHTML := httpGetWithClient(t, c, base+"/screen?parts=story-log")
	if !strings.Contains(storyHTML, "step two") {
		t.Fatalf("newer story lost after refused stale restore")
	}
}

// [docs/specs/visitor_storage.md] SCENARIO: 4
func TestBrowserStorageRejectsUnsupportedVersionsAndTamperedParts(t *testing.T) {
	t.Parallel()
	sig := newStepSignal()
	cfg := bootstrap.Config{
		Addr:        "127.0.0.1:0",
		StorageMode: bootstrap.StorageBrowser,
		DataDirs:    []string{mockData(t)},
		Persona:     "leon_blackwood",
		Observer:    sig,
	}
	base := "http://" + servingAddr.FindStringSubmatch(startEngine(t, cfg))[1]
	c := newBrowserTestClient(t)

	if status, _ := httpPostFormWithClient(t, c, base+"/action", url.Values{"command": {"unique marker line"}}); status != http.StatusOK {
		t.Fatalf("action = %d", status)
	}
	waitHTTPIdleWithClient(t, c, base, sig)

	pngBytes := testimages.PNG("browser-storage-tamper-portrait")
	var mp bytes.Buffer
	mw := multipart.NewWriter(&mp)
	for k, v := range map[string]string{"id": "tamper_ally", "name": "Tamper Ally", "description": "Ally."} {
		_ = mw.WriteField(k, v)
	}
	fw, _ := mw.CreateFormFile("headshot_upload", "ally.png")
	_, _ = fw.Write(pngBytes)
	_ = mw.Close()
	upReq, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, base+"/worlds/death_flag/characters", &mp)
	upReq.Header.Set("Content-Type", mw.FormDataContentType())
	upRes, err := c.Do(upReq)
	if err != nil || upRes.StatusCode != http.StatusOK {
		t.Fatalf("POST character upload err=%v status=%v", err, upRes)
	}
	_ = upRes.Body.Close()

	save := fetchFullBrowserStorage(t, c, base)
	nextGen := strconv.FormatUint(save.manifest.Generation+1, 10)

	var stateMap map[string]any
	_ = json.Unmarshal(save.state, &stateMap)
	stateMap["schema_version"] = 99
	futureState, _ := json.Marshal(stateMap)
	if code, body := postRestoreMultipart(t, c, base, nextGen, futureState, save.games, save.images); code != http.StatusBadRequest {
		t.Fatalf("future state schema = %d (%s), want 400", code, body)
	}

	_ = json.Unmarshal(save.state, &stateMap)
	stateMap["tampered"] = true
	tamperedState, _ := json.Marshal(stateMap)
	if code, body := postRestoreMultipart(t, c, base, nextGen, tamperedState, save.games, save.images); code != http.StatusBadRequest {
		t.Fatalf("tampered state = %d (%s), want 400", code, body)
	}

	badGames := map[string][]byte{"1": []byte("{corrupt")}
	if code, body := postRestoreMultipart(t, c, base, nextGen, save.state, badGames, save.images); code != http.StatusBadRequest {
		t.Fatalf("tampered game = %d (%s), want 400", code, body)
	}

	imgHash := sha256Hex(pngBytes)
	badImages := map[string][]byte{imgHash: append([]byte(nil), save.images[imgHash]...)}
	badImages[imgHash][len(badImages[imgHash])-1] ^= 0xff
	if code, body := postRestoreMultipart(t, c, base, nextGen, save.state, save.games, badImages); code != http.StatusBadRequest {
		t.Fatalf("tampered image = %d (%s), want 400", code, body)
	}

	_ = json.Unmarshal(save.state, &stateMap)
	stateMap["worlds"] = []map[string]any{{
		"meta": map[string]any{"key": "../bad", "name": ""},
		"map":  map[string]any{"id": "overworld", "name": "Overworld", "regions": []any{}},
		"lorebook": map[string]any{
			"character_modes": []any{},
			"entries":         []any{},
		},
	}}
	badWorldState, _ := json.Marshal(stateMap)
	if code, body := postRestoreMultipart(t, c, base, nextGen, badWorldState, save.games, save.images); code != http.StatusBadRequest {
		t.Fatalf("invalid world = %d (%s), want 400", code, body)
	}

	var gameMap map[string]any
	_ = json.Unmarshal(save.games["1"], &gameMap)
	settingsMap, ok := gameMap["settings"].(map[string]any)
	if !ok {
		t.Fatalf("game settings is %T, want map[string]any", gameMap["settings"])
	}
	presetsMap, ok := settingsMap["presets"].(map[string]any)
	if !ok {
		t.Fatalf("game settings.presets is %T, want map[string]any", settingsMap["presets"])
	}
	presetsMap["system"] = "no_such_preset"
	badPresetGame, _ := json.Marshal(gameMap)
	if code, body := postRestoreMultipart(t, c, base, nextGen, save.state, map[string][]byte{"1": badPresetGame}, save.images); code != http.StatusBadRequest {
		t.Fatalf("invalid preset = %d (%s), want 400", code, body)
	}

	_ = json.Unmarshal(save.games["1"], &gameMap)
	gameMap["memories"] = []map[string]any{{
		"id":                 1,
		"owning_message_id":  1,
		"owning_swipe_index": 0,
		"first_message_id":   9999,
		"last_message_id":    1,
		"story_time":         "Now",
		"place":              "Hall",
		"took_part":          []string{},
		"others":             []string{},
		"what_happened":      "Nothing",
		"position":           0,
	}}
	badMemGame, _ := json.Marshal(gameMap)
	if code, body := postRestoreMultipart(t, c, base, nextGen, save.state, map[string][]byte{"1": badMemGame}, save.images); code != http.StatusBadRequest {
		t.Fatalf("dangling memory first_message_id = %d (%s), want 400", code, body)
	}

	_ = json.Unmarshal(save.games["1"], &gameMap)
	gameMap["history_cuts"] = []map[string]any{{
		"id":                    1,
		"owning_message_id":     1,
		"owning_swipe_index":    0,
		"first_left_message_id": 9999,
		"last_left_message_id":  9999,
		"created_at":            "2026-12-01T10:00:00Z",
	}}
	badCutGame, _ := json.Marshal(gameMap)
	if code, body := postRestoreMultipart(t, c, base, nextGen, save.state, map[string][]byte{"1": badCutGame}, save.images); code != http.StatusBadRequest {
		t.Fatalf("dangling history cut first_left_message_id = %d (%s), want 400", code, body)
	}

	storyHTML := httpGetWithClient(t, c, base+"/screen?parts=story-log")
	if !strings.Contains(storyHTML, "unique marker line") {
		t.Fatalf("existing story damaged after invalid restore")
	}
}

// [docs/specs/visitor_storage.md] SCENARIO: 5
func TestBrowserStorageOversizedRestoreReturns413(t *testing.T) {
	t.Parallel()
	sig := newStepSignal()
	cfg := bootstrap.Config{
		Addr:            "127.0.0.1:0",
		StorageMode:     bootstrap.StorageBrowser,
		DataDirs:        []string{mockData(t)},
		Persona:         "leon_blackwood",
		VisitorMaxBytes: 128 * 1024,
		Observer:        sig,
	}
	base := "http://" + servingAddr.FindStringSubmatch(startEngine(t, cfg))[1]
	c := newBrowserTestClient(t)

	if status, _ := httpPostFormWithClient(t, c, base+"/action", url.Values{"command": {"keep safe"}}); status != http.StatusOK {
		t.Fatalf("action = %d", status)
	}
	waitHTTPIdleWithClient(t, c, base, sig)
	save := fetchFullBrowserStorage(t, c, base)
	nextGen := strconv.FormatUint(save.manifest.Generation+1, 10)

	oversizedState := bytes.Repeat([]byte("a"), 512*1024)
	if code, body := postRestoreMultipart(t, c, base, nextGen, oversizedState, save.games, save.images); code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized multipart = %d (%s), want 413", code, body)
	}

	bigPNG := append([]byte("\x89PNG\r\n\x1a\n"), bytes.Repeat([]byte("p"), 160*1024)...)
	bigImgHash := sha256Hex(bigPNG)
	bigImgEnc, err := datafiles.EncodeBrowserStorageImage(world.Image{
		Hash:     bigImgHash,
		MIMEType: world.ImagePNG,
		Data:     bigPNG,
	})
	if err != nil {
		t.Fatalf("EncodeBrowserStorageImage: %v", err)
	}
	decState, err := datafiles.DecodeBrowserStorageState(save.state, 0)
	if err != nil {
		t.Fatalf("DecodeBrowserStorageState: %v", err)
	}
	decState.ImageHashes = append(decState.ImageHashes, bigImgHash)
	encBigState, err := datafiles.EncodeBrowserStorageState(decState)
	if err != nil {
		t.Fatalf("EncodeBrowserStorageState: %v", err)
	}
	bigImages := map[string][]byte{bigImgHash: bigImgEnc}
	for k, v := range save.images {
		bigImages[k] = v
	}
	if code, body := postRestoreMultipart(t, c, base, nextGen, encBigState.Data, save.games, bigImages); code != http.StatusRequestEntityTooLarge {
		t.Fatalf("valid restore over MaxBytes = %d (%s), want 413", code, body)
	}

	storyHTML := httpGetWithClient(t, c, base+"/screen?parts=story-log")
	if !strings.Contains(storyHTML, "keep safe") {
		t.Fatalf("existing story damaged after 413 restore")
	}
}

// [docs/specs/visitor_storage.md] SCENARIO: 6
func TestBrowserStorageForgetWipesServerEngineAndClearsCookie(t *testing.T) {
	t.Parallel()
	cfg := bootstrap.Config{
		Addr:        "127.0.0.1:0",
		StorageMode: bootstrap.StorageBrowser,
		DataDirs:    []string{mockData(t)},
		Persona:     "leon_blackwood",
	}
	app, err := bootstrap.Build(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })

	noCookieRec := httptest.NewRecorder()
	app.Handler.ServeHTTP(noCookieRec, httptest.NewRequest(http.MethodPost, "/browser-storage/forget", nil))
	if noCookieRec.Code != http.StatusOK || !strings.Contains(noCookieRec.Body.String(), `"ok":true`) {
		t.Fatalf("forget no cookie = (%d, %q)", noCookieRec.Code, noCookieRec.Body.String())
	}
	if got := bootstrap.ActiveVisitors(app); got != 0 {
		t.Fatalf("ActiveVisitors after forget with no cookie = %d, want 0", got)
	}
	var noCookieCleared *http.Cookie
	for _, c := range noCookieRec.Result().Cookies() {
		if c.Name == visitors.VisitorCookieName {
			noCookieCleared = c
		}
	}
	if noCookieCleared == nil || noCookieCleared.MaxAge != -1 {
		t.Fatalf("expected cleared cookie for no-cookie forget, got %+v", noCookieCleared)
	}

	unknownReq := httptest.NewRequest(http.MethodPost, "/browser-storage/forget", nil)
	unknownReq.AddCookie(&http.Cookie{Name: visitors.VisitorCookieName, Value: "unknown-visitor-token"})
	unknownRec := httptest.NewRecorder()
	app.Handler.ServeHTTP(unknownRec, unknownReq)
	if unknownRec.Code != http.StatusOK || !strings.Contains(unknownRec.Body.String(), `"ok":true`) {
		t.Fatalf("forget unknown cookie = (%d, %q)", unknownRec.Code, unknownRec.Body.String())
	}
	if got := bootstrap.ActiveVisitors(app); got != 0 {
		t.Fatalf("ActiveVisitors after forget with unknown cookie = %d, want 0", got)
	}
	var unknownCleared *http.Cookie
	for _, c := range unknownRec.Result().Cookies() {
		if c.Name == visitors.VisitorCookieName {
			unknownCleared = c
		}
	}
	if unknownCleared == nil || unknownCleared.MaxAge != -1 {
		t.Fatalf("expected cleared cookie for unknown-cookie forget, got %+v", unknownCleared)
	}

	initRec := httptest.NewRecorder()
	app.Handler.ServeHTTP(initRec, httptest.NewRequest(http.MethodGet, "/", nil))
	if initRec.Code != http.StatusOK {
		t.Fatalf("GET / = %d", initRec.Code)
	}
	var visitorCookie *http.Cookie
	for _, c := range initRec.Result().Cookies() {
		if c.Name == visitors.VisitorCookieName {
			visitorCookie = c
		}
	}
	if visitorCookie == nil {
		t.Fatal("missing visitor cookie")
	}
	srvBefore := jsonChangesServer(t, app.Handler, visitorCookie)

	forgetReq := httptest.NewRequest(http.MethodPost, "/browser-storage/forget", nil)
	forgetReq.AddCookie(visitorCookie)
	forgetRec := httptest.NewRecorder()
	app.Handler.ServeHTTP(forgetRec, forgetReq)
	if forgetRec.Code != http.StatusOK || forgetRec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("forget = (%d, cache=%q)", forgetRec.Code, forgetRec.Header().Get("Cache-Control"))
	}
	var cleared *http.Cookie
	for _, c := range forgetRec.Result().Cookies() {
		if c.Name == visitors.VisitorCookieName {
			cleared = c
		}
	}
	if cleared == nil || cleared.MaxAge != -1 {
		t.Fatalf("expected cleared visitor cookie with MaxAge=-1, got %+v", cleared)
	}

	srvAfter := jsonChangesServer(t, app.Handler, visitorCookie)
	if srvAfter == srvBefore {
		t.Fatalf("server ID did not change after forget: %q", srvAfter)
	}
}

func jsonChangesServer(t *testing.T, h http.Handler, cookie *http.Cookie) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/changes", nil)
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /changes = %d: %s", rec.Code, rec.Body)
	}
	var resp struct {
		Server string `json:"server"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	return resp.Server
}

// [docs/specs/visitor_storage.md] SCENARIO: 7
func TestSQLiteHidesBrowserStorageRoutesAndBrowserModeExposesFlagsAndUI(t *testing.T) {
	t.Parallel()
	dataDir := mockData(t)

	sqlCfg := config(t)
	sqlCfg.DataDirs = []string{dataDir}
	sqlApp, err := bootstrap.Build(context.Background(), sqlCfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlApp.Close() })

	for _, tc := range []struct{ method, path string }{
		{http.MethodGet, "/browser-storage/manifest"},
		{http.MethodPost, "/browser-storage/restore"},
		{http.MethodPost, "/browser-storage/forget"},
	} {
		rec := httptest.NewRecorder()
		sqlApp.Handler.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("SQLite %s %s = %d, want 404", tc.method, tc.path, rec.Code)
		}
	}

	sqlChanges := httptest.NewRecorder()
	sqlApp.Handler.ServeHTTP(sqlChanges, httptest.NewRequest(http.MethodGet, "/changes", nil))
	if strings.Contains(sqlChanges.Body.String(), "browser_storage") {
		t.Fatalf("SQLite /changes unexpectedly included browser_storage: %s", sqlChanges.Body.String())
	}

	sqlSettings := httptest.NewRecorder()
	sqlApp.Handler.ServeHTTP(sqlSettings, httptest.NewRequest(http.MethodGet, "/screen?parts=settings", nil))
	if strings.Contains(sqlSettings.Body.String(), "subtab-browser-storage") || strings.Contains(sqlSettings.Body.String(), "forget-everything-open") {
		t.Fatalf("SQLite settings unexpectedly included Browser Storage subtab")
	}

	sqlConnForm := httptest.NewRecorder()
	sqlApp.Handler.ServeHTTP(sqlConnForm, httptest.NewRequest(http.MethodGet, "/fragment/connections/new", nil))
	if strings.Contains(sqlConnForm.Body.String(), "conn_browser_key_note") {
		t.Fatalf("SQLite connection form unexpectedly included browser key note")
	}

	brCfg := bootstrap.Config{
		Addr:        "127.0.0.1:0",
		StorageMode: bootstrap.StorageBrowser,
		DataDirs:    []string{dataDir},
		Persona:     "leon_blackwood",
	}
	brApp, err := bootstrap.Build(context.Background(), brCfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = brApp.Close() })

	brChanges := httptest.NewRecorder()
	brApp.Handler.ServeHTTP(brChanges, httptest.NewRequest(http.MethodGet, "/changes", nil))
	if !strings.Contains(brChanges.Body.String(), `"browser_storage":true`) {
		t.Fatalf("Browser /changes missing browser_storage: %s", brChanges.Body.String())
	}

	brSettings := httptest.NewRecorder()
	brApp.Handler.ServeHTTP(brSettings, httptest.NewRequest(http.MethodGet, "/screen?parts=settings", nil))
	for _, want := range []string{
		`id="subtab-browser-storage"`,
		`id="settings-browser-storage"`,
		`id="browser-storage-status"`,
		`id="forget-everything-open"`,
		`id="forget-everything-dialog-template"`,
		`id="forget-everything-confirm"`,
		`Game file`,
	} {
		if !strings.Contains(brSettings.Body.String(), want) {
			t.Fatalf("Browser settings missing %q", want)
		}
	}

	brConnForm := httptest.NewRecorder()
	brApp.Handler.ServeHTTP(brConnForm, httptest.NewRequest(http.MethodGet, "/fragment/connections/new", nil))
	if !strings.Contains(brConnForm.Body.String(), `id="conn_browser_key_note"`) ||
		!strings.Contains(brConnForm.Body.String(), `API keys you enter are saved in this browser; do not save keys on a shared computer.`) {
		t.Fatalf("Browser connection form missing key note: %s", brConnForm.Body.String())
	}
}
