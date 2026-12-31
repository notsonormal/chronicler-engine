package catalogue

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// An empty WorldKey denotes a Free Persona.
type PersonaFormContext struct {
	WorldKey  ident.WorldKey
	WorldName string
	Persona   *world.Persona
}

// Personas writes each World Persona with an edit of her World, so Undo of the World covers her.
type Personas struct {
	worlds *Worlds
	store  ports.Store
}

func NewPersonas(worlds *Worlds) *Personas {
	return &Personas{worlds: worlds, store: worlds.store}
}

func (s *Personas) Get(ctx context.Context, key ident.PersonaKey) (world.Persona, error) {
	p, err := s.store.Persona(ctx, key)
	if errors.Is(err, errtext.ErrNotFound) {
		return world.Persona{}, personaNotFound(key)
	}
	return p, err
}

func (s *Personas) NewWorldContext(ctx context.Context, worldKey ident.WorldKey) (PersonaFormContext, error) {
	w, err := s.requireWorld(ctx, worldKey)
	if err != nil {
		return PersonaFormContext{}, err
	}
	return PersonaFormContext{WorldKey: w.Key, WorldName: w.Name}, nil
}

func (s *Personas) NewFreeContext() PersonaFormContext {
	return PersonaFormContext{}
}

func (s *Personas) EditWorldContext(ctx context.Context, worldKey ident.WorldKey, key ident.PersonaKey) (PersonaFormContext, error) {
	w, err := s.requireWorld(ctx, worldKey)
	if err != nil {
		return PersonaFormContext{}, err
	}
	p, err := s.requirePersonaInPlace(ctx, worldKey, key)
	if err != nil {
		return PersonaFormContext{}, err
	}
	return PersonaFormContext{WorldKey: w.Key, WorldName: w.Name, Persona: &p}, nil
}

func (s *Personas) EditFreeContext(ctx context.Context, key ident.PersonaKey) (PersonaFormContext, error) {
	p, err := s.requirePersonaInPlace(ctx, "", key)
	if err != nil {
		return PersonaFormContext{}, err
	}
	return PersonaFormContext{Persona: &p}, nil
}

func (s *Personas) CopyContext(ctx context.Context, sourceWorldKey ident.WorldKey, sourceKey ident.PersonaKey) (CopyContext, error) {
	var place CopyPlace
	if sourceWorldKey != "" {
		w, err := s.requireWorld(ctx, sourceWorldKey)
		if err != nil {
			return CopyContext{}, err
		}
		place = CopyPlace{IsWorld: true, WorldKey: w.Key, WorldName: w.Name}
	}
	source, err := s.requirePersonaInPlace(ctx, sourceWorldKey, sourceKey)
	if err != nil {
		return CopyContext{}, err
	}
	worlds, err := s.store.Worlds(ctx)
	if err != nil {
		return CopyContext{}, err
	}
	var targets []CopyTarget
	for _, w := range worlds {
		if w.Key != sourceWorldKey {
			targets = append(targets, CopyTarget{WorldKey: w.Key, Label: w.Name})
		}
	}
	if sourceWorldKey != "" {
		targets = append(targets, CopyTarget{Label: "Free Personas"})
	}
	return CopyContext{
		SourcePlace: place,
		SourceKey:   string(source.Key),
		SourceName:  source.Name,
		Targets:     targets,
	}, nil
}

func (s *Personas) Create(ctx context.Context, worldKey ident.WorldKey, card world.Persona, uploads PortraitUploads) (world.Persona, error) {
	var worldName string
	if worldKey != "" {
		w, err := s.requireWorld(ctx, worldKey)
		if err != nil {
			return world.Persona{}, err
		}
		worldName = w.Name
	}
	keyStr, err := world.ValidateCardKey(string(card.Key), "Persona")
	if err != nil {
		return world.Persona{}, invalid(err.Error())
	}
	key := ident.PersonaKey(keyStr)
	existing, err := s.store.Personas(ctx)
	if err != nil {
		return world.Persona{}, err
	}
	for _, p := range existing {
		if p.Key == key {
			return world.Persona{}, fmt.Errorf("%w: A Persona with key '%s' already exists", errtext.ErrDuplicateName, key)
		}
	}
	// The checks run before the uploads are stored, and again in the write of a World Persona.
	prepared, err := preparePersona(worldKey, worldName, existing, key, "", card)
	if err != nil {
		return world.Persona{}, err
	}
	inserted, err := verifyAndStorePortraits(ctx, s.store, &card.CardSheet, uploads)
	if err != nil {
		return world.Persona{}, err
	}
	if worldKey == "" {
		if prepared, err = preparePersona("", "", existing, key, "", card); err == nil {
			err = s.store.SavePersona(ctx, prepared)
		}
	} else {
		err = s.worlds.editContents(ctx, worldKey, func(c *world.Contents) error {
			if _, ok := c.Personas[key]; ok {
				return fmt.Errorf("%w: A Persona with key '%s' already exists", errtext.ErrDuplicateName, key)
			}
			var err error
			if prepared, err = preparePersona(worldKey, c.World.Name, c.PersonaList(), key, "", card); err != nil {
				return err
			}
			c.Personas[key] = prepared.CardSheet
			return nil
		})
	}
	if err != nil {
		gcImages(ctx, s.store, inserted)
		if errors.Is(err, errtext.ErrKeyReserved) {
			return world.Persona{}, fmt.Errorf("%w: Persona key '%s' was deleted and cannot be reused", errtext.ErrKeyReserved, key)
		}
		return world.Persona{}, mapUnknownImageError(card.CardSheet, err)
	}
	return prepared, nil
}

