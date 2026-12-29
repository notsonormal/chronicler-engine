package scenarios_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

// characterNamed renames Ann, who stands in the opening Room.
func characterNamed(name string) func(*ports.Shipped) {
	return func(s *ports.Shipped) {
		w := &s.Worlds[0]
		w.Characters[0].Name = name
	}
}

// [docs/specs/visual_sidebar.md] SCENARIO: 1
func TestEachCharacterPortraitShowsTheCharactersName(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	body := a.Screen("visual-sidebar")
	if n := strings.Count(body, `class="image-container character-portrait"`); n != 1 {
		t.Fatalf("%d portraits, want one (Ann is present)\n%s", n, body)
	}
	if !strings.Contains(body, `<div class="image-label" aria-hidden="true" title="Ann">Ann</div>`) {
		t.Fatal(body)
	}
}

// [docs/specs/visual_sidebar.md] SCENARIO: 1
func TestThePortraitsKeepTheOrderOfTheWorldWhateverTheQuantifierNamesFirst(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		w := &s.Worlds[0]
		zoe := w.Characters[0].Clone()
		zoe.ID, zoe.Name = "zoe", "Zoe"
		w.Characters = append(w.Characters, zoe)
	}))
	a.Model.Queue("quantifier", mock.Reply{Text: `{"characters_present": ["zoe", "ann"]}`})
	a.Act("I wave.")
	a.Done()
	body := a.Screen("visual-sidebar")
	ann, zoe := strings.Index(body, `title="Ann"`), strings.Index(body, `title="Zoe"`)
	if ann < 0 || zoe < ann {
		t.Fatalf("want Ann before Zoe\n%s", body)
	}
}

// [docs/specs/visual_sidebar.md] SCENARIO: 2
func TestACharacterNameWithHTMLCharactersIsEscaped(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(characterNamed("Ben & Jerry <Script>")))
	body := a.Screen("visual-sidebar")
	if !strings.Contains(body, "Ben &amp; Jerry &lt;Script&gt;") || strings.Contains(body, "<Script>") {
		t.Fatal(body)
	}
}

// [docs/specs/visual_sidebar.md] SCENARIO: 3
func TestTheDataImageRouteServesImageBytes(t *testing.T) {
	t.Parallel()
	extraDataDir := t.TempDir()
	extraImages := filepath.Join(extraDataDir, "images")
	if err := os.MkdirAll(extraImages, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(extraImages, "test_room.jpg"), []byte("JPEG"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(extraImages, "a.png"), []byte("SECOND"), 0o644); err != nil {
		t.Fatal(err)
	}

	a := harness.New(t, harness.WithDataDir(extraDataDir))
	rec := a.Get("/data/images/a.png")
	if rec.Code != 200 || rec.Body.String() != "PNG" {
		t.Fatalf("/data/images/a.png: %d %q (first folder should win)", rec.Code, rec.Body)
	}
	rec = a.Get("/data/images/test_room.jpg")
	if rec.Code != 200 || rec.Body.String() != "JPEG" {
		t.Fatalf("/data/images/test_room.jpg: %d %q", rec.Code, rec.Body)
	}
}

// [docs/specs/visual_sidebar.md] SCENARIO: 4
func TestTheDataImageRouteRejectsPathTraversal(t *testing.T) {
	t.Parallel()
	extraDataDir := t.TempDir()
	extraImages := filepath.Join(extraDataDir, "images")
	if err := os.MkdirAll(extraImages, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(extraImages, "test_room.jpg"), []byte("JPEG"), 0o644); err != nil {
		t.Fatal(err)
	}

	a := harness.New(t, harness.WithDataDir(extraDataDir))
	outside := filepath.Join(t.TempDir(), "secret.png")
	if err := os.WriteFile(outside, []byte("SECRET"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(a.DataDirs[0], "images", "escape.png")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(extraImages, "escape.jpg")); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		"/data/images/escape.png", "/data/images/escape.jpg",
		"/data/images/../a.png", "/data/images/%2e%2e/images/a.png", "/data/images/..%2fa.png",
		"//data/images/a.png", "/data//images/a.png", "/data/images//a.png", `/data/images/..\a.png`, `/data/images/%5c..%5ca.png`,
		"/data/images/../test_room.jpg", "/data/images/%2e%2e/images/test_room.jpg", "/data/images/..%2ftest_room.jpg",
		"//data/images/test_room.jpg", "/data//images/test_room.jpg", "/data/images//test_room.jpg", `/data/images/..\test_room.jpg`, `/data/images/%5c..%5ctest_room.jpg`,
	} {
		if rec := a.Get(path); rec.Code == 200 || rec.Code >= 500 {
			t.Errorf("%s answered %d, want 4xx or a redirect", path, rec.Code)
		}
	}
}

// [docs/specs/visual_sidebar.md] SCENARIO: 5
func TestTheSidebarShowsTheRoomImageOrThePlaceholder(t *testing.T) {
	t.Parallel()
	withImage := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds[0].Map.Regions[0].Rooms[0].ImagePath = "data/images/roof.png"
	}))
	body := withImage.Screen("visual-sidebar")
	if !strings.Contains(body, `location-image"><img src="data/images/roof.png" alt="Roof"`) || strings.Contains(body, `class="placeholder"`) {
		t.Fatal(body)
	}
	without := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		w := &s.Worlds[0]
		w.DefaultRoomImage = ""
		w.Map.Regions[0].Rooms[0].ImagePath = ""
	}))
	body = without.Screen("visual-sidebar")
	if !strings.Contains(body, `class="placeholder"`) || strings.Contains(body, "location-image") {
		t.Fatal(body)
	}
}
