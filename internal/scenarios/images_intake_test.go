package scenarios_test

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/testimages"
)

func scenarioOrientedJPEG(t *testing.T, orientation uint16) []byte {
	t.Helper()
	src := image.NewNRGBA(image.Rect(0, 0, 60, 30))
	for y := range 30 {
		for x := range 60 {
			if x < 30 {
				src.SetNRGBA(x, y, color.NRGBA{R: 255, A: 255})
			} else {
				src.SetNRGBA(x, y, color.NRGBA{B: 255, A: 255})
			}
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, src, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	payload := append([]byte("Exif\x00\x00"), testimages.TIFFOrientation(orientation)...)
	payload = append(payload, []byte("GPS-SECRET")...)
	return testimages.AddJPEGSegment(buf.Bytes(), 0xE1, payload)
}

func scenarioDirtyPNG(base []byte) []byte {
	out := padPNGToSize(base, len(base)+128)
	return append(out, []byte("TRAILING-AFTER-PNG")...)
}

func scenarioLargeOpaquePNG(t *testing.T) []byte {
	t.Helper()
	large := image.NewPaletted(image.Rect(0, 0, 4000, 3000), color.Palette{color.RGBA{80, 120, 160, 255}})
	var buf bytes.Buffer
	if err := png.Encode(&buf, large); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func scenarioLargeTransparentPNG(t *testing.T) []byte {
	t.Helper()
	large := image.NewNRGBA(image.Rect(0, 0, 4000, 3000))
	for i := 3; i < len(large.Pix); i += 4 {
		large.Pix[i] = 128
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, large); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func scenarioAnimatedPNG(t *testing.T) []byte {
	t.Helper()
	return testimages.InsertPNGChunk(testimages.PNG("apng-base"), "IDAT", "acTL", []byte{0, 0, 0, 2, 0, 0, 0, 0})
}

func scenarioAnimatedWebP(t *testing.T) []byte {
	t.Helper()
	data, err := base64.StdEncoding.DecodeString("UklGRsQAAABXRUJQVlA4WAoAAAACAAAAAwAAAwAAQU5JTQYAAAAAAAAAAABBTk1GSgAAAAAAAAAAAAMAAAMAAGQAAAJWUDggMgAAADABAJ0BKgQABAABQCYloAADcAD+8ut///mwP/bz/wR6Af//0uD//pcH//S4P/SkAAAAQU5NRkYAAAAAAAAAAAADAAADAABkAAAAVlA4IC4AAAA0AQCdASoEAAQAAAAmJaAAA3AA/vtV4///S4P/+lwf/9Lg/9Lg//rV5Vesq6AA")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func scenarioStoredImage(t *testing.T, a *harness.App, path string) []byte {
	t.Helper()
	rec := a.Get(path)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s = %d %q", path, rec.Code, rec.Body)
	}
	return rec.Body.Bytes()
}

func scenarioUploadImage(t *testing.T, a *harness.App, id, filename string, data []byte) string {
	t.Helper()
	rec := postMultipart(t, a, "/worlds/test/characters", map[string]string{
		"id":   id,
		"name": "Image " + id,
	}, uploadPart{field: "headshot_upload", filename: filename, data: data})
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Fatalf("upload %s = %d %q", id, rec.Code, rec.Body)
	}
	got := requireChar(t, a, "test", ident.CharacterID(id))
	if !strings.HasPrefix(got.HeadshotImage, world.UploadedImagePrefix) {
		t.Fatalf("%s headshot = %q, want /images/<hash>", id, got.HeadshotImage)
	}
	return got.HeadshotImage
}

// [docs/specs/characters.md] SCENARIO: 20
func TestUploadedImagesAreCleanedTurnedAndShrunk(t *testing.T) {
	t.Parallel()
	w := seedWorld("test", "Test World", world.ModeNovel, world.PerspectiveThird)
	a := appWithSingleWorld(t, w)

	cleanBase := testimages.PNG("upload-cleaned")
	dirty := scenarioDirtyPNG(cleanBase)
	cleanPath := scenarioUploadImage(t, a, "clean_png", "dirty.png", dirty)
	storedClean := scenarioStoredImage(t, a, cleanPath)
	if !bytes.Equal(storedClean, cleanBase) {
		t.Fatalf("stored PNG differs from its clean base: got %d bytes, want %d", len(storedClean), len(cleanBase))
	}
	if bytes.Contains(storedClean, []byte("TRAILING-AFTER-PNG")) {
		t.Fatal("stored PNG still holds trailing bytes")
	}
	if rec := a.Get(cleanPath); rec.Header().Get("Content-Type") != world.ImagePNG {
		t.Fatalf("stored PNG Content-Type = %q", rec.Header().Get("Content-Type"))
	}

	againPath := scenarioUploadImage(t, a, "clean_again", "again.png", storedClean)
	if againPath != cleanPath {
		t.Fatalf("re-uploading a cleaned image stored a new hash: got %q, want %q", againPath, cleanPath)
	}

	turnedPath := scenarioUploadImage(t, a, "turn_jpeg", "turn.jpg", scenarioOrientedJPEG(t, 6))
	turned := scenarioStoredImage(t, a, turnedPath)
	config, format, err := image.DecodeConfig(bytes.NewReader(turned))
	if err != nil || format != "jpeg" {
		t.Fatalf("stored turned JPEG decode = (%q, %v)", format, err)
	}
	if config.Width != 30 || config.Height != 60 {
		t.Fatalf("turned JPEG size = %dx%d, want 30x60", config.Width, config.Height)
	}
	if bytes.Contains(turned, []byte("GPS-SECRET")) || bytes.Contains(turned, []byte("Exif\x00\x00")) {
		t.Fatal("turned JPEG still holds EXIF metadata")
	}

	transparentPath := scenarioUploadImage(t, a, "transparent_large", "large.png", scenarioLargeTransparentPNG(t))
	transparent := scenarioStoredImage(t, a, transparentPath)
	if ct := a.Get(transparentPath).Header().Get("Content-Type"); ct != world.ImagePNG {
		t.Fatalf("shrunk transparent PNG Content-Type = %q, want PNG", ct)
	}
	config, format, err = image.DecodeConfig(bytes.NewReader(transparent))
	if err != nil || format != "png" {
		t.Fatalf("stored transparent PNG decode = (%q, %v)", format, err)
	}
	if config.Width != 2048 || config.Height != 1536 {
		t.Fatalf("shrunk transparent PNG size = %dx%d, want 2048x1536", config.Width, config.Height)
	}
	decoded, err := png.Decode(bytes.NewReader(transparent))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, alpha := decoded.At(1024, 768).RGBA(); alpha == 0xFFFF {
		t.Fatal("shrunk transparent PNG lost its transparency")
	}

	opaquePath := scenarioUploadImage(t, a, "opaque_large", "large.png", scenarioLargeOpaquePNG(t))
	opaque := scenarioStoredImage(t, a, opaquePath)
	if ct := a.Get(opaquePath).Header().Get("Content-Type"); ct != world.ImageJPEG {
		t.Fatalf("shrunk opaque PNG Content-Type = %q, want JPEG", ct)
	}
	config, format, err = image.DecodeConfig(bytes.NewReader(opaque))
	if err != nil || format != "jpeg" {
		t.Fatalf("stored shrunk opaque decode = (%q, %v)", format, err)
	}
	if config.Width != 2048 || config.Height != 1536 {
		t.Fatalf("shrunk opaque image size = %dx%d, want 2048x1536", config.Width, config.Height)
	}
}

func writeScenarioDataImage(t *testing.T, a *harness.App, name string, data []byte) {
	t.Helper()
	dir := filepath.Join(a.DataDirs[0], "images")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func scenarioDirtyBanner(t *testing.T) []byte {
	t.Helper()
	base := image.NewNRGBA(image.Rect(0, 0, 2200, 8))
	for i := 3; i < len(base.Pix); i += 4 {
		base.Pix[i] = 128
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, base); err != nil {
		t.Fatal(err)
	}
	return scenarioDirtyPNG(buf.Bytes())
}

// [docs/specs/worlds.md] SCENARIO: 36
func TestWorldImportRunsImageCheckOnImportedImagesAndRoundTripsEqual(t *testing.T) {
	t.Parallel()
	w := seedWorld("image_world", "Image World", world.ModeNovel, world.PerspectiveThird)
	w.DefaultRoomImage = "data/images/dirty_banner.png"
	src := appWithSingleWorld(t, w)
	writeScenarioDataImage(t, src, "dirty_banner.png", scenarioDirtyBanner(t))

	exp := src.Get("/worlds/image_world/export")
	if exp.Code != http.StatusOK {
		t.Fatalf("export = %d %q", exp.Code, exp.Body)
	}
	if raw := zipEntriesMap(t, exp.Body.Bytes())["images/dirty_banner.png"]; !bytes.Contains(raw, []byte("TRAILING-AFTER-PNG")) {
		t.Fatal("exported World file did not carry the dirty image unchanged")
	}

	dst := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = nil
		s.Characters = nil
		s.Personas = nil
	}))
	imp := dst.Do(buildWorldImportRequest(t, "image_world.zip", exp.Body.Bytes(), true))
	if imp.Code != http.StatusOK {
		t.Fatalf("import = %d %q", imp.Code, imp.Body)
	}
	imported := storedWorld(t, dst, "image_world")
	if !strings.HasPrefix(imported.DefaultRoomImage, world.UploadedImagePrefix) {
		t.Fatalf("imported DefaultRoomImage = %q, want /images/<hash>", imported.DefaultRoomImage)
	}
	stored := scenarioStoredImage(t, dst, imported.DefaultRoomImage)
	if bytes.Contains(stored, []byte("TRAILING-AFTER-PNG")) {
		t.Fatal("imported image still holds trailing bytes")
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(stored))
	if err != nil || format != "png" {
		t.Fatalf("imported image decode = (%q, %v)", format, err)
	}
	if config.Width != 2048 {
		t.Fatalf("imported image width = %d, want 2048", config.Width)
	}

	reexp := dst.Get("/worlds/image_world/export")
	if reexp.Code != http.StatusOK {
		t.Fatalf("re-export = %d %q", reexp.Code, reexp.Body)
	}
	reexported := zipEntriesMap(t, reexp.Body.Bytes())
	foundEqual := false
	for _, data := range reexported {
		if bytes.Equal(data, stored) {
			foundEqual = true
		}
	}
	if !foundEqual {
		t.Fatal("re-exported World file does not hold the cleaned image bytes")
	}

	dst2 := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = nil
		s.Characters = nil
		s.Personas = nil
	}))
	imp2 := dst2.Do(buildWorldImportRequest(t, "image_world.zip", reexp.Body.Bytes(), true))
	if imp2.Code != http.StatusOK {
		t.Fatalf("second import = %d %q", imp2.Code, imp2.Body)
	}
	again := storedWorld(t, dst2, "image_world")
	if again.DefaultRoomImage != imported.DefaultRoomImage {
		t.Fatalf("round-trip image ref = %q, want %q", again.DefaultRoomImage, imported.DefaultRoomImage)
	}
	if !bytes.Equal(scenarioStoredImage(t, dst2, again.DefaultRoomImage), stored) {
		t.Fatal("round-trip image bytes changed")
	}
}

