package harness

import (
	"context"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

func (a *App) WaitForMemoryEntry(text string) {
	a.T.Helper()
	a.WaitFor(func() bool {
		entries, err := a.Store.MemoryEntries(context.Background(), a.Game)
		if err != nil {
			return false
		}
		for _, e := range entries {
			if strings.Contains(e.WhatHappened, text) {
				return true
			}
		}
		return false
	})
}

func (a *App) WaitForSwipeMemoryEntry(msgID ident.MessageID, swipeIndex int, text string) {
	a.T.Helper()
	a.WaitFor(func() bool {
		entries, err := a.Store.MemoryEntries(context.Background(), a.Game)
		if err != nil {
			return false
		}
		for _, e := range entries {
			if e.OwningMessageID == msgID && e.OwningSwipeIndex == swipeIndex && strings.Contains(e.WhatHappened, text) {
				return true
			}
		}
		return false
	})
}
