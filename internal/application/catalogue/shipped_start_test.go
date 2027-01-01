package catalogue_test

import (
	"slices"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

func TestEachShippedStartingScenarioStartsWithAllItCountsAsFired(t *testing.T) {
	t.Parallel()
	checked := 0
	for _, c := range shippedContents(t) {
		w := c.World
		for _, scenario := range w.Scenarios {
			state := story.StartingState(&scenario, w, scenario.StartingRoomID)
			checked += len(scenario.FiredTriggers)
			if !slices.Equal(state.FiredTriggers, scenario.FiredTriggers) && len(scenario.FiredTriggers) > 0 {
				t.Errorf("%s/%s: fired = %v, want %v", w.Key, scenario.ID, state.FiredTriggers, scenario.FiredTriggers)
			}
		}
	}
	if checked == 0 {
		t.Error("no shipped starting scenario counts a Trigger as fired")
	}
}
