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

// TwoRoomsSeed gives the World tower two Rooms, room_1 and room2, with the Persona's
// start in room_1. The names are "Room room_1" and "Room room2", or both "Hall" when
// sameName is true.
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

// PersonaSeed renames the Persona of the Game (amy) and gives it a background.
func PersonaSeed(name, background string) func(*ports.Shipped) {
	return func(s *ports.Shipped) {
		for i := range s.Personas {
			if s.Personas[i].Key == "amy" {
				s.Personas[i].Name, s.Personas[i].Scenario = name, background
			}
		}
	}
}

// QuantifierResult is the answer of a Quantifier that names the Characters present and, when
// destination is not empty, where the player went.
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

// RequestTexts are the requests that the model got for a kind of call ("narration" or
// "quantifier"), oldest first, each as its messages joined by a blank line.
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

// FirstRewriteIDs returns the first Rewrite request ID and its first Draft ID for msgID
// so tests can build POST forms without tripping fault-injected application reads.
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

// Replaces the state of the opening Message.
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