func (s *Personas) Copy(ctx context.Context, sourceWorldKey ident.WorldKey, sourceKey ident.PersonaKey, targetWorldKey ident.WorldKey) (world.Persona, error) {
	if sourceWorldKey != "" {
		if _, err := s.requireWorld(ctx, sourceWorldKey); err != nil {
			return world.Persona{}, err
		}
	}
	source, err := s.requirePersonaInPlace(ctx, sourceWorldKey, sourceKey)
	if err != nil {
		return world.Persona{}, err
	}
	var targetWorldName string
	if targetWorldKey != "" {
		tw, err := s.requireWorld(ctx, targetWorldKey)
		if err != nil {
			return world.Persona{}, err
		}
		targetWorldName = tw.Name
	}
	if sourceWorldKey == targetWorldKey {
		return world.Persona{}, invalid("A Persona cannot be copied into her own place")
	}
	existing, err := s.store.Personas(ctx)
	if err != nil {
		return world.Persona{}, err
	}
	taken := make(map[string]bool, len(existing))
	for _, p := range existing {
		taken[string(p.Key)] = true
	}
	reserved := map[string]bool{}
	for {
		key, err := ChooseCopyKey(string(source.Key), AlwaysSuffix, func(candidate string) (bool, error) {
			return taken[candidate] || reserved[candidate], nil
		})
		if err != nil {
			return world.Persona{}, err
		}
		card := source
		card.Key = ident.PersonaKey(key)
		var prepared world.Persona
		if targetWorldKey == "" {
			if prepared, err = preparePersona("", "", existing, card.Key, "", card); err != nil {
				return world.Persona{}, err
			}
			err = s.store.SavePersona(ctx, prepared)
		} else {
			err = s.worlds.editContents(ctx, targetWorldKey, func(c *world.Contents) error {
				var err error
				if prepared, err = preparePersona(targetWorldKey, targetWorldName, c.PersonaList(), card.Key, "", card); err != nil {
					return err
				}
				c.Personas[card.Key] = prepared.CardSheet
				return nil
			})
		}
		if errors.Is(err, errtext.ErrKeyReserved) {
			reserved[key] = true
			continue
		}
		if err != nil {
			return world.Persona{}, mapUnknownImageError(card.CardSheet, err)
		}
		return prepared, nil
	}
}

func (s *Personas) Update(ctx context.Context, worldKey ident.WorldKey, key ident.PersonaKey, card world.Persona, uploads PortraitUploads) (world.Persona, error) {
	var worldName string
	if worldKey != "" {
		w, err := s.requireWorld(ctx, worldKey)
		if err != nil {
			return world.Persona{}, err
		}
		worldName = w.Name
	}
	existing, err := s.store.Personas(ctx)
	if err != nil {
		return world.Persona{}, err
	}
	// The checks run before the uploads are stored, and again in the write.
	prepared, err := preparePersona(worldKey, worldName, existing, key, key, card)
	if err != nil {
		return world.Persona{}, err
	}
	inserted, err := verifyAndStorePortraits(ctx, s.store, &card.CardSheet, uploads)
	if err != nil {
		return world.Persona{}, err
	}
	if worldKey == "" {
		if prepared, err = preparePersona("", "", existing, key, key, card); err == nil {
			err = s.store.SavePersona(ctx, prepared)
		}
	} else {
		err = s.worlds.editContents(ctx, worldKey, func(c *world.Contents) error {
			var err error
			if prepared, err = preparePersona(worldKey, c.World.Name, c.PersonaList(), key, key, card); err != nil {
				return err
			}
			c.Personas[key] = prepared.CardSheet
			return nil
		})
	}
	if err != nil {
		gcImages(ctx, s.store, inserted)
		return world.Persona{}, mapUnknownImageError(card.CardSheet, err)
	}
	return prepared, nil
}

