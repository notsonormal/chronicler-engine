package harness

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func TwoRoomsSeed(sameName bool) func(*ports.Shipped) {
	return func(s *ports.Shipped) {
		names := [2]string{"Room room_1", "Room room2"}
		if sameName {
			names = [2]string{"Hall", "Hall"}
		}
		w := &s.Worlds[0]
		w.Map.Regions = []world.Region{{ID: "r1", Name: "Top", Rooms: []world.Room{
			{ID: "room_1", Name: names[0], Description: "The first room."},
			{ID: "room2", Name: names[1], Description: "The second room."},
		}}}
		w.Scenarios[0].StartingRoomID = "room_1"
	}
}

func PersonaSeed(name, background string) func(*ports.Shipped) {
	return func(s *ports.Shipped) {
		for i := range s.Personas {
			if s.Personas[i].Key == "amy" {
				s.Personas[i].Name, s.Personas[i].Scenario = name, background
			}
		}
	}
}

func QuantifierResult(destination, description string, present ...string) mock.Reply {
	if present == nil {
		present = []string{}
	}
	movement := map[string]any{"destination": nil}
	if destination != "" {
		movement["destination"] = destination
		if description != "" {
			movement["new_room_description"] = description
		}
	}
	raw, _ := json.Marshal(map[string]any{"characters_present": present, "movement": movement})
	return mock.Reply{Text: string(raw)}
}

func (a *App) RequestTexts(kind string) []string {
	var out []string
	for _, req := range a.Model.Requests() {
		if mock.KindOf(req) != kind {
			continue
		}
		out = append(out, RequestText(req))
	}
	return out
}

func RequestText(req ports.ModelRequest) string {
	parts := make([]string, len(req.Messages))
	for i, m := range req.Messages {
		parts[i] = m.Text
	}
	return strings.Join(parts, "\n\n")
}

func (a *App) Last() story.Row {
	a.T.Helper()
	rows := a.Rows()
	return rows[len(rows)-1]
}

// Reads Store directly so tests can build POST forms without tripping fault-injected application reads.
func (a *App) FirstRewriteIDs(msgID ident.MessageID) (ident.RequestID, ident.DraftID) {
	a.T.Helper()
	chats, err := a.Store.RewriteChats(context.Background(), a.Game)
	if err != nil {
		a.T.Fatal(err)
	}
	chat := chats[msgID]
	if len(chat.Requests) == 0 || len(chat.Requests[0].Drafts) == 0 {
		a.T.Fatalf("message %d has no rewrite draft: %+v", msgID, chat)
	}
	return chat.Requests[0].ID, chat.Requests[0].Drafts[0].ID
}

func (a *App) PutState(edit func(*story.SwipeState)) {
	a.T.Helper()
	opening := a.Rows()[0]
	state := opening.State
	state.AddedRooms = cloneAddedRooms(state.AddedRooms)
	state.CharactersPresent = slices.Clone(state.CharactersPresent)
	edit(&state)
	if err := a.Store.Update(context.Background(), a.Game, func(tx ports.GameTx) error {
		return tx.SaveSwipeState(opening.ID, state)
	}); err != nil {
		a.T.Fatal(err)
	}
}

func cloneAddedRooms(in map[ident.RoomID]story.AddedRoom) map[ident.RoomID]story.AddedRoom {
	out := make(map[ident.RoomID]story.AddedRoom, len(in))
	for id, room := range in {
		out[id] = room
	}
	return out
}
