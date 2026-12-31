package errtext_test

import (
	"errors"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
)

func TestErrorFormattingAndUnwrap(t *testing.T) {
	t.Parallel()

	sentinel := errors.New("invalid input")
	cause := errors.New("unexpected EOF")

	if got := errtext.New("Choose a World.").Error(); got != "Choose a World." {
		t.Fatalf("New = %q", got)
	}
	if got := errtext.Errorf("Unknown %s: %s", "mode", "bad").Error(); got != "Unknown mode: bad" {
		t.Fatalf("Errorf = %q", got)
	}

	wrapped := errtext.Wrap(sentinel, "Trigger operator is required.")
	if !errors.Is(wrapped, sentinel) {
		t.Fatalf("Wrap did not match sentinel via errors.Is")
	}
	if got := wrapped.Error(); got != "invalid input: Trigger operator is required." {
		t.Fatalf("Wrap = %q", got)
	}

	wrappedf := errtext.Wrapf(sentinel, "Unknown operator '%s'.", "x")
	if !errors.Is(wrappedf, sentinel) {
		t.Fatalf("Wrapf did not match sentinel via errors.Is")
	}
	if got := wrappedf.Error(); got != "invalid input: Unknown operator 'x'." {
		t.Fatalf("Wrapf = %q", got)
	}

	withCause := errtext.WithCause("Invalid map JSON", cause)
	if !errors.Is(withCause, cause) {
		t.Fatalf("WithCause did not match cause via errors.Is")
	}
	if got := withCause.Error(); got != "Invalid map JSON: unexpected EOF" {
		t.Fatalf("WithCause = %q", got)
	}
	if got := errtext.Message(wrapped); got != "Trigger operator is required." {
		t.Fatalf("Message(wrapped) = %q", got)
	}
	if got := errtext.Message(nil); got != "" {
		t.Fatalf("Message(nil) = %q", got)
	}
}
