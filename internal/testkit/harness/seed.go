package harness

import (
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
)

// Now is the fixed starting timestamp used by test clocks.
var Now = memstore.Now

// SampleShipped is a small shipped dataset: two Worlds, a free and a World Persona, and
// default presets and settings configured for the Mock provider.
func SampleShipped() ports.Shipped { return memstore.SampleShipped() }

// syncCharacters keeps Shipped.Characters in step with edits made to Worlds[i].Characters.
func syncCharacters(s *ports.Shipped) {
	hasEmbedded := false
	for _, w := range s.Worlds {
		if len(w.Characters) > 0 {
			hasEmbedded = true
			break
		}
	}
	if !hasEmbedded && len(s.Characters) > 0 {
		return
	}
	s.Characters = nil
	for _, w := range s.Worlds {
		for _, ch := range w.Characters {
			if ch.WorldKey == "" {
				ch.WorldKey = w.Key
			}
			s.Characters = append(s.Characters, ch)
		}
	}
}
