package server_test

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

func TestShellAndAssetsAreServedWithNoCacheAndETag(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame())
	rec := a.Get("/")
	if rec.Code != 200 || rec.Body.String() != "<html>shell</html>" || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("%d %q %v", rec.Code, rec.Body, rec.Header())
	}
	js := a.Get("/assets/app.js")
	if js.Code != 200 || js.Header().Get("Cache-Control") != "no-cache" || js.Header().Get("ETag") == "" ||
		!strings.Contains(js.Header().Get("Content-Type"), "javascript") {
		t.Fatalf("%d %v", js.Code, js.Header())
	}
	if again := a.Get("/assets/app.js", "If-None-Match", js.Header().Get("ETag")); again.Code != 304 {
		t.Fatalf("revalidation: %d", again.Code)
	}
	if a.Get("/assets/missing.js").Code != 404 || a.Get("/assets/../secret").Code == 200 {
		t.Fatal("a missing or escaping path is not served")
	}
}

func TestOtherMethodsAreRefused(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	req := httptest.NewRequest("POST", "/screen?parts=header", nil)
	rec := a.Do(req)
	if rec.Code != 405 || rec.Header().Get("X-Revision") == "" {
		t.Fatalf("%d %v", rec.Code, rec.Header())
	}
}
