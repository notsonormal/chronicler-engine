package catalogue

import (
	"context"
	"errors"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// changeContents runs an edit of one part of a World, and says what else it changed.
func (s *Worlds) changeContents(
	ctx context.Context, key ident.WorldKey, change func(*world.Contents) (world.AlsoChanged, error),
) (world.AlsoChanged, error) {
	var changes world.AlsoChanged
	err := s.editContents(ctx, key, func(c *world.Contents) error {
		var err error
		changes, err = change(c)
		return refused(err)
	})
	if err != nil {
		return world.AlsoChanged{}, err
	}
	return changes, nil
}

func (s *Worlds) changeWorld(
	ctx context.Context, key ident.WorldKey, change func(*world.World) (world.AlsoChanged, error),
) (world.AlsoChanged, error) {
	return s.changeContents(ctx, key, func(c *world.Contents) (world.AlsoChanged, error) { return change(&c.World) })
}

// addPart runs an edit that puts a new part into a World, and gives the key of the part.
func addPart[K ~string](ctx context.Context, s *Worlds, key ident.WorldKey, add func(*world.Contents, string) (K, error)) (K, error) {
	tag := newKeyTag()
	var added K
	err := s.editContents(ctx, key, func(c *world.Contents) (err error) {
		added, err = add(c, tag)
		return refused(err)
	})
	if err != nil {
		return "", err
	}
	return added, nil
}

func (s *Worlds) AddRoom(ctx context.Context, key ident.WorldKey, region ident.RegionID, name string) (ident.RoomID, error) {
	return addPart(ctx, s, key, func(c *world.Contents, tag string) (ident.RoomID, error) {
		return c.World.AddRoom(region, name, tag)
	})
}

// AddRoomBeside adds a Room with an exit on a side of another one, and the way back, in one write.
func (s *Worlds) AddRoomBeside(ctx context.Context, key ident.WorldKey, from ident.RoomID, side, name string) (ident.RoomID, error) {
	return addPart(ctx, s, key, func(c *world.Contents, tag string) (ident.RoomID, error) {
		id, _, err := c.World.AddRoomBeside(from, side, name, tag)
		return id, err
	})
}

// SetRoomImage saves the image of a Room: the uploaded file, or else path, which is "" for none.
func (s *Worlds) SetRoomImage(ctx context.Context, key ident.WorldKey, id ident.RoomID, path string, upload *PortraitUpload) error {
	var image *world.Image
	if upload != nil {
		img, err := IntakeImage(upload.Data, "Image of a Room")
		if err != nil {
			return err
		}
		image, path = &img, PathFor(img.Hash)
	}
	return s.editContents(ctx, key, func(c *world.Contents) error {
		if image != nil {
			c.NewImages = append(c.NewImages, *image)
		}
		_, err := c.World.EditRoom(id, world.RoomEdit{ImagePath: &path})
		return refused(err)
	})
}

func (s *Worlds) EditRoom(ctx context.Context, key ident.WorldKey, id ident.RoomID, edit world.RoomEdit) (world.AlsoChanged, error) {
	return s.changeWorld(ctx, key, func(w *world.World) (world.AlsoChanged, error) { return w.EditRoom(id, edit) })
}

// DeleteRoom is refused with errtext.ErrInUse while a Game stands in the Room.
func (s *Worlds) DeleteRoom(ctx context.Context, key ident.WorldKey, id ident.RoomID) (world.AlsoChanged, error) {
	return s.changeWorld(ctx, key, func(w *world.World) (world.AlsoChanged, error) { return w.DeleteRoom(id) })
}

func (s *Worlds) AddRegion(ctx context.Context, key ident.WorldKey, name string) (ident.RegionID, error) {
	return addPart(ctx, s, key, func(c *world.Contents, tag string) (ident.RegionID, error) {
		return c.World.AddRegion(name, tag)
	})
}

func (s *Worlds) EditRegion(ctx context.Context, key ident.WorldKey, id ident.RegionID, edit world.RegionEdit) (world.AlsoChanged, error) {
	return s.changeWorld(ctx, key, func(w *world.World) (world.AlsoChanged, error) { return w.EditRegion(id, edit) })
}

func (s *Worlds) DeleteRegion(ctx context.Context, key ident.WorldKey, id ident.RegionID) (world.AlsoChanged, error) {
	return s.changeWorld(ctx, key, func(w *world.World) (world.AlsoChanged, error) { return w.DeleteRegion(id) })
}

func (s *Worlds) AddScenario(ctx context.Context, key ident.WorldKey, name string, room ident.RoomID) (ident.ScenarioID, error) {
	return addPart(ctx, s, key, func(c *world.Contents, tag string) (ident.ScenarioID, error) {
		return c.World.AddScenario(name, room, tag)
	})
}

func (s *Worlds) EditScenario(ctx context.Context, key ident.WorldKey, id ident.ScenarioID, edit world.ScenarioEdit) (world.AlsoChanged, error) {
	return s.changeContents(ctx, key, func(c *world.Contents) (world.AlsoChanged, error) {
		return c.World.EditScenario(id, edit, c.CharacterList())
	})
}

func (s *Worlds) DeleteScenario(ctx context.Context, key ident.WorldKey, id ident.ScenarioID) (world.AlsoChanged, error) {
	return s.changeWorld(ctx, key, func(w *world.World) (world.AlsoChanged, error) { return w.DeleteScenario(id) })
}

func (s *Worlds) AddLoreEntry(ctx context.Context, key ident.WorldKey, name string) (ident.LoreKey, error) {
	return addPart(ctx, s, key, func(c *world.Contents, tag string) (ident.LoreKey, error) {
		return c.World.AddLoreEntry(name, tag)
	})
}

func (s *Worlds) EditLoreEntry(ctx context.Context, key ident.WorldKey, lore ident.LoreKey, edit world.LoreEdit) (world.AlsoChanged, error) {
	return s.changeWorld(ctx, key, func(w *world.World) (world.AlsoChanged, error) { return w.EditLoreEntry(lore, edit) })
}

func (s *Worlds) DeleteLoreEntry(ctx context.Context, key ident.WorldKey, lore ident.LoreKey) (world.AlsoChanged, error) {
	return s.changeWorld(ctx, key, func(w *world.World) (world.AlsoChanged, error) { return w.DeleteLoreEntry(lore) })
}

// editCard runs the edit of one card, with the portraits that were uploaded for it. An upload takes
// the place of the picture that edit names for its slot.
func editCard(
	ctx context.Context, s *Worlds, key ident.WorldKey, edit *world.CardEdit, uploads PortraitUploads,
	change func(*world.Contents) (world.AlsoChanged, error),
) (world.AlsoChanged, error) {
	var uploaded world.CardSheet
	images, err := uploads.AttachTo(&uploaded)
	if err != nil {
		return world.AlsoChanged{}, err
	}
	if uploaded.ProfileImage != "" {
		edit.ProfileImage = &uploaded.ProfileImage
	}
	if uploaded.HeadshotImage != "" {
		edit.HeadshotImage = &uploaded.HeadshotImage
	}
	changes, err := s.changeContents(ctx, key, func(c *world.Contents) (world.AlsoChanged, error) {
		c.NewImages = images
		return change(c)
	})
	if err != nil {
		var named world.CardSheet
		if edit.ProfileImage != nil {
			named.ProfileImage = *edit.ProfileImage
		}
		if edit.HeadshotImage != nil {
			named.HeadshotImage = *edit.HeadshotImage
		}
		return world.AlsoChanged{}, mapUnknownImageError(named, err)
	}
	return changes, nil
}

// QuickSetup makes a new World from the form, in one write, and gives its key.
func (s *Worlds) QuickSetup(ctx context.Context, form world.QuickSetup) (ident.WorldKey, error) {
	for {
		c, err := form.NewContents(newKeyTag)
		if err != nil {
			var field *world.FieldError
			if errors.As(err, &field) {
				return "", &world.FieldError{Field: field.Field, Err: refused(field.Err)}
			}
			return "", refused(err)
		}
		err = s.store.ImportWorld(ctx, ports.WorldImport{World: c.World, Characters: c.CharacterList(), Personas: c.PersonaList()})
		// A key of the World or of the Persona that is taken, or was deleted, asks for other tags.
		var taken *ports.ImportCollisionError
		if errors.As(err, &taken) && (taken.Record == failure.RecordWorld || taken.Record == failure.RecordPersona) {
			continue
		}
		if err != nil {
			return "", err
		}
		return c.World.Key, nil
	}
}
