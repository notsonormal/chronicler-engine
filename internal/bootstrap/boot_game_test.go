package bootstrap_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/bootstrap"
)

// copyDataDir makes a temporary data folder with real copies of the small data files and a link
// to the shipped images, so a test can remove a World folder. The temporary parent holds only it.
func copyDataDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "data")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"worlds", "characters", "personas", "prompt_presets", "schemas"} {
		if err := os.CopyFS(filepath.Join(dir, name), os.DirFS(filepath.Join("../../data", name))); err != nil {
			t.Fatal(err)
		}
	}
	raw, err := os.ReadFile(filepath.Join("../../data", "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	images, err := filepath.Abs(filepath.Join("../../data", "images"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(images, filepath.Join(dir, "images")); err != nil {
		t.Fatal(err)
	}
	return dir
}

// serveDefaultConfig runs DefaultConfig on a free port in the folder that holds only data/,
// with -data and -db left at their defaults.
func serveDefaultConfig(t *testing.T) (status int, body string) {
	t.Helper()
	cfg := bootstrap.DefaultConfig()
	cfg.Addr = "127.0.0.1:0"
	log := startEngine(t, cfg)
	addr := servingAddr.FindStringSubmatch(log)[1]
	res, err := http.Get("http://" + addr + "/screen?parts=header,story-log,visual-sidebar,status-display")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, string(raw)
}

const defaultConfigChildEnv = "CHRONICLER_TEST_DEFAULT_CONFIG_CHILD"

// DefaultConfig starts with no options in a folder that holds only data/ and serves the dashboard.
// The check runs in a child test process so that the working folder is the temporary folder
// without changing the working folder of the other tests of this package.
func TestDefaultConfigStartsInAFolderThatHoldsOnlyData(t *testing.T) {
	t.Parallel()
	if os.Getenv(defaultConfigChildEnv) == "1" {
		status, body := serveDefaultConfig(t)
		if status != http.StatusOK || !strings.Contains(body, `data-status="idle"`) ||
			!strings.Contains(body, "Death Flag") {
			t.Fatalf("dashboard = %d %.1200s", status, body)
		}
		if _, err := os.Stat(filepath.Join("db", "chronicler.sqlite")); err != nil {
			t.Fatalf("the default database path was not created: %v", err)
		}
		return
	}
	dataDir := copyDataDir(t)
	cmd := exec.Command(os.Args[0], "-test.run=^TestDefaultConfigStartsInAFolderThatHoldsOnlyData$", "-test.v")
	cmd.Dir = filepath.Dir(dataDir)
	cmd.Env = append(os.Environ(), defaultConfigChildEnv+"=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("DefaultConfig start in an empty folder failed: %v\n%s", err, out)
	}
}

func exportGameIDs(t *testing.T, dataDir, dbPath string) []int64 {
	t.Helper()
	raw, err := bootstrap.Export(context.Background(), bootstrap.ExportConfig{DataDirs: []string{dataDir}, DBPath: dbPath, List: true})
	if err != nil {
		t.Fatal(err)
	}
	var list bootstrap.GameList
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatal(err)
	}
	out := make([]int64, len(list.GameIDs))
	for i, id := range list.GameIDs {
		out[i] = int64(id)
	}
	return out
}

func TestRemovingTheActiveGamesWorldOpensAnotherGameAndLogsWhy(t *testing.T) {
	t.Parallel()
	dataDir := copyDataDir(t)
	dbPath := filepath.Join(t.TempDir(), "db.sqlite")
	ctx := context.Background()
	cfg := bootstrap.Config{DataDirs: []string{dataDir}, DBPath: dbPath}

	first, err := bootstrap.Build(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	deathFlagGame := first.Game
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}

	pkCfg := cfg
	pkCfg.World, pkCfg.Persona = "the_pk_girl", "jake_calloway"
	pk, err := bootstrap.Build(ctx, pkCfg)
	if err != nil {
		t.Fatal(err)
	}
	pkGirlGame := pk.Game
	if err := pk.Close(); err != nil {
		t.Fatal(err)
	}
	if pkGirlGame == deathFlagGame {
		t.Fatal("the_pk_girl start did not make another Game")
	}

	// Starting with no options opens the Game that was open last, in The PK Girl.
	again, err := bootstrap.Build(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if again.Game != pkGirlGame {
		t.Fatalf("start with no options opened Game %d, want the last open Game %d", again.Game, pkGirlGame)
	}
	if err := again.Close(); err != nil {
		t.Fatal(err)
	}

	if err := os.RemoveAll(filepath.Join(dataDir, "worlds", "the_pk_girl")); err != nil {
		t.Fatal(err)
	}
	var logBuf bytes.Buffer
	after := cfg
	after.Log = slog.New(slog.NewTextHandler(&logBuf, nil))
	opened, err := bootstrap.Build(ctx, after)
	if err != nil {
		t.Fatalf("start after removing the World: %v", err)
	}
	defer func() { _ = opened.Close() }()
	if opened.Game != deathFlagGame {
		t.Fatalf("opened Game %d, want the saved Game %d whose World exists", opened.Game, deathFlagGame)
	}
	logged := logBuf.String()
	for _, want := range []string{"skipping a Game whose World is missing", "world_key=the_pk_girl"} {
		if !strings.Contains(logged, want) {
			t.Errorf("the log lacks %q:\n%s", want, logged)
		}
	}
	if !strings.Contains(logged, "game="+pkGirlGame.String()) {
		t.Errorf("the log lacks the skipped Game id %d:\n%s", pkGirlGame, logged)
	}
	ids := exportGameIDs(t, dataDir, dbPath)
	if len(ids) != 2 {
		t.Errorf("Game IDs = %v, want the skipped Game and the opened Game", ids)
	}
}

func TestDeletingTheDefaultWorldStopsTheStartAndListsTheWorlds(t *testing.T) {
	t.Parallel()
	dataDir := copyDataDir(t)
	dbPath := filepath.Join(t.TempDir(), "db.sqlite")
	ctx := context.Background()
	cfg := bootstrap.Config{DataDirs: []string{dataDir}, DBPath: dbPath}

	first, err := bootstrap.Build(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	game := first.Game
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(dataDir, "worlds", "death_flag")); err != nil {
		t.Fatal(err)
	}
	var logBuf bytes.Buffer
	second := cfg
	second.Log = slog.New(slog.NewTextHandler(&logBuf, nil))
	app, err := bootstrap.Build(ctx, second)
	if err == nil {
		_ = app.Close()
		t.Fatal("want an error")
	}
	for _, want := range []string{"death_flag", "redmist_estate", "the_pk_girl", "-world"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q lacks %q", err, want)
		}
	}
	if !strings.Contains(logBuf.String(), "skipping a Game whose World is missing") ||
		!strings.Contains(logBuf.String(), "game="+game.String()) {
		t.Errorf("the log does not say why the Game was skipped:\n%s", logBuf.String())
	}
	if ids := exportGameIDs(t, dataDir, dbPath); len(ids) != 1 || ids[0] != int64(game) {
		t.Errorf("a stopped start made a Game: IDs = %v", ids)
	}
}