// When Games still use the Persona, the returned error wraps errtext.ErrInUse and names those
// Games.
func (s *Personas) Delete(ctx context.Context, worldKey ident.WorldKey, key ident.PersonaKey) error {
	if worldKey != "" {
		if _, err := s.requireWorld(ctx, worldKey); err != nil {
			return err
		}
	}
	if _, err := s.requirePersonaInPlace(ctx, worldKey, key); err != nil {
		return err
	}
	var err error
	if worldKey == "" {
		err = s.store.DeletePersona(ctx, key)
	} else {
		err = s.worlds.editContents(ctx, worldKey, func(c *world.Contents) error {
			if _, ok := c.Personas[key]; !ok {
				return personaNotFound(key)
			}
			delete(c.Personas, key)
			return nil
		})
	}
	if errors.Is(err, errtext.ErrNotFound) {
		return personaNotFound(key)
	}
	if errors.Is(err, errtext.ErrInUse) {
		return personaInUse(ctx, s.store, key, err)
	}
	return err
}

// personaInUse names the Games that keep a Persona from being deleted. Without such a Game it
// gives err back.
func personaInUse(ctx context.Context, store ports.Store, key ident.PersonaKey, err error) error {
	names, nerr := gameNamesUsingPersona(ctx, store, key)
	if nerr != nil {
		return nerr
	}
	if len(names) > 0 {
		return fmt.Errorf("%w: %s", errtext.ErrInUse, personaHasGamesMessage(names))
	}
	return err
}

func gameNamesUsingPersona(ctx context.Context, store ports.Store, key ident.PersonaKey) ([]string, error) {
	ids, err := store.ListAllGameIDs(ctx)
	if err != nil {
		return nil, err
	}
	var games []story.Game
	for _, id := range ids {
		g, err := store.Game(ctx, id)
		if err != nil {
			return nil, err
		}
		if g.PersonaKey == key {
			games = append(games, g)
		}
	}
	sort.Slice(games, func(i, j int) bool {
		if !games[i].UpdatedAt.Equal(games[j].UpdatedAt) {
			return games[i].UpdatedAt.After(games[j].UpdatedAt)
		}
		return games[i].ID > games[j].ID
	})
	names := make([]string, len(games))
	for i, g := range games {
		names[i] = g.DisplayName
	}
	return names, nil
}

func personaHasGamesMessage(gameNames []string) string {
	count := len(gameNames)
	gamesWord, pronoun := "Games", "those Games"
	if count == 1 {
		gamesWord, pronoun = "Game", "that Game"
	}
	return fmt.Sprintf("Cannot delete Persona used by %d %s: %s. Delete or reset %s first.",
		count, gamesWord, strings.Join(gameNames, ", "), pronoun)
}

func (s *Personas) requireWorld(ctx context.Context, key ident.WorldKey) (world.World, error) {
	w, err := s.store.World(ctx, key)
	if errors.Is(err, errtext.ErrNotFound) {
		return world.World{}, worldNotFound(key)
	}
	return w, err
}

func (s *Personas) requirePersonaInPlace(ctx context.Context, worldKey ident.WorldKey, key ident.PersonaKey) (world.Persona, error) {
	p, err := s.store.Persona(ctx, key)
	if errors.Is(err, errtext.ErrNotFound) || (err == nil && p.WorldKey != worldKey) {
		return world.Persona{}, personaNotFound(key)
	}
	return p, err
}

func preparePersona(worldKey ident.WorldKey, worldName string, existing []world.Persona, key, exceptKey ident.PersonaKey, card world.Persona) (world.Persona, error) {
	if exceptKey != "" {
		found := false
		for _, p := range existing {
			if p.Key == exceptKey && p.WorldKey == worldKey {
				found = true
				break
			}
		}
		if !found {
			return world.Persona{}, personaNotFound(exceptKey)
		}
	}
	samePlace := make([]world.NamedCard, 0, len(existing))
	for _, p := range existing {
		if p.WorldKey == worldKey {
			samePlace = append(samePlace, world.NamedCard{Key: string(p.Key), Name: p.Name})
		}
	}
	sheet, err := world.PrepareCardSheet(string(exceptKey), card.CardSheet, samePlace, "Persona", world.CardScopePhrase(worldName))
	if err != nil {
		return world.Persona{}, mapPrepareError(err)
	}
	card.Key = key
	card.WorldKey = worldKey
	card.CardSheet = sheet
	return card, nil
}
