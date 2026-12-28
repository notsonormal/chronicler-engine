package main

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func envFrom(m map[string]string) func(string) (string, bool) {
	return func(k string) (string, bool) {
		v, ok := m[k]
		return v, ok
	}
}

func TestParseServerFlagsLogLevel(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		args      []string
		env       map[string]string
		wantLevel slog.Level
		wantErr   bool
		wantSub   []string
	}{
		{name: "default_info", wantLevel: slog.LevelInfo},
		{name: "empty_env_defaults_info", env: map[string]string{"CHRONICLER_LOG_LEVEL": ""}, wantLevel: slog.LevelInfo},
		{name: "env_debug", env: map[string]string{"CHRONICLER_LOG_LEVEL": "debug"}, wantLevel: slog.LevelDebug},
		{name: "env_case_and_trim", env: map[string]string{"CHRONICLER_LOG_LEVEL": "  WaRn\t"}, wantLevel: slog.LevelWarn},
		{name: "flag_error", args: []string{"-log-level", "ERROR"}, wantLevel: slog.LevelError},
		{name: "flag_overrides_env", args: []string{"-log-level", "  DeBuG "}, env: map[string]string{"CHRONICLER_LOG_LEVEL": "error"}, wantLevel: slog.LevelDebug},
		{name: "flag_overrides_invalid_env", args: []string{"-log-level", "info"}, env: map[string]string{"CHRONICLER_LOG_LEVEL": "bogus"}, wantLevel: slog.LevelInfo},
		{name: "invalid_env", env: map[string]string{"CHRONICLER_LOG_LEVEL": "verbose"}, wantErr: true, wantSub: []string{"verbose", "debug, info, warn, error"}},
		{name: "whitespace_env", env: map[string]string{"CHRONICLER_LOG_LEVEL": "   "}, wantErr: true, wantSub: []string{"debug, info, warn, error"}},
		{name: "invalid_flag", args: []string{"-log-level", "trace"}, wantErr: true, wantSub: []string{"trace", "debug, info, warn, error"}},
		{name: "empty_flag", args: []string{"-log-level", ""}, wantErr: true, wantSub: []string{`""`, "debug, info, warn, error"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var stderr bytes.Buffer
			_, got, err := parseServerFlags(tc.args, envFrom(tc.env), &stderr)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got level %v", got)
				}
				out := stderr.String()
				for _, sub := range tc.wantSub {
					if !strings.Contains(out, sub) {
						t.Errorf("stderr = %q, want substring %q", out, sub)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v (stderr=%q)", err, stderr.String())
			}
			if got != tc.wantLevel {
				t.Fatalf("level = %v, want %v", got, tc.wantLevel)
			}
			if stderr.Len() != 0 {
				t.Fatalf("unexpected stderr: %q", stderr.String())
			}
		})
	}
}

func TestLogLevelHandlerFiltering(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	log := newLogger(&buf, slog.LevelWarn)
	log.Debug("hidden debug")
	log.Info("hidden info")
	log.Warn("visible warn")
	log.Error("visible error")
	out := buf.String()
	if strings.Contains(out, "hidden") {
		t.Fatalf("filtered messages leaked: %q", out)
	}
	if !strings.Contains(out, "visible warn") || !strings.Contains(out, "visible error") {
		t.Fatalf("expected warn and error in %q", out)
	}
}
