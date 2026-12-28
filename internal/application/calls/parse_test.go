package calls_test

import (
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/calls"
)

func TestJSONObjectInTakesTheOuterBraces(t *testing.T) {
	t.Parallel()
	got, ok := calls.JSONObjectIn(`Sure: {"a": {"b": 1}} done`)
	if !ok || got != `{"a": {"b": 1}}` {
		t.Fatalf("%q %v", got, ok)
	}
	if _, ok := calls.JSONObjectIn("none"); ok {
		t.Fatal("no braces")
	}
}
