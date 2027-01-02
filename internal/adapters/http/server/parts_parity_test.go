package server

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/render"
)

func TestPartRenderersMatchKnownParts(t *testing.T) {
	t.Parallel()
	if len(render.KnownParts) == 0 {
		t.Fatal("render.KnownParts is empty")
	}

	renderers := (&server{}).partRenderers()
	known := make(map[string]bool, len(render.KnownParts))
	var missing []string
	for _, name := range render.KnownParts {
		known[name] = true
		if fn, ok := renderers[name]; !ok || fn == nil {
			missing = append(missing, name)
		}
	}

	var extra []string
	for name := range renderers {
		if !known[name] {
			extra = append(extra, name)
		}
	}

	slices.Sort(missing)
	slices.Sort(extra)
	if len(missing) > 0 || len(extra) > 0 {
		t.Fatalf("partRenderers() mismatch with render.KnownParts: missing=%v extra=%v", missing, extra)
	}
}

func TestRenderPartReturnsErrorForUnregisteredPart(t *testing.T) {
	t.Parallel()
	s := &server{}
	s.parts = s.partRenderers()

	_, err := s.renderPart(context.Background(), nil, "unregistered-part", nil, screenOptions{})
	if err == nil {
		t.Fatal("expected error for unregistered screen part, got nil")
	}
	if !strings.Contains(err.Error(), "unregistered-part") {
		t.Fatalf("error = %q, want part name included", err.Error())
	}
}
