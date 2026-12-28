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

// PersonaFormContext supplies the Persona create/edit dialog.
// An empty WorldKey denotes a Free Persona.
type PersonaFormContext struct {
	WorldKey  ident.WorldKey
	WorldName string
	Persona   *world.Persona
}

// Personas reads and mutates World Personas and Free Personas over ports.Store.
type Personas struct {
	store ports.Store
}

// NewPersonas constructs a Personas catalogue service backed by store.
func NewPersonas(store ports.Store) *Personas {
	return &Personas{store: store}
}

// Get returns a visible Persona by key.
func (s *Personas) Get(ctx context.Context, key ident.PersonaKey) (world.Persona, error) {
	p, err := s.store.Persona(ctx, key)
	if errors.Is(err, errtext.ErrNotFound) {
		return world.Persona{}, personaNotFound(key)
	}
	return p, err
}

// NewWorldContext loads the form context for a new World Persona in worldKey.
func (s *Personas) NewWorldContext(ctx context.Context, worldKey ident.WorldKey) (PersonaFormContext, error) {
	w, err := s.requireWorld(ctx, worldKey)
	if err != nil {
		return PersonaFormContext{}, err
	}
	return PersonaFormContext{WorldKey: w.Key, WorldName: w.Name}, nil
}

// NewFreeContext returns the form context for a new Free Persona.
func (s *Personas) NewFreeContext() PersonaFormContext {
	return PersonaFormContext{}
}

// EditWorldContext loads the form context for editing a World Persona in worldKey.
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

// EditFreeContext loads the form context for editing a Free Persona.
func (s *Personas) EditFreeContext(ctx context.Context, key ident.PersonaKey) (PersonaFormContext, error) {
	p, err := s.requirePersonaInPlace(ctx, "", key)
	if err != nil {
		return PersonaFormContext{}, err
	}
	return PersonaFormContext{Persona: &p}, nil
}

// CopyContext lists the destinations that sourceKey may be copied into.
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

// Create validates and saves a new Persona in worldKey (empty for Free Personas) along with any uploaded portrait files.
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
	prepared, err := preparePersona(worldKey, worldName, existing, key, "", card)
	if err != nil {
		return world.Persona{}, err
	}
	inserted, err := verifyAndStorePortraits(ctx, s.store, &prepared.CardSheet, uploads)
	if err != nil {
		return world.Persona{}, err
	}
	if err := s.store.SavePersona(ctx, prepared); err != nil {
		gcImages(ctx, s.store, inserted)
		if errors.Is(err, errtext.ErrKeyReserved) {
			return world.Persona{}, fmt.Errorf("%w: Persona key '%s' was deleted and cannot be reused", errtext.ErrKeyReserved, key)
		}
		return world.Persona{}, mapUnknownImageError(prepared.CardSheet, err)
	}
	return prepared, nil
}

// Copy clones a Persona into another World or Free Personas, always adding a numeric suffix
// and skipping keys reserved by deleted shipped Personas.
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
		prepared, err := preparePersona(targetWorldKey, targetWorldName, existing, card.Key, "", card)
		if err != nil {
			return world.Persona{}, err
		}
		if err := s.store.SavePersona(ctx, prepared); err != nil {
			if errors.Is(err, errtext.ErrKeyReserved) {
				reserved[key] = true
				continue
			}
			return world.Persona{}, err
		}
		return prepared, nil
	}
}

// Update validates and replaces an existing Persona in worldKey (empty for Free Personas)
// along with any uploaded portrait files.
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
	prepared, err := preparePersona(worldKey, worldName, existing, key, key, card)
	if err != nil {
		return world.Persona{}, err
	}
	inserted, err := verifyAndStorePortraits(ctx, s.store, &prepared.CardSheet, uploads)
	if err != nil {
		return world.Persona{}, err
	}
	if err := s.store.SavePersona(ctx, prepared); err != nil {
		gcImages(ctx, s.store, inserted)
		return world.Persona{}, mapUnknownImageError(prepared.CardSheet, err)
	}
	return prepared, nil
}

// Delete removes Persona key when it belongs to worldKey (empty for Free Personas).
// When Games still use the Persona, the returned error wraps errtext.ErrInUse and names those Games.
func (s *Personas) Delete(ctx context.Context, worldKey ident.WorldKey, key ident.PersonaKey) error {
	if worldKey != "" {
		if _, err := s.requireWorld(ctx, worldKey); err != nil {
			return err
		}
	}
	if _, err := s.requirePersonaInPlace(ctx, worldKey, key); err != nil {
		return err
	}
	err := s.store.DeletePersona(ctx, key)
	if errors.Is(err, errtext.ErrNotFound) {
		return personaNotFound(key)
	}
	if errors.Is(err, errtext.ErrInUse) {
		names, nerr := s.gameNamesUsingPersona(ctx, key)
		if nerr != nil {
			return nerr
		}
		if len(names) > 0 {
			return fmt.Errorf("%w: %s", errtext.ErrInUse, personaHasGamesMessage(names))
		}
	}
	return err
}

func (s *Personas) gameNamesUsingPersona(ctx context.Context, key ident.PersonaKey) ([]string, error) {
	ids, err := s.store.ListAllGameIDs(ctx)
	if err != nil {
		return nil, err
	}
	var games []story.Game
	for _, id := range ids {
		g, err := s.store.Game(ctx, id)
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
