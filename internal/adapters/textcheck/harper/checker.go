package harper

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
)

const (
	defaultInitTimeout  = 15 * time.Second
	defaultCheckTimeout = 10 * time.Second
)

// Config configures a supervised harper-ls Checker.
type Config struct {
	// BinaryPath overrides binary discovery when non-empty (no PATH fallback).
	BinaryPath string
	// InitTimeout bounds process initialization. Zero uses defaultInitTimeout.
	InitTimeout time.Duration
	// CheckTimeout bounds each diagnostics and code-action round trip. Zero uses defaultCheckTimeout.
	CheckTimeout time.Duration
	// Log receives lifecycle warnings. Nil discards logs.
	Log *slog.Logger
	// ExePath locates the running executable for sibling lookup. Nil uses os.Executable.
	ExePath func() (string, error)
	// LookPath locates harper-ls on PATH. Nil uses exec.LookPath.
	LookPath func(string) (string, error)
	extraEnv []string
}

// Checker supervises a single persistent harper-ls stdio process behind a mutex.
// It restarts the helper automatically on crash, EOF, or timeout.
type Checker struct {
	cfg Config
	log *slog.Logger

	mu       sync.Mutex
	session  *lspSession
	closed   bool
	restarts int
}

// New constructs a Checker without spawning harper-ls until WarmUp or Check runs.
func New(cfg Config) *Checker {
	if cfg.InitTimeout <= 0 {
		cfg.InitTimeout = defaultInitTimeout
	}
	if cfg.CheckTimeout <= 0 {
		cfg.CheckTimeout = defaultCheckTimeout
	}
	if cfg.ExePath == nil {
		cfg.ExePath = os.Executable
	}
	if cfg.LookPath == nil {
		cfg.LookPath = exec.LookPath
	}
	log := cfg.Log
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &Checker{cfg: cfg, log: log}
}

// WarmUp starts harper-ls and runs a short check so its dictionary is loaded before
// the first player Action.
func (c *Checker) WarmUp(ctx context.Context) error {
	_, err := c.Check(ctx, "Warm up.", settings.TextCheckSpell, nil)
	return err
}

// Check runs harper-ls against text in mode, ignoring words normalized by DictionaryWords.
// On a helper crash, EOF, or timeout it closes the child, spawns a fresh one, and retries once.
func (c *Checker) Check(ctx context.Context, text string, mode settings.TextCheckMode, ignoredWords []string) (ports.TextCheckResult, error) {
	linters, err := lintersForMode(mode)
	if err != nil {
		return ports.TextCheckResult{}, err
	}
	words := DictionaryWords(ignoredWords)

	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return ports.TextCheckResult{}, errors.New("harper text checker is closed")
	}

	var lastErr error
	for attempt := range 2 {
		if c.session == nil {
			if err := ctx.Err(); err != nil {
				return ports.TextCheckResult{}, err
			}
			sess, err := c.startLocked(ctx)
			if err != nil {
				c.log.Error("harper-ls check failed", "restarts", c.restarts, "err", err)
				return ports.TextCheckResult{}, err
			}
			c.session = sess
		}
		res, err := c.session.check(ctx, text, mode, linters, words, c.cfg.CheckTimeout)
		if err == nil {
			return res, nil
		}
		c.resetSessionLocked()
		if ctx.Err() != nil {
			return ports.TextCheckResult{}, ctx.Err()
		}
		lastErr = err
		if attempt == 0 {
			c.restarts++
			c.log.Warn("harper-ls check failed; restarting helper", "restarts", c.restarts, "err", err)
		}
	}
	c.log.Error("harper-ls check failed", "restarts", c.restarts, "err", lastErr)
	return ports.TextCheckResult{}, lastErr
}

// Close terminates the child process and deletes its temporary directory.
func (c *Checker) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closed = true
	c.resetSessionLocked()
	return nil
}

func (c *Checker) startLocked(ctx context.Context) (*lspSession, error) {
	bin, err := resolveBinary(c.cfg.BinaryPath, c.cfg.ExePath, c.cfg.LookPath)
	if err != nil {
		return nil, err
	}
	return startSession(ctx, bin, c.cfg.InitTimeout, c.cfg.extraEnv)
}

func (c *Checker) resetSessionLocked() {
	if c.session != nil {
		c.session.close()
		c.session = nil
	}
}
