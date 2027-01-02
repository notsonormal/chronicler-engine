package worldeditor

import (
	"context"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// Head is what the head of every screen of the editor shows.
type Head struct {
	Key     ident.WorldKey
	Name    string
	CanUndo bool
	CanRedo bool
	Tally   Tally
	// Games are the Games that are played in the World, which an edit reaches.
	Games int
}

func (r *Reader) head(ctx context.Context, c world.Contents) (Head, error) {
	undo, redo, err := r.worlds.Steps(ctx, c.World.Key)
	if err != nil {
		return Head{}, err
	}
	games, err := r.worlds.GamesPerWorld(ctx)
	if err != nil {
		return Head{}, err
	}
	return Head{
		Key: c.World.Key, Name: c.World.Name, CanUndo: undo, CanRedo: redo,
		Tally: checked(c).Tally, Games: games[c.World.Key],
	}, nil
}
