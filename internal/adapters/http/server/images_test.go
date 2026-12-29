package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
)

func TestServeImageFileSetsNoSniffAndSupportsRangeAndIfModifiedSince(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	payload := []byte("0123456789abcdef")
	path := filepath.Join(dir, "sample.png")
	if err := os.WriteFile(path, payload, 0o644); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	h := http.StripPrefix("/", imageRoots([]string{dir}, datafiles.ResolveStaticImage))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/sample.png", nil)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK ||
		rec.Header().Get("Content-Type") != "image/png" ||
		rec.Header().Get("X-Content-Type-Options") != "nosniff" ||
		rec.Body.String() != string(payload) {
		t.Fatalf("GET = %d headers=%v body=%q", rec.Code, rec.Header(), rec.Body.String())
	}

	rangeRec := httptest.NewRecorder()
	rangeReq := httptest.NewRequest(http.MethodGet, "/sample.png", nil)
	rangeReq.Header.Set("Range", "bytes=4-7")
	h.ServeHTTP(rangeRec, rangeReq)
	if rangeRec.Code != http.StatusPartialContent ||
		rangeRec.Header().Get("X-Content-Type-Options") != "nosniff" ||
		rangeRec.Body.String() != "4567" {
		t.Fatalf("Range GET = %d headers=%v body=%q", rangeRec.Code, rangeRec.Header(), rangeRec.Body.String())
	}

	imsRec := httptest.NewRecorder()
	imsReq := httptest.NewRequest(http.MethodGet, "/sample.png", nil)
	imsReq.Header.Set("If-Modified-Since", info.ModTime().UTC().Add(time.Minute).Format(http.TimeFormat))
	h.ServeHTTP(imsRec, imsReq)
	if imsRec.Code != http.StatusNotModified {
		t.Fatalf("If-Modified-Since GET = %d, want 304", imsRec.Code)
	}
}

func TestCollectImagesUnderSkipsSymlinksAndCycles(t *testing.T) {
	t.Parallel()
	outside := t.TempDir()
	outsideImg := filepath.Join(outside, "secret.png")
	if err := os.WriteFile(outsideImg, []byte("PNG"), 0o644); err != nil {
		t.Fatal(err)
	}

	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "top.png"), []byte("PNG"), 0o644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(root, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "nested.webp"), []byte("WEBP"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Symlinked file escaping root and symlinked directory creating a cycle.
	if err := os.Symlink(outsideImg, filepath.Join(root, "escape.png")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(root, filepath.Join(sub, "loop")); err != nil {
		t.Fatal(err)
	}

	seen := map[string]bool{}
	var got []views.PickableImage
	collectImagesUnder(root, "data/images", seen, &got)

	if len(got) != 2 {
		t.Fatalf("collected %d images, want 2: %+v", len(got), got)
	}
	if !seen["data/images/top.png"] || !seen["data/images/sub/nested.webp"] || seen["data/images/escape.png"] {
		t.Fatalf("unexpected collected paths: %+v", seen)
	}
}
