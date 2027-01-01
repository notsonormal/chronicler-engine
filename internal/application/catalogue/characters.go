package catalogue

import (
	"context"
	"errors"
	"fmt"
	"slices"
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
	WorldKey      ident.WorldKey
	WorldName     string
	CharacterKey  ident.CharacterID
	CharacterName string
	GameCount     int
	// ScenarioNames are the starting scenarios that she leaves.
	ScenarioNames []string
	// TriggerNames are the Triggers that stay and wait for her, so they never come.
	TriggerNames []string
	// LoadRule says that her loading mode or key words leave the Lorebook.
	LoadRule bool
	// UnloadedNames are the Triggers that stay and no longer bring her in.
	UnloadedNames []string
	// DeletedNames are the Triggers that go, because they did nothing but bring her in.
	DeletedNames       []string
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
	// A card that is refused as it is says so before its uploads are read.
	if _, err := prepareCharacter(w, existing, id, "", card); err != nil {
		return world.Character{}, err
	}
	images, err := uploads.AttachTo(&card.CardSheet)
	if err != nil {
		return world.Character{}, err
	}
	var prepared world.Character
	err = s.worlds.editContents(ctx, worldKey, func(c *world.Contents) error {
		c.NewImages = images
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
	images, err := uploads.AttachTo(&card.CardSheet)
	if err != nil {
		return world.Character{}, err
	}
	var prepared world.Character
	err = s.worlds.editContents(ctx, worldKey, func(c *world.Contents) error {
		c.NewImages = images
		var err error
		if prepared, err = prepareCharacter(c.World, c.CharacterList(), key, key, card); err != nil {
			return err
		}
		c.Characters[key] = prepared.CardSheet
		return nil
	})
	if err != nil {
		return world.Character{}, mapUnknownImageError(card.CardSheet, err)
	}
	return prepared, nil
}

// Add puts a new Character with that name into the World and gives her id.
func (s *Characters) Add(ctx context.Context, worldKey ident.WorldKey, name string) (ident.CharacterID, error) {
	return addPart(ctx, s.worlds, worldKey, func(c *world.Contents, tag string) (ident.CharacterID, error) {
		return c.AddCharacter(name, tag)
	})
}

// Edit changes the fields that edit names. An uploaded portrait takes the place of the one that
// edit names for its slot.
func (s *Characters) Edit(
	ctx context.Context, worldKey ident.WorldKey, key ident.CharacterID, edit world.CharacterEdit, uploads PortraitUploads,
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
	changes, err := s.worlds.changeContents(ctx, worldKey, func(c *world.Contents) (world.AlsoChanged, error) {
		c.NewImages = images
		return c.EditCharacter(key, edit)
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
	// The delete itself, on a copy, says what it will change.
	after := world.NewContents(w.Clone(), chars, nil)
	changes, err := after.DeleteCharacter(key)
	if err != nil {
		return CharacterDeleteImpact{}, err
	}
	var scenarioNames, unloaded, deleted []string
	for _, sc := range w.Scenarios {
		// A Scenario can change for another reason, so only those that name the Character count.
		if slices.Contains(changes.Scenarios, sc.ID) && slices.Contains(sc.Characters, key) {
			scenarioNames = append(scenarioNames, sc.Name)
		}
	}
	stay := w
	stay.Triggers = nil
	for _, tr := range w.Triggers {
		switch {
		case slices.ContainsFunc(changes.Triggers, func(t world.Trigger) bool { return t.Key == tr.Key }):
			deleted = append(deleted, tr.DisplayName())
		case slices.Contains(changes.Loads, tr.Key):
			unloaded = append(unloaded, tr.DisplayName())
			stay.Triggers = append(stay.Triggers, tr)
		default:
			stay.Triggers = append(stay.Triggers, tr)
		}
	}
	return CharacterDeleteImpact{
		ScenarioNames:      scenarioNames,
		UnloadedNames:      unloaded,
		LoadRule:           hasLoadRule(w.Lorebook, key),
		DeletedNames:       deleted,
		WorldKey:           w.Key,
		WorldName:          w.Name,
		CharacterKey:       ch.ID,
		CharacterName:      ch.Name,
		GameCount:          counts[worldKey],
		TriggerNames:       triggerNamesFor(stay, key),
		RelationshipOwners: owners,
	}, nil
}

func (s *Characters) Delete(ctx context.Context, worldKey ident.WorldKey, key ident.CharacterID) (world.AlsoChanged, error) {
	if _, err := s.requireWorld(ctx, worldKey); err != nil {
		return world.AlsoChanged{}, err
	}
	return s.worlds.changeContents(ctx, worldKey, func(c *world.Contents) (world.AlsoChanged, error) {
		if _, ok := c.Characters[key]; !ok {
			return world.AlsoChanged{}, characterNotFound(key)
		}
		return c.DeleteCharacter(key)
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

// hasLoadRule says that the Lorebook holds a loading mode or key words of the Character that are
// not what every Character has.
func hasLoadRule(lorebook world.Lorebook, key ident.CharacterID) bool {
	return slices.ContainsFunc(lorebook.CharacterModes, func(r world.CharacterLoadRule) bool {
		return r.CharacterID == key && (r.Mode != world.LoadAlwaysOn || len(r.Keys) > 0)
	})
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
