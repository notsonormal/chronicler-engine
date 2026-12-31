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
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type CharacterFormContext struct {
	WorldKey        ident.WorldKey
	WorldName       string
	OtherCharacters []world.NamedCard
	Triggers        []string
	Character       *world.Character
}

type CharacterDeleteImpact struct {
	WorldKey           ident.WorldKey
	WorldName          string
	CharacterKey       ident.CharacterID
	CharacterName      string
	GameCount          int
	TriggerNames       []string
	RelationshipOwners []string
}

// Characters writes each Character with an edit of its World, so Undo of the World covers it.
type Characters struct {
	worlds *Worlds
	store  ports.Store
}

func NewCharacters(worlds *Worlds) *Characters {
	return &Characters{worlds: worlds, store: worlds.store}
}

func (s *Characters) NewContext(ctx context.Context, worldKey ident.WorldKey) (CharacterFormContext, error) {
	w, err := s.requireWorld(ctx, worldKey)
	if err != nil {
		return CharacterFormContext{}, err
	}
	chars, err := s.store.Characters(ctx, worldKey)
	if err != nil {
		return CharacterFormContext{}, err
	}
	return CharacterFormContext{
		WorldKey:        w.Key,
		WorldName:       w.Name,
		OtherCharacters: sortedOtherCharacters(chars, ""),
	}, nil
}

func (s *Characters) EditContext(ctx context.Context, worldKey ident.WorldKey, key ident.CharacterID) (CharacterFormContext, error) {
	w, err := s.requireWorld(ctx, worldKey)
	if err != nil {
		return CharacterFormContext{}, err
	}
	ch, err := s.requireCharacter(ctx, worldKey, key)
	if err != nil {
		return CharacterFormContext{}, err
	}
	chars, err := s.store.Characters(ctx, worldKey)
	if err != nil {
		return CharacterFormContext{}, err
	}
	return CharacterFormContext{
		WorldKey:        w.Key,
		WorldName:       w.Name,
		OtherCharacters: sortedOtherCharacters(chars, key),
		Triggers:        triggerNamesFor(w, key),
		Character:       &ch,
	}, nil
}

func (s *Characters) CopyContext(ctx context.Context, sourceWorldKey ident.WorldKey, sourceKey ident.CharacterID) (CopyContext, error) {
	w, err := s.requireWorld(ctx, sourceWorldKey)
	if err != nil {
		return CopyContext{}, err
	}
	source, err := s.requireCharacter(ctx, sourceWorldKey, sourceKey)
	if err != nil {
		return CopyContext{}, err
	}
	worlds, err := s.store.Worlds(ctx)
	if err != nil {
		return CopyContext{}, err
	}
	var targets []CopyTarget
	for _, target := range worlds {
		if target.Key != sourceWorldKey {
			targets = append(targets, CopyTarget{WorldKey: target.Key, Label: target.Name})
		}
	}
	return CopyContext{
		SourcePlace: CopyPlace{IsWorld: true, WorldKey: w.Key, WorldName: w.Name},
		SourceKey:   string(source.ID),
		SourceName:  source.Name,
		Targets:     targets,
	}, nil
}

func (s *Characters) Create(ctx context.Context, worldKey ident.WorldKey, card world.Character, uploads PortraitUploads) (world.Character, error) {
	w, err := s.requireWorld(ctx, worldKey)
	if err != nil {
		return world.Character{}, err
	}
	idStr, err := world.ValidateCardKey(string(card.ID), "Character")
	if err != nil {
		return world.Character{}, invalid(err.Error())
	}
	id := ident.CharacterID(idStr)
	existing, err := s.store.Characters(ctx, worldKey)
	if err != nil {
		return world.Character{}, err
	}
	for _, c := range existing {
		if c.ID == id {
			return world.Character{}, fmt.Errorf("%w: A Character with key '%s' already exists", errtext.ErrDuplicateName, id)
		}
	}
	// The checks run before the uploads are stored, and again in the write.
	if _, err := prepareCharacter(w, existing, id, "", card); err != nil {
		return world.Character{}, err
	}
	inserted, err := verifyAndStorePortraits(ctx, s.store, &card.CardSheet, uploads)
	if err != nil {
		return world.Character{}, err
	}
	var prepared world.Character
	err = s.worlds.editContents(ctx, worldKey, func(c *world.Contents) error {
		if _, ok := c.Characters[id]; ok {
			return fmt.Errorf("%w: A Character with key '%s' already exists", errtext.ErrDuplicateName, id)
		}
		var err error
		if prepared, err = prepareCharacter(c.World, c.CharacterList(), id, "", card); err != nil {
			return err
		}
		c.Characters[id] = prepared.CardSheet
		return nil
	})
	if err != nil {
		gcImages(ctx, s.store, inserted)
		if errors.Is(err, errtext.ErrKeyReserved) {
			return world.Character{}, fmt.Errorf("%w: Character key '%s' was deleted and cannot be reused", errtext.ErrKeyReserved, id)
		}
		return world.Character{}, mapUnknownImageError(card.CardSheet, err)
	}
	return prepared, nil
}

