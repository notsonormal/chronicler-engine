// Package gate is the one place that reads the switches which turn on the slow tests. Plain
// `go test ./...` skips a test behind a switch, because it is slow or breaks the test cache;
// `scripts/gate.py` runs each group in a step of its own, and finds the tests from the calls to
// this package (internal/guardrails.FindGated).
//
// A gated test calls one function of this package, in the body of the test function (or in a
// function that it passes to a helper). No other file reads a switch, and a guardrail fails
// on any other use of these functions.
package gate

import (
	"os"
	"testing"
)

func TLC(t testing.TB) {
	t.Helper()
	if os.Getenv("CHRONICLER_TLC") != "1" {
		t.Skip("trace validation by TLC runs in the full gate (scripts/gate.py)")
	}
}

func FullRapid(t testing.TB) {
	t.Helper()
	if os.Getenv("CHRONICLER_FULL_RAPID") != "1" {
		t.Skip("the full rapid suite runs in the full gate (scripts/gate.py)")
	}
}

// FullRapidOrTLC is for rapid suites whose runs also produce logs checked by TLC, so both gate steps run them.
func FullRapidOrTLC(t testing.TB) {
	t.Helper()
	if os.Getenv("CHRONICLER_FULL_RAPID") != "1" && os.Getenv("CHRONICLER_TLC") != "1" {
		t.Skip("the full rapid suite runs in the full gate (scripts/gate.py)")
	}
}
