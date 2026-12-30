package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/notsonormal/chronicler-engine/internal/bootstrap"
)

func main() { os.Exit(run()) }

// run is main without the exit, so that its deferred calls run.
func run() int {
	// Load `.env` from the working folder or a parent, without overriding a variable that is
	// already set. Before flags and export: defaults and CHRONICLER_EXTRA_DATA_DIRS read the environment.
	cwd, _ := os.Getwd()
	exe, _ := os.Executable()
	dotenvPath, dotenvErr := bootstrap.LoadDotenv(cwd, exe, os.LookupEnv, os.Setenv)

	if len(os.Args) > 1 && os.Args[1] == "export" {
		return runExport(os.Args[2:], os.Stdout, os.Stderr)
	}

	cfg, logLevel, err := parseServerFlags(os.Args[1:], os.LookupEnv, os.Stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	log := newLogger(os.Stderr, logLevel)
	if dotenvErr != nil {
		log.Warn("could not load .env", "path", dotenvPath, "error", dotenvErr)
	} else if dotenvPath != "" {
		log.Info("loaded .env", "path", dotenvPath)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := bootstrap.Run(ctx, cfg, log); err != nil {
		log.Error("the engine stopped", "error", err)
		return 1
	}
	return 0
}

func newLogger(w io.Writer, level slog.Level) *slog.Logger {
	return slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: level}))
}

func parseLogLevel(raw string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("invalid log level %q: expected one of debug, info, warn, error", raw)
	}
}

func parseServerFlags(args []string, lookupEnv func(string) (string, bool), stderr io.Writer) (bootstrap.Config, slog.Level, error) {
	defaults := bootstrap.DefaultConfig()
	mockScript, _ := lookupEnv("CHRONICLER_MOCK_SCRIPT")
	defaultLevel := "info"
	if v, ok := lookupEnv("CHRONICLER_LOG_LEVEL"); ok && v != "" {
		defaultLevel = v
	}

	var (
		configPath      string
		addrFlag        = defaults.Addr
		storageModeFlag = string(defaults.StorageMode)
		dataFlag        = defaults.DataDirs[0]
		dbFlag          = defaults.DBPath
		worldFlag       = defaults.World
		personaFlag     = defaults.Persona
		mockFlag        = mockScript
		logLevelRaw     string
	)

	fs := flag.NewFlagSet("chronicler", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&configPath, "config", "", "JSON Server config file")
	fs.StringVar(&addrFlag, "addr", addrFlag, "address to listen on")
	fs.StringVar(&storageModeFlag, "storage-mode", storageModeFlag, "storage backend (sqlite or browser)")
	fs.StringVar(&dataFlag, "data", dataFlag, "folder of the authored data and the images")
	fs.StringVar(&dbFlag, "db", dbFlag, "SQLite file")
	fs.StringVar(&worldFlag, "world", worldFlag, "key of the World to start on; empty opens the last Game, or a new Game in death_flag")
	fs.StringVar(&personaFlag, "persona", personaFlag, "key of the Persona to start with")
	fs.StringVar(&mockFlag, "mock-script", mockFlag, "scripted replies of the Mock provider (browser tests)")
	fs.StringVar(&logLevelRaw, "log-level", defaultLevel, "log level (debug, info, warn, error)")
	if err := fs.Parse(args); err != nil {
		return defaults, 0, err
	}
	level, err := parseLogLevel(logLevelRaw)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return defaults, 0, err
	}

	visited := map[string]bool{}
	fs.Visit(func(f *flag.Flag) {
		visited[f.Name] = true
	})

	cfg := defaults
	cfg.MockScript = mockScript
	if visited["config"] {
		loaded, err := bootstrap.LoadServerConfig(configPath)
		if err != nil {
			_, _ = fmt.Fprintln(stderr, err)
			return defaults, 0, err
		}
		cfg = loaded
		cfg.MockScript = mockScript
	}
	if visited["addr"] {
		cfg.Addr = addrFlag
	}
	if visited["storage-mode"] {
		cfg.StorageMode = bootstrap.StorageMode(strings.TrimSpace(storageModeFlag))
	}
	if visited["data"] {
		cfg.DataDirs = []string{dataFlag}
	}
	extraDataRaw, _ := lookupEnv("CHRONICLER_EXTRA_DATA_DIRS")
	cfg.DataDirs = bootstrap.AppendDataDirs(cfg.DataDirs, extraDataRaw)
	if visited["db"] {
		cfg.DBPath = dbFlag
	}
	if visited["world"] {
		cfg.World = worldFlag
	}
	if visited["persona"] {
		cfg.Persona = personaFlag
	}
	if visited["mock-script"] {
		cfg.MockScript = mockFlag
	}
	return cfg, level, nil
}

func runExport(args []string, stdout, stderr io.Writer) int {
	return runExportWithEnv(args, os.LookupEnv, stdout, stderr)
}

func runExportWithEnv(args []string, lookupEnv func(string) (string, bool), stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var cfg bootstrap.ExportConfig
	var dataDir string
	var outPath string
	fs.StringVar(&cfg.DBPath, "db", "", "SQLite file to export (required, opened read-only)")
	fs.StringVar(&dataDir, "data", bootstrap.DefaultConfig().DataDirs[0], "folder of the authored data")
	fs.StringVar(&cfg.Game, "game", "", "Game ID to export, or \"active\"")
	fs.BoolVar(&cfg.List, "list-games", false, "list all Game IDs and the active Game ID")
	fs.StringVar(&outPath, "out", "", "write JSON to this file instead of stdout")
	fs.Usage = func() {
		_, _ = fmt.Fprintln(stderr, "usage: chronicler export --db <path> (--game <id|active> | --list-games) [--data <dir>] [--out <path>]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	extraDataRaw, _ := lookupEnv("CHRONICLER_EXTRA_DATA_DIRS")
	cfg.DataDirs = bootstrap.AppendDataDirs([]string{dataDir}, extraDataRaw)
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "export: unexpected arguments: %v\n", fs.Args())
		fs.Usage()
		return 2
	}
	if cfg.DBPath == "" {
		_, _ = fmt.Fprintln(stderr, "export: --db is required")
		fs.Usage()
		return 2
	}
	if cfg.List && cfg.Game != "" {
		_, _ = fmt.Fprintln(stderr, "export: --list-games and --game cannot be used together")
		fs.Usage()
		return 2
	}
	if !cfg.List && cfg.Game == "" {
		_, _ = fmt.Fprintln(stderr, "export: --game (or --list-games) is required")
		fs.Usage()
		return 2
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	data, err := bootstrap.Export(ctx, cfg)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "export: %v\n", err)
		return 1
	}
	if outPath != "" {
		if err := os.WriteFile(outPath, data, 0o600); err != nil {
			_, _ = fmt.Fprintf(stderr, "export: write %s: %v\n", outPath, err)
			return 1
		}
		return 0
	}
	if _, err := stdout.Write(data); err != nil {
		_, _ = fmt.Fprintf(stderr, "export: write stdout: %v\n", err)
		return 1
	}
	return 0
}
