package bootstrap

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func envRecorder() (map[string]string, func(string) (string, bool), func(string, string) error) {
	env := map[string]string{"KEEP": "from the process", "EMPTY_KEEP": ""}
	lookup := func(k string) (string, bool) { v, ok := env[k]; return v, ok }
	set := func(k, v string) error { env[k] = v; return nil }
	return env, lookup, set
}

func TestParseDotenvHandlesBOMQuotesCommentsExportAndCRLF(t *testing.T) {
	t.Parallel()
	text := "\xef\xbb\xbf# comment\r\n\r\nA=1\r\nexport B = two words \r\nexport\tC=tabbed\r\nD=\"quoted # not a comment\\n2\\t\\\"ok\\\"\\\\\\$\"\r\nE='single $x \\n # kept'\r\nF=bare # trailing\r\nG=tab\t# trailing\r\nH=\"x\" # after\r\nno equals\r\n=novalue\r\nI=\r\nA=last\r\nJ=a=b\r\n"
	want := map[string]string{
		"A": "last",
		"B": "two words",
		"C": "tabbed",
		"D": "quoted # not a comment\n2\t\"ok\"\\$",
		"E": `single $x \n # kept`,
		"F": "bare",
		"G": "tab",
		"H": "x",
		"I": "",
		"J": "a=b",
	}
	if got := ParseDotenv(text); !maps.Equal(got, want) {
		t.Fatalf("got %q\nwant %q", got, want)
	}
}

func TestLoadDotenvReadsParentsAndNeverOverridesOnLinux(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	envFile := filepath.Join(root, ".env")
	if err := os.WriteFile(envFile, []byte("KEEP=from file\nEMPTY_KEEP=nonempty\nNEW=value\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	child := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(child, 0o755); err != nil {
		t.Fatal(err)
	}
	env, lookup, set := envRecorder()
	gotPath, err := LoadDotenv(child, "", lookup, set)
	if err != nil || gotPath != envFile {
		t.Fatalf("got (%q, %v), want (%q, nil)", gotPath, err, envFile)
	}
	if env["KEEP"] != "from the process" || env["EMPTY_KEEP"] != "" || env["NEW"] != "value" {
		t.Fatalf("env = %v", env)
	}
}

func TestLoadDotenvNearestWinsAndMissingIsNotFatal(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	child := filepath.Join(root, "a")
	if err := os.MkdirAll(child, 0o755); err != nil {
		t.Fatal(err)
	}
	for dir, text := range map[string]string{root: "WHO=parent\n", child: "WHO=child\n"} {
		if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	env, lookup, set := envRecorder()
	if _, err := LoadDotenv(child, "", lookup, set); err != nil || env["WHO"] != "child" {
		t.Fatalf("env=%v err=%v", env, err)
	}
	env2, lookup2, set2 := envRecorder()
	if _, err := LoadDotenv(t.TempDir(), "", lookup2, set2); err != nil {
		t.Fatalf("missing .env returned error: %v", err)
	}
	if env2["KEEP"] != "from the process" {
		t.Fatalf("existing env mutated: %v", env2)
	}
}

func TestLoadDotenvFallsBackToExecutableDir(t *testing.T) {
	t.Parallel()
	cwd := t.TempDir()
	exeDir := t.TempDir()
	envFile := filepath.Join(exeDir, ".env")
	if err := os.WriteFile(envFile, []byte("FROM_EXE=yes\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	exePath := filepath.Join(exeDir, "chronicler")
	env, lookup, set := envRecorder()
	gotPath, err := loadDotenvWith(cwd, exePath, PathPOSIX, os.ReadFile, lookup, set)
	if err != nil || gotPath != envFile || env["FROM_EXE"] != "yes" {
		t.Fatalf("got path=%q err=%v env=%v", gotPath, err, env)
	}
}

func TestDotenvCandidatesWindowsPaths(t *testing.T) {
	t.Parallel()
	got := DotenvCandidates(`C:\Apps\demo\sub/`, `c:\apps\demo\bin\chronicler.exe`, PathWindows)
	want := []string{
		`C:\Apps\demo\sub\.env`,
		`C:\Apps\demo\.env`,
		`C:\Apps\.env`,
		`C:\.env`,
		`c:\apps\demo\bin\.env`,
	}
	if !slices.Equal(got, want) {
		t.Fatalf("windows drive candidates:\ngot:  %q\nwant: %q", got, want)
	}

	unc := DotenvCandidates(`\\server\share\apps\chronicler`, `\\server\share\apps\chronicler\chronicler.exe`, PathWindows)
	wantUNC := []string{
		`\\server\share\apps\chronicler\.env`,
		`\\server\share\apps\.env`,
		`\\server\share\.env`,
	}
	if !slices.Equal(unc, wantUNC) {
		t.Fatalf("windows UNC candidates:\ngot:  %q\nwant: %q", unc, wantUNC)
	}

	// Simulate launcher started in System32 with executable under Program Files.
	files := map[string]string{
		`D:\Apps\Chronicler\.env`: "OPENROUTER_API_KEY=win-test-key\r\n",
	}
	readFake := func(p string) ([]byte, error) {
		if data, ok := files[p]; ok {
			return []byte(data), nil
		}
		return nil, fs.ErrNotExist
	}
	env, lookup, set := envRecorder()
	found, err := loadDotenvWith(`C:\Windows\System32`, `D:\Apps\Chronicler\chronicler.exe`, PathWindows, readFake, lookup, set)
	if err != nil || found != `D:\Apps\Chronicler\.env` || env["OPENROUTER_API_KEY"] != "win-test-key" {
		t.Fatalf("windows fallback: found=%q err=%v env=%v", found, err, env)
	}

	// Unreadable file stops quietly without returning an error.
	readDenied := func(string) ([]byte, error) { return nil, errors.New("access denied") }
	found, err = loadDotenvWith(`C:\Locked`, `C:\Locked\chronicler.exe`, PathWindows, readDenied, lookup, set)
	if err != nil || found != "" {
		t.Fatalf("unreadable file: found=%q err=%v", found, err)
	}
}

func TestDotenvCandidatesPOSIXDeduplication(t *testing.T) {
	t.Parallel()
	got := DotenvCandidates("/opt/app/run/", "/opt/app/run/chronicler", PathPOSIX)
	want := []string{"/opt/app/run/.env", "/opt/app/.env", "/opt/.env", "/.env"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}
