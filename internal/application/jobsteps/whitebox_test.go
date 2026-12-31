package jobsteps

import (
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

func TestActiveSwipeStateBoundsCheck(t *testing.T) {
	t.Parallel()
	if _, ok := activeSwipeState(story.Message{ActiveSwipeIndex: -1, Swipes: []story.Swipe{{}}}); ok {
		t.Fatal("expected false for negative ActiveSwipeIndex")
	}
	if _, ok := activeSwipeState(story.Message{ActiveSwipeIndex: 1, Swipes: []story.Swipe{{}}}); ok {
		t.Fatal("expected false for out-of-range ActiveSwipeIndex")
	}
	if _, ok := activeSwipeState(story.Message{ActiveSwipeIndex: 0}); ok {
		t.Fatal("expected false for empty Swipes")
	}
	if _, ok := activeSwipeState(story.Message{ActiveSwipeIndex: 0, Swipes: []story.Swipe{{}}}); !ok {
		t.Fatal("expected true for valid ActiveSwipeIndex")
	}
}
