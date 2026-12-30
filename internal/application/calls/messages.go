package calls

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

type GameFilter struct {
	All    bool
	GameID ident.GameID
}

// An absent parameter returns (nil, nil).
func ParseGameFilter(raw string, present bool) (*GameFilter, error) {
	if !present {
		return nil, nil
	}
	if raw == "all" {
		return &GameFilter{All: true}, nil
	}
	n, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || n == 0 {
		return nil, fmt.Errorf(`%w: llm_game %q is not "all" or the id of a Game`, errtext.ErrInvalidInput, raw)
	}
	return &GameFilter{GameID: ident.GameID(n)}, nil
}

func ResolveGameFilter(requested *GameFilter, activeGame *ident.GameID, knowsGame func(ident.GameID) bool) GameFilter {
	fallback := GameFilter{All: true}
	if activeGame != nil {
		fallback = GameFilter{GameID: *activeGame}
	}
	if requested == nil {
		return fallback
	}
	if requested.All {
		return GameFilter{All: true}
	}
	if knowsGame != nil && knowsGame(requested.GameID) {
		return *requested
	}
	return fallback
}

type MessageQuery struct {
	Filter     *GameFilter
	ActiveGame *ident.GameID
	Role       failure.Role
	FailedOnly bool
	Limit      int
}

// Matching messages are returned newest-first.
func ListMessages(ctx context.Context, store ports.Store, q MessageQuery) (GameFilter, []story.LLMMessage, error) {
	limit := q.Limit
	if limit <= 0 {
		limit = ports.DefaultLLMMessagesLimit
	}
	ids, err := store.ListAllGameIDs(ctx)
	if err != nil {
		return GameFilter{}, nil, err
	}
	known := make(map[ident.GameID]bool, len(ids))
	for _, id := range ids {
		known[id] = true
	}
	resolved := ResolveGameFilter(q.Filter, q.ActiveGame, func(id ident.GameID) bool {
		return known[id]
	})
	var gamePtr *ident.GameID
	if !resolved.All {
		gid := resolved.GameID
		gamePtr = &gid
	}
	if q.Role == "" && !q.FailedOnly {
		msgs, err := store.ListLLMMessages(ctx, gamePtr, limit)
		return resolved, msgs, err
	}
	all, err := store.ListAllLLMMessages(ctx)
	if err != nil {
		return GameFilter{}, nil, err
	}
	out := make([]story.LLMMessage, 0, min(limit, len(all)))
	for i := len(all) - 1; i >= 0 && len(out) < limit; i-- {
		m := all[i]
		if gamePtr != nil && (m.GameID == nil || *m.GameID != *gamePtr) {
			continue
		}
		if q.Role != "" && m.Role != q.Role {
			continue
		}
		if q.FailedOnly && m.Error == "" {
			continue
		}
		out = append(out, m)
	}
	return resolved, out, nil
}

// Returns ErrNotFound when the message is absent.
func MessageDetail(ctx context.Context, store ports.Store, id int64) (story.LLMMessage, error) {
	return store.LLMMessage(ctx, id)
}

func SentParts(rawRequest []byte) []ports.Message {
	if len(rawRequest) == 0 {
		return nil
	}
	var payload struct {
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(rawRequest, &payload); err != nil {
		return nil
	}
	var out []ports.Message
	for _, m := range payload.Messages {
		var role ports.ChatRole
		switch m.Role {
		case string(ports.RoleSystem):
			role = ports.RoleSystem
		case string(ports.RoleUser):
			role = ports.RoleUser
		case string(ports.RoleAssistant):
			role = ports.RoleAssistant
		default:
			continue
		}
		out = append(out, ports.Message{Role: role, Text: m.Content})
	}
	return out
}
