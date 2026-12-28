package views

import (
	"context"
	"errors"
	"fmt"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

// DraftArrows describes the Draft pagination controls on the last Rewrite request.
// A nil Next sends POST /rewrite/new-draft to ask for another Draft.
type DraftArrows struct {
	Previous *ident.DraftID
	Next     *ident.DraftID
	Counter  string
}

// DraftView is the shown Draft of one Rewrite request together with its inline word diff.
// Shortened marks a Draft of an earlier request, which the panel shortens until opened.
type DraftView struct {
	ID        ident.DraftID
	Text      string
	Used      bool
	Shortened bool
	Changes   []WordRun
}

// RequestView is one player request row inside the Rewrite panel.
type RequestView struct {
	ID       ident.RequestID
	Text     string
	Draft    *DraftView
	Arrows   *DraftArrows
	Writing  bool
	NoDraft  bool
	TryAgain bool
}

// RewritePanel is the read model of the `rewrite-panel` screen part.
// When the active Game's story no longer holds the named Message, the panel shows its last Message.
// Found is false only when the active Game has no story.
type RewritePanel struct {
	Found       bool
	MessageID   ident.MessageID
	CurrentText string
	// Swipe is the active Swipe number, 1-based, and SwipeCount is the Message's Swipe count.
	Swipe      int
	SwipeCount int
	Requests   []RequestView
	Busy       bool
}

// RewritePanel builds the Rewrite chat view for one Message of a Game.
func (r *Reader) RewritePanel(ctx context.Context, gameID ident.GameID, messageID ident.MessageID) (RewritePanel, error) {
	msgs, err := r.store.Story(ctx, gameID)
	if errors.Is(err, errtext.ErrNotFound) {
		return RewritePanel{}, nil
	}
	if err != nil {
		return RewritePanel{}, err
	}
	if len(msgs) == 0 {
		return RewritePanel{}, nil
	}
	var target *story.Message
	for i := range msgs {
		if msgs[i].ID == messageID {
			target = &msgs[i]
			break
		}
	}
	if target == nil {
		target = &msgs[len(msgs)-1]
		messageID = target.ID
	}
	chats, err := r.store.RewriteChats(ctx, gameID)
	if err != nil && !errors.Is(err, errtext.ErrNotFound) {
		return RewritePanel{}, err
	}
	chat := chats[messageID]
	currentText := activeSwipe(*target).Text
	isLast := len(msgs) > 0 && msgs[len(msgs)-1].ID == messageID
	st := r.status(ctx, gameID)
	writingPanel := isLast && st.Busy && st.Draft

	requests := make([]RequestView, 0, len(chat.Requests))
	lastIdx := len(chat.Requests) - 1
	revised := currentText
	for i, req := range chat.Requests {
		isLastReq := i == lastIdx
		writing := isLastReq && writingPanel
		noDraft := len(req.Drafts) == 0 && !writing
		rv := RequestView{
			ID:       req.ID,
			Text:     req.Text,
			Writing:  writing,
			NoDraft:  noDraft,
			TryAgain: noDraft && isLastReq,
		}
		if req.ShownDraft >= 0 && req.ShownDraft < len(req.Drafts) {
			shown := req.Drafts[req.ShownDraft]
			rv.Draft = &DraftView{
				ID:        shown.ID,
				Text:      shown.Text,
				Used:      shown.Used,
				Shortened: !isLastReq,
				Changes:   DraftChangesBetween(revised, shown.Text),
			}
			revised = shown.Text
			if isLastReq {
				arrows := DraftArrows{
					Counter: fmt.Sprintf("%d / %d", req.ShownDraft+1, len(req.Drafts)),
				}
				if req.ShownDraft > 0 {
					prev := req.Drafts[req.ShownDraft-1].ID
					arrows.Previous = &prev
				}
				if req.ShownDraft+1 < len(req.Drafts) {
					next := req.Drafts[req.ShownDraft+1].ID
					arrows.Next = &next
				}
				rv.Arrows = &arrows
			}
		}
		requests = append(requests, rv)
	}
	return RewritePanel{
		Found:       true,
		MessageID:   messageID,
		CurrentText: currentText,
		Swipe:       target.ActiveSwipeIndex + 1,
		SwipeCount:  len(target.Swipes),
		Requests:    requests,
		Busy:        st.Busy,
	}, nil
}