func (s *Characters) Copy(ctx context.Context, sourceWorldKey ident.WorldKey, sourceKey ident.CharacterID, targetWorldKey ident.WorldKey) (world.Character, error) {
	if _, err := s.requireWorld(ctx, sourceWorldKey); err != nil {
		return world.Character{}, err
	}
	source, err := s.requireCharacter(ctx, sourceWorldKey, sourceKey)
	if err != nil {
		return world.Character{}, err
	}
	if _, err := s.requireWorld(ctx, targetWorldKey); err != nil {
		return world.Character{}, err
	}
	if sourceWorldKey == targetWorldKey {
		return world.Character{}, invalid("A Character cannot be copied into her own World")
	}
	relTargets := make(map[string]bool, len(source.Relationships))
	for _, rel := range source.Relationships {
		if rel.WithPersona {
			continue
		}
		relTargets[string(rel.With)] = true
	}
	reserved := map[string]bool{}
	for {
		var key string
		var prepared world.Character
		err := s.worlds.editContents(ctx, targetWorldKey, func(c *world.Contents) error {
			var err error
			key, err = ChooseCopyKey(string(source.ID), KeepBaseIfFree, func(candidate string) (bool, error) {
				if candidate != string(source.ID) && relTargets[candidate] {
					return true, nil
				}
				_, taken := c.Characters[ident.CharacterID(candidate)]
				return taken || reserved[candidate], nil
			})
			if err != nil {
				return err
			}
			card := source
			card.ID = ident.CharacterID(key)
			if prepared, err = prepareCharacter(c.World, c.CharacterList(), card.ID, "", card); err != nil {
				return err
			}
			c.Characters[card.ID] = prepared.CardSheet
			return nil
		})
		if errors.Is(err, errtext.ErrKeyReserved) {
			reserved[key] = true
			continue
		}
		if err != nil {
			return world.Character{}, mapUnknownImageError(source.CardSheet, err)
		}
		return prepared, nil
	}
}

func (s *Characters) Update(ctx context.Context, worldKey ident.WorldKey, key ident.CharacterID, card world.Character, uploads PortraitUploads) (world.Character, error) {
	w, err := s.requireWorld(ctx, worldKey)
	if err != nil {
		return world.Character{}, err
	}
	existing, err := s.store.Characters(ctx, worldKey)
	if err != nil {
		return world.Character{}, err
	}
	if _, err := prepareCharacter(w, existing, key, key, card); err != nil {
		return world.Character{}, err
	}
	inserted, err := verifyAndStorePortraits(ctx, s.store, &card.CardSheet, uploads)
	if err != nil {
		return world.Character{}, err
	}
	var prepared world.Character
	err = s.worlds.editContents(ctx, worldKey, func(c *world.Contents) error {
		var err error
		if prepared, err = prepareCharacter(c.World, c.CharacterList(), key, key, card); err != nil {
			return err
		}
		c.Characters[key] = prepared.CardSheet
		return nil
	})
	if err != nil {
		gcImages(ctx, s.store, inserted)
		return world.Character{}, mapUnknownImageError(card.CardSheet, err)
	}
	return prepared, nil
}

