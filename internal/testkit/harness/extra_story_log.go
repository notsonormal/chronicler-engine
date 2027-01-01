package harness

import (
	"context"
	"strconv"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

// StoryOf makes the story of the App's Game hold exactly total Messages, by saving texts
// through the store. The opening is Message 1. Every later Message holds the text
// "Message N" (N is its position) and the state of the opening.
func (a *App) StoryOf(total int) {
	a.T.Helper()
	ctx := context.Background()
	msgs, err := a.Store.Story(ctx, a.Game)
	if err != nil {
		a.T.Fatal(err)
	}
	if len(msgs) > total || len(msgs) == 0 {
		a.T.Fatalf("the story holds %d Messages already", len(msgs))
	}
	state, now := msgs[0].Swipes[msgs[0].ActiveSwipeIndex].State, msgs[0].Timestamp
	var batch []story.NewMessage
	for n := len(msgs) + 1; n <= total; {
		if n < total {
			batch = append(batch,
				story.NewMessage{Kind: story.MessageTypedInput, Timestamp: now, Swipe: story.NewSwipe{Text: "Message " + strconv.Itoa(n), State: state}},
				story.NewMessage{Kind: story.MessageNarration, Timestamp: now, Swipe: story.NewSwipe{Text: "Message " + strconv.Itoa(n+1), State: state}},
			)
			n += 2
		} else {
			batch = append(batch,
				story.NewMessage{Kind: story.MessageNarration, Timestamp: now, Swipe: story.NewSwipe{Text: "Message " + strconv.Itoa(n), State: state}},
			)
			n++
		}
	}
	if len(batch) == 0 {
		return
	}
	if err := a.Store.Update(ctx, a.Game, func(tx ports.GameTx) error {
		_, err := tx.SaveText(batch...)
		return err
	}); err != nil {
		a.T.Fatal(err)
	}
}

// OpeningSwipeTexts returns every swipe text of the opening Message for property-test invariants.
func (a *App) OpeningSwipeTexts() []string {
	a.T.Helper()
	msgs, err := a.Store.Story(context.Background(), a.Game)
	if err != nil {
		a.T.Fatal(err)
	}
	if len(msgs) == 0 {
		return nil
	}
	texts := make([]string, len(msgs[0].Swipes))
	for i, sw := range msgs[0].Swipes {
		texts[i] = sw.Text
	}
	return texts
}
