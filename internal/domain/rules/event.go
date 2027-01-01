package rules

import (
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// ApplyEventNarration is what a state goes through at an event Narration with the text: the Event
// has happened, what it brings in is loaded, and so is what the key words of the text name. loaded
// says that an entry was loaded or took a new anchor. A nil record brings in nothing of its own.
func ApplyEventNarration(
	state *story.SwipeState,
	record *story.EventRecord,
	w world.World,
	text string,
	currentMessage ident.MessageID,
	keptHistoryFloor ident.MessageID,
) (loaded bool) {
	MarkEventFired(state, record)
	if record != nil {
		if i := slices.IndexFunc(w.Triggers, func(t world.Trigger) bool { return t.Key == record.TriggerKey }); i >= 0 {
			loaded = ApplyEventLoads(state, w.Triggers[i], w, currentMessage, keptHistoryFloor)
		}
	}
	before := len(state.LoadedEntries.Characters) + len(state.LoadedEntries.Lore)
	state.LoadedEntries.RecordMatchesAt(w.Lorebook, w.Characters, text, currentMessage)
	return loaded || len(state.LoadedEntries.Characters)+len(state.LoadedEntries.Lore) > before
}
