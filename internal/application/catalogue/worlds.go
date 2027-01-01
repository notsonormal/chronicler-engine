package catalogue

import (
	"context"
	"errors"
	"fmt"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type WorldDetails struct {
	World      world.World
	Characters []world.Character
}

type Worlds struct {
	store        ports.Store
	codec        WorldFileCodec
	staticImages StaticImageReader
}

func NewWorlds(store ports.Store) *Worlds {
	return &Worlds{store: store}
}

func (s *Worlds) WithWorldFiles(codec WorldFileCodec, staticImages StaticImageReader) *Worlds {
	s.codec = codec
	s.staticImages = staticImages
	return s
}

func (s *Worlds) ListDetails(ctx context.Context) ([]WorldDetails, error) {
	worlds, err := s.store.Worlds(ctx)
	if err != nil {
		return nil, err
	}
	details := make([]WorldDetails, 0, len(worlds))
	for _, w := range worlds {
		chars, err := s.store.Characters(ctx, w.Key)
		if errors.Is(err, errtext.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		details = append(details, WorldDetails{World: w, Characters: chars})
	}
	return details, nil
}

func (s *Worlds) Get(ctx context.Context, key ident.WorldKey) (world.World, error) {
	w, err := s.store.World(ctx, key)
	if errors.Is(err, errtext.ErrNotFound) {
		return world.World{}, worldNotFound(key)
	}
	return w, err
}

func (s *Worlds) Details(ctx context.Context, key ident.WorldKey) (WorldDetails, error) {
	w, err := s.Get(ctx, key)
	if err != nil {
		return WorldDetails{}, err
	}
	chars, err := s.store.Characters(ctx, w.Key)
	if err != nil {
		return WorldDetails{}, err
	}
	return WorldDetails{World: w, Characters: chars}, nil
}

// ReplaceMap puts m in the place of the map of the World.
func (s *Worlds) ReplaceMap(ctx context.Context, key ident.WorldKey, m world.Map) error {
	return s.edit(ctx, key, func(w *world.World) error {
		w.Map = m
		return nil
	})
}

// EditSettings saves the fields of the World settings that edit holds. roomImage is a picture
// chosen from the person's files for the Default Room Image, and nil when there is none.
func (s *Worlds) EditSettings(ctx context.Context, key ident.WorldKey, edit world.SettingsEdit, roomImage *PortraitUpload) (world.AlsoChanged, error) {
	none := world.AlsoChanged{}
	var image *world.Image
	if roomImage != nil {
		img, err := IntakeImage(roomImage.Data, "Default Room Image")
		if err != nil {
			return none, err
		}
		path := PathFor(img.Hash)
		image, edit.DefaultRoomImage = &img, &path
	}
	also, err := s.fitSystemPreset(ctx, key, &edit)
	if err != nil {
		return none, err
	}
	err = s.editContents(ctx, key, func(c *world.Contents) error {
		if image != nil {
			c.NewImages = append(c.NewImages, *image)
		}
		return refused(c.World.EditSettings(edit))
	})
	if err != nil {
		return none, err
	}
	return also, nil
}

// fitSystemPreset keeps the World's own System preset one that its Narrator Mode allows. A chosen
// preset must be one. A change of the Mode takes away a preset that does not allow the new Mode.
func (s *Worlds) fitSystemPreset(ctx context.Context, key ident.WorldKey, edit *world.SettingsEdit) (world.AlsoChanged, error) {
	also := world.AlsoChanged{}
	if edit.SystemPreset == nil && edit.NarratorMode == nil {
		return also, nil
	}
	current, err := s.Get(ctx, key)
	if err != nil {
		return also, err
	}
	mode, id := current.NarratorMode, current.SystemPreset
	if edit.NarratorMode != nil {
		mode = *edit.NarratorMode
	}
	if edit.SystemPreset != nil {
		id = *edit.SystemPreset
	}
	if mode == current.NarratorMode && id == current.SystemPreset {
		return also, nil
	}
	if edit.SystemPreset == nil && id != "" {
		p, err := s.store.Preset(ctx, id)
		if err == nil && !p.Allows(mode) {
			edit.SystemPreset, also.SystemPreset = new(ident.PresetID), true
			return also, nil
		}
	}
	return also, s.checkSystemPreset(ctx, id, mode)
}

func (s *Worlds) checkSystemPreset(ctx context.Context, id ident.PresetID, mode world.NarratorMode) error {
	if id == "" {
		return nil
	}
	p, err := s.store.Preset(ctx, id)
	if errors.Is(err, errtext.ErrNotFound) {
		return fmt.Errorf("%w: Preset not found: %s", errtext.ErrInvalidInput, id)
	}
	if err != nil {
		return err
	}
	return p.CheckSlot(preset.System, mode)
}

func (s *Worlds) Delete(ctx context.Context, key ident.WorldKey) error {
	err := s.store.DeleteWorld(ctx, key)
	if err == nil || errors.Is(err, errtext.ErrNotFound) {
		return nil
	}
	if errors.Is(err, errtext.ErrInUse) {
		counts, cerr := s.GamesPerWorld(ctx)
		if cerr != nil {
			return cerr
		}
		n := counts[key]
		noun := "games"
		if n == 1 {
			noun = "game"
		}
		return fmt.Errorf("%w: Cannot delete world with %d %s", errtext.ErrInUse, n, noun)
	}
	return err
}

func (s *Worlds) GamesPerWorld(ctx context.Context) (map[ident.WorldKey]int, error) {
	ids, err := s.store.ListAllGameIDs(ctx)
	if err != nil {
		return nil, err
	}
	counts := make(map[ident.WorldKey]int)
	for _, id := range ids {
		g, err := s.store.Game(ctx, id)
		if err != nil {
			return nil, err
		}
		counts[g.WorldKey]++
	}
	return counts, nil
}
