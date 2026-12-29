package bootstrap_test

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/bootstrap"
)

var (
	servingAddr = regexp.MustCompile(`msg=serving addr=(\S+)`)
	controlAddr = regexp.MustCompile(`msg="mock control" addr=(\S+)`)
)

// runEngine runs the engine until the test ends and gives the log up to the point where it
// listens. The engine's own address is open to the network, so a test can tell that the
// control listener does not take it over.
func runEngine(t *testing.T, mockScript string) string {
	t.Helper()
	cfg := config(t)
	cfg.Addr = "0.0.0.0:0"
	cfg.DataDirs = []string{mockData(t)}
	if mockScript != "" {
		cfg.MockScript = filepath.Join(t.TempDir(), "script.json")
		if err := os.WriteFile(cfg.MockScript, []byte(mockScript), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return startEngine(t, cfg)
}

// startEngine runs the engine until the test ends, and returns its log up to the line that says it
// listens.
func startEngine(t *testing.T, cfg bootstrap.Config) string {
	t.Helper()
	sig := &serveSignal{serving: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- bootstrap.Run(ctx, cfg, slog.New(slog.NewTextHandler(sig, nil))) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("Run: %v", err)
		}
	})
	limit, release := context.WithTimeout(ctx, 20*time.Second)
	defer release()
	select {
	case <-sig.serving:
	case err := <-done:
		done <- err
		t.Fatalf("the engine stopped before it listened: %v", err)
	case <-limit.Done():
		t.Fatal("the engine did not listen in time")
	}
	return sig.logged()
}

// request returns the status and the body of one request.
func request(t *testing.T, method, target string, form url.Values) (int, string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, target, strings.NewReader(form.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	res, err := http.DefaultClient.Do(req)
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

func TestNoControlListenerStartsWithoutAMockScript(t *testing.T) {
	t.Parallel()
	log := runEngine(t, "")
	if !servingAddr.MatchString(log) {
		t.Fatalf("the engine did not say where it listens:\n%s", log)
	}
	if strings.Contains(log, "mock control") {
		t.Fatalf("a launch without a mock script opened the test control:\n%s", log)
	}
}

func TestAMockScriptOpensALoopbackControlThatTheEngineServerDoesNotServe(t *testing.T) {
	t.Parallel()
	log := runEngine(t, `{}`)
	control, serving := controlAddr.FindStringSubmatch(log), servingAddr.FindStringSubmatch(log)
	if control == nil || serving == nil {
		t.Fatalf("no address in the log:\n%s", log)
	}
	host, _, err := net.SplitHostPort(control[1])
	if err != nil || !net.ParseIP(host).IsLoopback() {
		t.Fatalf("the control listens on %q: %v", control[1], err)
	}
	_, port, err := net.SplitHostPort(serving[1])
	if err != nil {
		t.Fatal(err)
	}
	engine := "http://127.0.0.1:" + port
	// The engine's mux answers 405 for a POST that no route takes.
	const path = "/release?kind=narration"
	if status, _ := request(t, "POST", engine+path, nil); status != http.StatusNotFound && status != http.StatusMethodNotAllowed {
		t.Errorf("the engine's server answers %s with %d", path, status)
	}
}

func TestTheControlReleasesAHeldReply(t *testing.T) {
	t.Parallel()
	log := runEngine(t, `{"narration":[{"text":"The held words.","hold":true}]}`)
	control := "http://" + controlAddr.FindStringSubmatch(log)[1]
	_, port, err := net.SplitHostPort(servingAddr.FindStringSubmatch(log)[1])
	if err != nil {
		t.Fatal(err)
	}
	engine := "http://127.0.0.1:" + port
	if status, body := request(t, "POST", engine+"/action", url.Values{"command": {"wait"}}); status >= 300 {
		t.Fatalf("send: %d %s", status, body)
	}
	busy := func() bool {
		_, body := request(t, "GET", engine+"/debug/is_busy", nil)
		return strings.TrimSpace(body) == "true"
	}
	if !busy() {
		t.Fatal("the Game is not busy while the reply is held")
	}
	if status, body := request(t, "POST", control+"/release?kind=narration", nil); status != http.StatusNoContent {
		t.Fatalf("release: %d %s", status, body)
	}
	limit, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	for busy() {
		if limit.Err() != nil {
			t.Fatal("the Job did not end after the release")
		}
	}
	if _, body := request(t, "GET", engine+"/screen?parts=story-log", nil); !strings.Contains(body, "The held words.") {
		t.Fatalf("the released reply is not in the story: %.2000s", body)
	}
}

func TestAReleaseWithNoKindIsRefused(t *testing.T) {
	t.Parallel()
	log := runEngine(t, `{}`)
	control := "http://" + controlAddr.FindStringSubmatch(log)[1]
	if status, _ := request(t, "POST", control+"/release", nil); status != http.StatusBadRequest {
		t.Errorf("a release with no kind: %d", status)
	}
}