func TestAWorldKeyTypoStopsTheStartAndNeverOpensAnotherWorld(t *testing.T) {
	t.Parallel()
	dataDir := copyDataDir(t)
	dbPath := filepath.Join(t.TempDir(), "db.sqlite")
	ctx := context.Background()
	cfg := bootstrap.Config{DataDirs: []string{dataDir}, DBPath: dbPath}

	first, err := bootstrap.Build(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	deathFlagGame := first.Game
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}

	bad := cfg
	bad.World = "death_flg"
	var logBuf bytes.Buffer
	bad.Log = slog.New(slog.NewTextHandler(&logBuf, nil))
	app, err := bootstrap.Build(ctx, bad)
	if err == nil {
		_ = app.Close()
		t.Fatal("want an error for the World typo")
	}
	for _, want := range []string{"death_flg", "death_flag", "redmist_estate", "the_pk_girl", "-world"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q lacks %q", err, want)
		}
	}
	if strings.Contains(logBuf.String(), "skipping a Game") {
		t.Errorf("a Game of another World was considered:\n%s", logBuf.String())
	}
	if ids := exportGameIDs(t, dataDir, dbPath); len(ids) != 1 || ids[0] != int64(deathFlagGame) {
		t.Errorf("Game IDs after the typo = %v, want only %d", ids, deathFlagGame)
	}
	reopened, err := bootstrap.Build(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = reopened.Close() }()
	if reopened.Game != deathFlagGame {
		t.Fatalf("opened Game %d, want the unchanged active Game %d", reopened.Game, deathFlagGame)
	}
}

// With -world, only Games of that World count, so the start opens its newest Game, not the active
// Game of another World.
func TestWithAWorldFilterTheStartOpensThatWorldsGameNotAnotherActiveGame(t *testing.T) {
	t.Parallel()
	dataDir := copyDataDir(t)
	dbPath := filepath.Join(t.TempDir(), "db.sqlite")
	ctx := context.Background()
	cfg := bootstrap.Config{DataDirs: []string{dataDir}, DBPath: dbPath}

	deathFlag, err := bootstrap.Build(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	deathFlagGame := deathFlag.Game
	if err := deathFlag.Close(); err != nil {
		t.Fatal(err)
	}
	pkCfg := cfg
	pkCfg.World, pkCfg.Persona = "the_pk_girl", "jake_calloway"
	pkGirl, err := bootstrap.Build(ctx, pkCfg)
	if err != nil {
		t.Fatal(err)
	}
	pkGirlGame := pkGirl.Game
	if err := pkGirl.Close(); err != nil {
		t.Fatal(err)
	}
	if pkGirlGame == deathFlagGame {
		t.Fatal("the -world the_pk_girl start did not make a Game in The PK Girl")
	}

	// The active Game is now in The PK Girl; asking for death_flag opens the death_flag Game.
	filtered := cfg
	filtered.World = "death_flag"
	opened, err := bootstrap.Build(ctx, filtered)
	if err != nil {
		t.Fatal(err)
	}
	if opened.Game != deathFlagGame {
		t.Fatalf("opened Game %d, want the death_flag Game %d", opened.Game, deathFlagGame)
	}
	if err := opened.Close(); err != nil {
		t.Fatal(err)
	}
	// Asking for the_pk_girl opens its Game again, while the active Game is death_flag.
	filtered.World = "the_pk_girl"
	openedPK, err := bootstrap.Build(ctx, filtered)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = openedPK.Close() }()
	if openedPK.Game != pkGirlGame {
		t.Fatalf("opened Game %d, want the the_pk_girl Game %d", openedPK.Game, pkGirlGame)
	}
}