func (s *Characters) DeleteImpact(ctx context.Context, worldKey ident.WorldKey, key ident.CharacterID) (CharacterDeleteImpact, error) {
	w, err := s.requireWorld(ctx, worldKey)
	if err != nil {
		return CharacterDeleteImpact{}, err
	}
	ch, err := s.requireCharacter(ctx, worldKey, key)
	if err != nil {
		return CharacterDeleteImpact{}, err
	}
	chars, err := s.store.Characters(ctx, worldKey)
	if err != nil {
		return CharacterDeleteImpact{}, err
	}
	counts, err := s.worlds.GamesPerWorld(ctx)
	if err != nil {
		return CharacterDeleteImpact{}, err
	}
	var owners []string
	for _, other := range chars {
		if other.ID == key {
			continue
		}
		for _, rel := range other.Relationships {
			if rel.With == key {
				owners = append(owners, other.Name)
				break
			}
		}
	}
	sort.Slice(owners, func(i, j int) bool {
		if a, b := strings.ToLower(owners[i]), strings.ToLower(owners[j]); a != b {
			return a < b
		}
		return owners[i] < owners[j]
	})
	return CharacterDeleteImpact{
		WorldKey:           w.Key,
		WorldName:          w.Name,
		CharacterKey:       ch.ID,
		CharacterName:      ch.Name,
		GameCount:          counts[worldKey],
		TriggerNames:       triggerNamesFor(w, key),
		RelationshipOwners: owners,
	}, nil
}

func (s *Characters) Delete(ctx context.Context, worldKey ident.WorldKey, key ident.CharacterID) error {
	if _, err := s.requireWorld(ctx, worldKey); err != nil {
		return err
	}
	return s.worlds.editContents(ctx, worldKey, func(c *world.Contents) error {
		if _, ok := c.Characters[key]; !ok {
			return characterNotFound(key)
		}
		delete(c.Characters, key)
		return nil
	})
}

func (s *Characters) requireWorld(ctx context.Context, key ident.WorldKey) (world.World, error) {
	w, err := s.store.World(ctx, key)
	if errors.Is(err, errtext.ErrNotFound) {
		return world.World{}, worldNotFound(key)
	}
	return w, err
}

func (s *Characters) requireCharacter(ctx context.Context, worldKey ident.WorldKey, key ident.CharacterID) (world.Character, error) {
	ch, err := s.store.Character(ctx, worldKey, key)
	if errors.Is(err, errtext.ErrNotFound) {
		return world.Character{}, characterNotFound(key)
	}
	return ch, err
}

func prepareCharacter(w world.World, existing []world.Character, key, exceptKey ident.CharacterID, card world.Character) (world.Character, error) {
	if exceptKey != "" {
		found := false
		for _, c := range existing {
			if c.ID == exceptKey {
				found = true
				break
			}
		}
		if !found {
			return world.Character{}, characterNotFound(exceptKey)
		}
	}
	samePlace := make([]world.NamedCard, len(existing))
	for i, c := range existing {
		samePlace[i] = world.NamedCard{Key: string(c.ID), Name: c.Name}
	}
	sheet, err := world.PrepareCardSheet(string(exceptKey), card.CardSheet, samePlace, "Character", world.CardScopePhrase(w.Name))
	if err != nil {
		return world.Character{}, mapPrepareError(err)
	}
	rels, err := world.ValidateAndCleanRelationships(key, card.Relationships)
	if err != nil {
		return world.Character{}, invalid(err.Error())
	}
	sheet.Relationships = rels
	card.WorldKey = w.Key
	card.ID = key
	card.CardSheet = sheet
	return card, nil
}

func sortedOtherCharacters(chars []world.Character, exceptKey ident.CharacterID) []world.NamedCard {
	var others []world.NamedCard
	for _, c := range chars {
		if c.ID != exceptKey {
			others = append(others, world.NamedCard{Key: string(c.ID), Name: c.Name})
		}
	}
	world.SortByNameThenKey(others, func(c world.NamedCard) (string, string) { return c.Name, c.Key })
	return others
}

func triggerNamesFor(w world.World, characterKey ident.CharacterID) []string {
	var names []string
	for _, tr := range w.Triggers {
		if tr.CharacterID == characterKey {
			names = append(names, tr.DisplayName())
		}
	}
	return names
}
