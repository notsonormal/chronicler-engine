package harness

import (
	"context"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

// LegacyRewriteChat supports scenario files outside the rewrite slice until they convert.
func (a *App) LegacyRewriteChat(msgID ident.MessageID) story.RewriteChat {
	a.T.Helper()
	chats, err := a.Store.RewriteChats(context.Background(), a.Game)
	if err != nil {
		a.T.Fatal(err)
	}
	return chats[msgID]
}

// LegacyMessage supports scenario files outside the rewrite slice until they convert.
func (a *App) LegacyMessage(msgID ident.MessageID) story.Message {
	a.T.Helper()
	msgs, err := a.Store.Story(context.Background(), a.Game)
	if err != nil {
		a.T.Fatal(err)
	}
	for _, m := range msgs {
		if m.ID == msgID {
			return m
		}
	}
	a.T.Fatalf("message %d not found in %+v", msgID, msgs)
	return story.Message{}
}
