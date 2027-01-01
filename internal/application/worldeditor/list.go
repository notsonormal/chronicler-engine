package worldeditor

import (
	"context"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type List struct {
	Worlds       []ListedWorld
	FreePersonas []Card
}

type ListedWorld struct {
	Key         ident.WorldKey
	Name        string
	Description string
	Games       int
}

// List gives the Worlds and the Free Personas, each by name.
func (r *Reader) List(ctx context.Context) (List, error) {
	details, err := r.worlds.ListDetails(ctx)
	if err != nil {
		return List{}, err
	}
	games, err := r.worlds.GamesPerWorld(ctx)
	if err != nil {
		return List{}, err
	}
	personas, err := r.store.Personas(ctx)
	if err != nil {
		return List{}, err
	}
	var list List
	for _, d := range details {
		list.Worlds = append(list.Worlds, ListedWorld{
			Key: d.World.Key, Name: d.World.Name, Description: d.World.Description, Games: games[d.World.Key],
		})
	}
	world.SortByNameThenKey(list.Worlds, func(w ListedWorld) (string, string) { return w.Name, string(w.Key) })
	for _, p := range personas {
		if p.IsFree() {
			list.FreePersonas = append(list.FreePersonas, cardOf(string(p.Key), p.CardSheet))
		}
	}
	world.SortByNameThenKey(list.FreePersonas, func(c Card) (string, string) { return c.Name, c.Key })
	return list, nil
}