// [docs/specs/games.md] SCENARIO: 68
func TestGameImportRunsImageCheckOnImportedImagesAndRoundTripsEqual(t *testing.T) {
	t.Parallel()
	w := seedWorld("rich_world", "Rich World", world.ModeInteractiveFiction, world.PerspectiveSecond)
	w.DefaultRoomImage = "data/images/dirty_banner.png"
	src := appWithSingleWorld(t, w, func(s *ports.Shipped) {
		s.Personas = []world.Persona{
			{Key: "free_hero", WorldKey: "", CardSheet: world.CardSheet{Name: "Free Hero"}},
		}
		s.Presets[0].AllowedModes = append(s.Presets[0].AllowedModes, world.ModeInteractiveFiction)
		s.DefaultSettings.ModeDefaults[world.ModeInteractiveFiction] = s.DefaultSettings.ModeDefaults[world.ModeNovel]
	})
	writeScenarioDataImage(t, src, "dirty_banner.png", scenarioDirtyBanner(t))
	srcGID := seedRichGameForExport(t, src, "rich_world", "free_hero")

	exp := src.Get(fmt.Sprintf("/games/%d/export", srcGID))
	if exp.Code != http.StatusOK {
		t.Fatalf("export = %d %q", exp.Code, exp.Body)
	}

	dst := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = nil
		s.Characters = nil
		s.Personas = nil
	}))
	imp := dst.Do(buildGameImportRequest(t, "rich_game.zip", exp.Body.Bytes(), true))
	if imp.Code != http.StatusOK {
		t.Fatalf("import = %d %q", imp.Code, imp.Body)
	}
	imported := storedWorld(t, dst, "rich_world")
	if !strings.HasPrefix(imported.DefaultRoomImage, world.UploadedImagePrefix) {
		t.Fatalf("imported DefaultRoomImage = %q, want /images/<hash>", imported.DefaultRoomImage)
	}
	stored := scenarioStoredImage(t, dst, imported.DefaultRoomImage)
	if bytes.Contains(stored, []byte("TRAILING-AFTER-PNG")) {
		t.Fatal("imported Game image still holds trailing bytes")
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(stored))
	if err != nil || format != "png" {
		t.Fatalf("imported Game image decode = (%q, %v)", format, err)
	}
	if config.Width != 2048 {
		t.Fatalf("imported Game image width = %d, want 2048", config.Width)
	}

	dstGID := initialGame(t, dst)
	reexp := dst.Get(fmt.Sprintf("/games/%d/export", dstGID))
	if reexp.Code != http.StatusOK {
		t.Fatalf("re-export = %d %q", reexp.Code, reexp.Body)
	}
	foundEqual := false
	for _, data := range zipEntriesMap(t, reexp.Body.Bytes()) {
		if bytes.Equal(data, stored) {
			foundEqual = true
		}
	}
	if !foundEqual {
		t.Fatal("re-exported Game file does not hold the cleaned image bytes")
	}

	dst2 := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = nil
		s.Characters = nil
		s.Personas = nil
	}))
	imp2 := dst2.Do(buildGameImportRequest(t, "rich_game.zip", reexp.Body.Bytes(), true))
	if imp2.Code != http.StatusOK {
		t.Fatalf("second import = %d %q", imp2.Code, imp2.Body)
	}
	again := storedWorld(t, dst2, "rich_world")
	if again.DefaultRoomImage != imported.DefaultRoomImage {
		t.Fatalf("round-trip image ref = %q, want %q", again.DefaultRoomImage, imported.DefaultRoomImage)
	}
	if !bytes.Equal(scenarioStoredImage(t, dst2, again.DefaultRoomImage), stored) {
		t.Fatal("round-trip Game image bytes changed")
	}
}
