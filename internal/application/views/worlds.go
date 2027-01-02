package views

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type WorldGroupKind string

const (
	GroupCharacters WorldGroupKind = "characters"
	GroupPersonas   WorldGroupKind = "personas"
	GroupTriggers   WorldGroupKind = "triggers"
)

type WorldsSelectionKind int

const (
	SelectWorld WorldsSelectionKind = iota + 1
	SelectWorldGroup
	SelectCharacter
	SelectWorldPersona
	SelectTrigger
	SelectStory
	SelectObjective
	SelectFreePersonas
	SelectFreePersona
)

type WorldsSelection struct {
	Kind        WorldsSelectionKind
	WorldKey    ident.WorldKey
	Group       WorldGroupKind
	CharacterID ident.CharacterID
	PersonaKey  ident.PersonaKey
	TriggerKey  ident.TriggerKey
	Objective   ident.ObjectiveKey
}

const (
	freeNodeKey    = "free"
	storySelection = "story"
)

func (s WorldsSelection) WorldKeyOrEmpty() ident.WorldKey {
	switch s.Kind {
	case SelectWorld, SelectWorldGroup, SelectCharacter, SelectWorldPersona, SelectTrigger, SelectStory, SelectObjective:
		return s.WorldKey
	case SelectFreePersonas, SelectFreePersona:
		return ""
	default:
		return ""
	}
}

func (s WorldsSelection) IsFree() bool {
	return s.Kind == SelectFreePersonas || s.Kind == SelectFreePersona
}

func (s WorldsSelection) Encode() string {
	switch s.Kind {
	case SelectWorld:
		return worldNodeKey(s.WorldKey)
	case SelectWorldGroup:
		return worldNodeKey(s.WorldKey) + ":" + string(s.Group)
	case SelectCharacter:
		return worldNodeKey(s.WorldKey) + ":character:" + encodeSelSegment(string(s.CharacterID))
	case SelectWorldPersona:
		return worldNodeKey(s.WorldKey) + ":persona:" + encodeSelSegment(string(s.PersonaKey))
	case SelectTrigger:
		return worldNodeKey(s.WorldKey) + ":trigger:" + encodeSelSegment(string(s.TriggerKey))
	case SelectStory:
		return worldNodeKey(s.WorldKey) + ":" + storySelection
	case SelectObjective:
		return worldNodeKey(s.WorldKey) + ":objective:" + encodeSelSegment(string(s.Objective))
	case SelectFreePersonas:
		return freeNodeKey
	case SelectFreePersona:
		return freeNodeKey + ":persona:" + encodeSelSegment(string(s.PersonaKey))
	default:
		return ""
	}
}

func worldNodeKey(key ident.WorldKey) string {
	return "world:" + encodeSelSegment(string(key))
}

func ParseWorldsSelection(values []string) (*WorldsSelection, string) {
	if len(values) == 0 {
		return nil, ""
	}
	raw := values[len(values)-1]
	parts := strings.Split(raw, ":")
	malformed := func() (*WorldsSelection, string) {
		return nil, fmt.Sprintf(`worlds_selection %q is not a valid Worlds tree selection`, raw)
	}
	var sel WorldsSelection
	switch len(parts) {
	case 1:
		if parts[0] != freeNodeKey {
			return malformed()
		}
		sel = WorldsSelection{Kind: SelectFreePersonas}
	case 2:
		if parts[0] != "world" {
			return malformed()
		}
		wk, ok := decodeSelSegment(parts[1])
		if !ok {
			return malformed()
		}
		sel = WorldsSelection{Kind: SelectWorld, WorldKey: ident.WorldKey(wk)}
	case 3:
		if parts[0] == freeNodeKey && parts[1] == "persona" {
			pk, ok := decodeSelSegment(parts[2])
			if !ok {
				return malformed()
			}
			sel = WorldsSelection{Kind: SelectFreePersona, PersonaKey: ident.PersonaKey(pk)}
			break
		}
		if parts[0] != "world" {
			return malformed()
		}
		wk, ok := decodeSelSegment(parts[1])
		if !ok {
			return malformed()
		}
		switch parts[2] {
		case string(GroupCharacters), string(GroupPersonas), string(GroupTriggers):
			sel = WorldsSelection{Kind: SelectWorldGroup, WorldKey: ident.WorldKey(wk), Group: WorldGroupKind(parts[2])}
		case storySelection:
			sel = WorldsSelection{Kind: SelectStory, WorldKey: ident.WorldKey(wk)}
		default:
			return malformed()
		}
	case 4:
		if parts[0] != "world" {
			return malformed()
		}
		wk, ok := decodeSelSegment(parts[1])
		if !ok {
			return malformed()
		}
		itemKey, ok := decodeSelSegment(parts[3])
		if !ok {
			return malformed()
		}
		switch parts[2] {
		case "character":
			sel = WorldsSelection{Kind: SelectCharacter, WorldKey: ident.WorldKey(wk), CharacterID: ident.CharacterID(itemKey)}
		case "persona":
			sel = WorldsSelection{Kind: SelectWorldPersona, WorldKey: ident.WorldKey(wk), PersonaKey: ident.PersonaKey(itemKey)}
		case "trigger":
			sel = WorldsSelection{Kind: SelectTrigger, WorldKey: ident.WorldKey(wk), TriggerKey: ident.TriggerKey(itemKey)}
		case "objective":
			sel = WorldsSelection{Kind: SelectObjective, WorldKey: ident.WorldKey(wk), Objective: ident.ObjectiveKey(itemKey)}
		default:
			return malformed()
		}
	default:
		return malformed()
	}
	return &sel, ""
}

func encodeSelSegment(segment string) string {
	const hexDigits = "0123456789ABCDEF"
	var b strings.Builder
	b.Grow(len(segment))
	for i := 0; i < len(segment); i++ {
		c := segment[i]
		isUnreserved := (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') ||
			c == '-' || c == '_' || c == '.' || c == '~'
		if isUnreserved {
			b.WriteByte(c)
		} else {
			b.WriteByte('%')
			b.WriteByte(hexDigits[c>>4])
			b.WriteByte(hexDigits[c&0x0F])
		}
	}
	return b.String()
}

func decodeSelSegment(segment string) (string, bool) {
	out := make([]byte, 0, len(segment))
	for i := 0; i < len(segment); {
		if segment[i] == '%' {
			if i+2 >= len(segment) {
				return "", false
			}
			hi, ok1 := fromHex(segment[i+1])
			lo, ok2 := fromHex(segment[i+2])
			if !ok1 || !ok2 {
				return "", false
			}
			out = append(out, (hi<<4)|lo)
			i += 3
			continue
		}
		out = append(out, segment[i])
		i++
	}
	if len(out) == 0 || !utf8.Valid(out) {
		return "", false
	}
	return string(out), true
}

func fromHex(b byte) (byte, bool) {
	switch {
	case b >= '0' && b <= '9':
		return b - '0', true
	case b >= 'a' && b <= 'f':
		return b - 'a' + 10, true
	case b >= 'A' && b <= 'F':
		return b - 'A' + 10, true
	default:
		return 0, false
	}
}

type TreeThumb struct {
	Src      string
	Initials string
}

type TreeLeaf struct {
	Key       string
	Name      string
	Selection string
	Selected  bool
	Thumb     TreeThumb
}

type TriggerLeaf struct {
	Number    int
	Key       string
	Name      string
	Selection string
	Selected  bool
	Flagged   bool
}

type WorldGroupSelections struct {
	Characters string
	Personas   string
	Triggers   string
}

func groupSelectionsFor(worldKey ident.WorldKey) WorldGroupSelections {
	return WorldGroupSelections{
		Characters: (WorldsSelection{Kind: SelectWorldGroup, WorldKey: worldKey, Group: GroupCharacters}).Encode(),
		Personas:   (WorldsSelection{Kind: SelectWorldGroup, WorldKey: worldKey, Group: GroupPersonas}).Encode(),
		Triggers:   (WorldsSelection{Kind: SelectWorldGroup, WorldKey: worldKey, Group: GroupTriggers}).Encode(),
	}
}

type WorldTreeNode struct {
	Key                string
	NodeKey            string
	Name               string
	Selection          string
	GroupSelections    WorldGroupSelections
	Expanded           bool
	Selected           bool
	CharactersSelected bool
	PersonasSelected   bool
	TriggersSelected   bool
	Characters         []TreeLeaf
	Personas           []TreeLeaf
	Triggers           []TriggerLeaf
}

type FreePersonasNode struct {
	NodeKey   string
	Selection string
	Expanded  bool
	Selected  bool
	Personas  []TreeLeaf
}

type WorldPreview struct {
	Key             string
	GroupSelections WorldGroupSelections
	Name            string
	Description     string
	GameCount       int
	CharacterCount  int
	PersonaCount    int
	TriggerCount    int
	RoomCount       int
	ObjectiveCount  int
	StorySelection  string
}

type CardListItem struct {
	Name             string
	ShortDescription string
	Selection        string
	Thumb            TreeThumb
}

type CardNewButton struct {
	ID    string
	HxGet string
	Label string
}

type CardListPreview struct {
	Title     string
	Subtitle  string
	EmptyText string
	NewButton *CardNewButton
	Items     []CardListItem
}

type TriggerFlag struct {
	KindLabel  string
	MissingKey string
	PlaceLabel string
}

type TriggerCondition struct {
	CharacterLabel   string
	CharacterMissing bool
	ComparisonText   string
}

type TriggerSentence struct {
	RoomLabel   string
	RoomMissing bool
	Condition   *TriggerCondition
	TriggerName string
	Repeat      bool
}

type TriggerListItem struct {
	Number      int
	Key         string
	Name        string
	Selection   string
	Sentence    TriggerSentence
	Flags       []TriggerFlag
	CanMoveUp   bool
	CanMoveDown bool
}

type TriggersGroupPreview struct {
	WorldKey  string
	WorldName string
	Triggers  []TriggerListItem
}

type RelationshipPreview struct {
	TargetLabel string
	Missing     bool
	StaticText  string
}

type TriggerLink struct {
	Name      string
	Selection string
}

type CardEditActions struct {
	EditID        string
	EditGet       string
	CopyID        string
	CopyGet       string
	DeleteID      string
	DeleteIsGet   bool
	DeleteURL     string
	DeleteConfirm string
}

type CardPreview struct {
	Name              string
	PlaceLine         string
	ProfileImage      string
	HeadshotImage     string
	Colour            string
	ColourLowContrast bool
	Description       string
	Personality       string
	Scenario          string
	ExampleDialogue   string
	Secrets           string
	ShowRelationships bool
	Relationships     []RelationshipPreview
	Inventory         []string
	ShowTriggers      bool
	TriggerLinks      []TriggerLink
	EditActions       *CardEditActions
}

type TriggerPreview struct {
	Objective *StoryLink
	WorldKey  string
	Name      string
	WorldName string
	Position  int
	Total     int
	Key       string
	Direction string
	Sentence  TriggerSentence
	Flags     []TriggerFlag
}

type WorldsPreview struct {
	Empty         bool
	World         *WorldPreview
	CardList      *CardListPreview
	TriggersGroup *TriggersGroupPreview
	Card          *CardPreview
	Trigger       *TriggerPreview
}

type WorldsPanel struct {
	// Story replaces the rest while the person edits the story of a World.
	Story    *StoryEditor
	Worlds   []WorldTreeNode
	FreeNode FreePersonasNode
	Preview  WorldsPreview
}

type WorldForm struct {
	IsEdit               bool
	IsReadonly           bool
	Key                  string
	Name                 string
	Description          string
	StoryFrame           string
	WritingStyle         string
	SystemPreset         string
	SystemPresets        []PresetOption
	DefaultRoomImage     string
	MapJSON              string
	ScenariosJSON        string
	NarratorModes        []ChoiceOption
	Perspectives         []ChoiceOption
	Tenses               []ChoiceOption
	OptionsAlwaysOn      bool
	FormAction           string
	MapPlaceholder       string
	ScenariosPlaceholder string
	SubmitText           string
}

type preparedWorld struct {
	world      world.World
	characters []world.Character
	personas   []world.Persona
}

func (r *Reader) WorldsPanel(ctx context.Context, requested *WorldsSelection) (WorldsPanel, error) {
	details, err := r.worlds.ListDetails(ctx)
	if err != nil {
		return WorldsPanel{}, err
	}
	personas, err := r.store.Personas(ctx)
	if err != nil {
		return WorldsPanel{}, err
	}
	gamesPerWorld, err := r.worlds.GamesPerWorld(ctx)
	if err != nil {
		return WorldsPanel{}, err
	}
	panel := BuildWorldsPanel(details, personas, gamesPerWorld, requested)
	if panel.Story != nil {
		if panel.Story.CanUndo, err = r.worlds.CanUndo(ctx, ident.WorldKey(panel.Story.WorldKey)); err != nil {
			return WorldsPanel{}, err
		}
	}
	return panel, nil
}

func BuildWorldsPanel(details []catalogue.WorldDetails, personas []world.Persona, gamesPerWorld map[ident.WorldKey]int, requested *WorldsSelection) WorldsPanel {
	prepared := make([]preparedWorld, 0, len(details))
	for _, entry := range details {
		prepared = append(prepared, prepareWorld(entry, personas))
	}
	world.SortByNameThenKey(prepared, func(p preparedWorld) (string, string) { return p.world.Name, string(p.world.Key) })

	var freePersonas []world.Persona
	for _, p := range personas {
		if p.IsFree() {
			freePersonas = append(freePersonas, p)
		}
	}
	world.SortByNameThenKey(freePersonas, func(p world.Persona) (string, string) { return p.Name, string(p.Key) })

	resolved := resolveWorldsSelection(prepared, freePersonas, requested)
	if resolved != nil && (resolved.Kind == SelectStory || resolved.Kind == SelectObjective) {
		for _, entry := range prepared {
			if entry.world.Key == resolved.WorldKey {
				return WorldsPanel{Story: buildStoryEditor(entry, resolved.Objective)}
			}
		}
	}
	nodes := make([]WorldTreeNode, len(prepared))
	for i, entry := range prepared {
		nodes[i] = buildWorldTreeNode(entry, resolved)
	}
	return WorldsPanel{
		Worlds:   nodes,
		FreeNode: buildFreePersonasNode(freePersonas, resolved),
		Preview:  buildWorldsPreview(prepared, freePersonas, gamesPerWorld, resolved),
	}
}

func (r *Reader) WorldForm(ctx context.Context, w *world.World) (WorldForm, error) {
	presets, err := r.store.Presets(ctx)
	if err != nil {
		return WorldForm{}, err
	}
	return BuildWorldForm(w, presets)
}

func BuildWorldForm(w *world.World, presets []preset.Preset) (WorldForm, error) {
	isEdit := w != nil
	val := world.World{}.WithDefaults()
	if isEdit {
		val = *w
	}
	var mapJSON, scenariosJSON string
	var err error
	if isEdit {
		if mapJSON, err = world.FormatMapJSON(val.Map); err != nil {
			return WorldForm{}, err
		}
		if scenariosJSON, err = world.FormatScenariosJSON(val.Scenarios); err != nil {
			return WorldForm{}, err
		}
	}
	form := WorldForm{
		IsEdit:           isEdit,
		IsReadonly:       isEdit,
		Key:              string(val.Key),
		Name:             val.Name,
		Description:      val.Description,
		StoryFrame:       val.StoryFrame,
		WritingStyle:     val.WritingStyle,
		SystemPreset:     string(val.SystemPreset),
		SystemPresets:    systemPresetOptions(presets, val.NarratorMode, string(val.SystemPreset)),
		DefaultRoomImage: val.DefaultRoomImage,
		MapJSON:          mapJSON,
		ScenariosJSON:    scenariosJSON,
		NarratorModes:    choices(story.NarratorModes, val.NarratorMode, story.NarratorModeLabel, nil),
		Perspectives:     choices(story.Perspectives, val.Perspective, story.PerspectiveLabel, nil),
		Tenses:           choices(story.Tenses, val.Tense, story.TenseLabel, nil),
		OptionsAlwaysOn:  val.OptionsAlwaysOn,
		FormAction:       "/worlds",
		SubmitText:       "Create World",
	}
	if isEdit {
		form.FormAction = "/worlds/" + string(val.Key)
		form.SubmitText = "Update World"
	} else {
		form.MapPlaceholder = `Example: {"overworld":{"id":"overworld","name":"Overworld","regions":[]}}`
		form.ScenariosPlaceholder = `Example: [{"id":"intro","name":"Intro","starting_room_id":"start","text":"...","start_premise":"...","characters":[]}]`
	}
	return form, nil
}

func prepareWorld(entry catalogue.WorldDetails, personas []world.Persona) preparedWorld {
	chars := append([]world.Character(nil), entry.Characters...)
	world.SortByNameThenKey(chars, func(c world.Character) (string, string) { return c.Name, string(c.ID) })
	var worldPersonas []world.Persona
	for _, p := range personas {
		if p.BelongsToWorld(entry.World.Key) {
			worldPersonas = append(worldPersonas, p)
		}
	}
	world.SortByNameThenKey(worldPersonas, func(p world.Persona) (string, string) { return p.Name, string(p.Key) })
	return preparedWorld{world: entry.World, characters: chars, personas: worldPersonas}
}

func resolveWorldsSelection(worlds []preparedWorld, freePersonas []world.Persona, requested *WorldsSelection) *WorldsSelection {
	firstWorld := func() *WorldsSelection {
		if len(worlds) == 0 {
			return nil
		}
		return &WorldsSelection{Kind: SelectWorld, WorldKey: worlds[0].world.Key}
	}
	if requested == nil {
		return firstWorld()
	}
	switch requested.Kind {
	case SelectFreePersonas:
		return &WorldsSelection{Kind: SelectFreePersonas}
	case SelectFreePersona:
		for _, p := range freePersonas {
			if p.Key == requested.PersonaKey {
				cp := *requested
				return &cp
			}
		}
		return &WorldsSelection{Kind: SelectFreePersonas}
	case SelectWorld, SelectWorldGroup, SelectCharacter, SelectWorldPersona, SelectTrigger, SelectStory, SelectObjective:
		if res := resolveWorldSelection(worlds, *requested); res != nil {
			return res
		}
		return firstWorld()
	default:
		return firstWorld()
	}
}

func resolveWorldSelection(worlds []preparedWorld, sel WorldsSelection) *WorldsSelection {
	wk := sel.WorldKeyOrEmpty()
	if wk == "" {
		return nil
	}
	var entry *preparedWorld
	for i := range worlds {
		if worlds[i].world.Key == wk {
			entry = &worlds[i]
			break
		}
	}
	if entry == nil {
		return nil
	}
	fallback := &WorldsSelection{Kind: SelectWorld, WorldKey: entry.world.Key}
	switch sel.Kind {
	case SelectWorld, SelectWorldGroup, SelectStory:
		cp := sel
		return &cp
	case SelectObjective:
		if _, ok := entry.world.Objective(sel.Objective); ok {
			cp := sel
			return &cp
		}
		return &WorldsSelection{Kind: SelectStory, WorldKey: entry.world.Key}
	case SelectCharacter:
		for _, c := range entry.characters {
			if c.ID == sel.CharacterID {
				cp := sel
				return &cp
			}
		}
		return fallback
	case SelectWorldPersona:
		for _, p := range entry.personas {
			if p.Key == sel.PersonaKey {
				cp := sel
				return &cp
			}
		}
		return fallback
	case SelectTrigger:
		for _, tr := range entry.world.Triggers {
			if tr.Key == sel.TriggerKey {
				cp := sel
				return &cp
			}
		}
		return fallback
	case SelectFreePersonas, SelectFreePersona:
		return nil
	default:
		return nil
	}
}

func buildWorldTreeNode(entry preparedWorld, resolved *WorldsSelection) WorldTreeNode {
	wk := entry.world.Key
	chars := make([]TreeLeaf, len(entry.characters))
	for i, c := range entry.characters {
		chars[i] = TreeLeaf{
			Key:       string(c.ID),
			Name:      c.Name,
			Selection: (WorldsSelection{Kind: SelectCharacter, WorldKey: wk, CharacterID: c.ID}).Encode(),
			Selected:  resolved != nil && resolved.Kind == SelectCharacter && resolved.WorldKey == wk && resolved.CharacterID == c.ID,
			Thumb:     cardThumb(c.CardSheet),
		}
	}
	personas := make([]TreeLeaf, len(entry.personas))
	for i, p := range entry.personas {
		personas[i] = TreeLeaf{
			Key:       string(p.Key),
			Name:      p.Name,
			Selection: (WorldsSelection{Kind: SelectWorldPersona, WorldKey: wk, PersonaKey: p.Key}).Encode(),
			Selected:  resolved != nil && resolved.Kind == SelectWorldPersona && resolved.WorldKey == wk && resolved.PersonaKey == p.Key,
			Thumb:     cardThumb(p.CardSheet),
		}
	}
	triggers := make([]TriggerLeaf, len(entry.world.Triggers))
	for i, tr := range entry.world.Triggers {
		triggers[i] = TriggerLeaf{
			Number:    i + 1,
			Key:       string(tr.Key),
			Name:      tr.DisplayName(),
			Selection: (WorldsSelection{Kind: SelectTrigger, WorldKey: wk, TriggerKey: tr.Key}).Encode(),
			Selected:  resolved != nil && resolved.Kind == SelectTrigger && resolved.WorldKey == wk && resolved.TriggerKey == tr.Key,
			Flagged:   len(triggerFlags(entry, tr)) > 0,
		}
	}
	return WorldTreeNode{
		Key:                string(wk),
		NodeKey:            worldNodeKey(wk),
		Name:               entry.world.Name,
		Selection:          (WorldsSelection{Kind: SelectWorld, WorldKey: wk}).Encode(),
		GroupSelections:    groupSelectionsFor(wk),
		Expanded:           resolved != nil && resolved.WorldKeyOrEmpty() == wk,
		Selected:           resolved != nil && resolved.Kind == SelectWorld && resolved.WorldKey == wk,
		CharactersSelected: resolved != nil && resolved.Kind == SelectWorldGroup && resolved.WorldKey == wk && resolved.Group == GroupCharacters,
		PersonasSelected:   resolved != nil && resolved.Kind == SelectWorldGroup && resolved.WorldKey == wk && resolved.Group == GroupPersonas,
		TriggersSelected:   resolved != nil && resolved.Kind == SelectWorldGroup && resolved.WorldKey == wk && resolved.Group == GroupTriggers,
		Characters:         chars,
		Personas:           personas,
		Triggers:           triggers,
	}
}

func buildFreePersonasNode(freePersonas []world.Persona, resolved *WorldsSelection) FreePersonasNode {
	leaves := make([]TreeLeaf, len(freePersonas))
	for i, p := range freePersonas {
		leaves[i] = TreeLeaf{
			Key:       string(p.Key),
			Name:      p.Name,
			Selection: (WorldsSelection{Kind: SelectFreePersona, PersonaKey: p.Key}).Encode(),
			Selected:  resolved != nil && resolved.Kind == SelectFreePersona && resolved.PersonaKey == p.Key,
			Thumb:     cardThumb(p.CardSheet),
		}
	}
	return FreePersonasNode{
		NodeKey:   freeNodeKey,
		Selection: (WorldsSelection{Kind: SelectFreePersonas}).Encode(),
		Expanded:  resolved != nil && resolved.IsFree(),
		Selected:  resolved != nil && resolved.Kind == SelectFreePersonas,
		Personas:  leaves,
	}
}

func buildWorldsPreview(worlds []preparedWorld, freePersonas []world.Persona, gamesPerWorld map[ident.WorldKey]int, resolved *WorldsSelection) WorldsPreview {
	if resolved == nil {
		return WorldsPreview{Empty: true}
	}
	switch resolved.Kind {
	case SelectFreePersonas:
		return WorldsPreview{CardList: freePersonasPreview(freePersonas)}
	case SelectFreePersona:
		for _, p := range freePersonas {
			if p.Key == resolved.PersonaKey {
				return WorldsPreview{Card: personaPreview(p, "", "")}
			}
		}
		return WorldsPreview{CardList: freePersonasPreview(freePersonas)}
	case SelectWorld, SelectWorldGroup, SelectCharacter, SelectWorldPersona, SelectTrigger, SelectStory, SelectObjective:
		wk := resolved.WorldKeyOrEmpty()
		for _, entry := range worlds {
			if entry.world.Key != wk {
				continue
			}
			return buildWorldItemPreview(entry, gamesPerWorld, *resolved)
		}
		return WorldsPreview{Empty: true}
	default:
		return WorldsPreview{Empty: true}
	}
}

func buildWorldItemPreview(entry preparedWorld, gamesPerWorld map[ident.WorldKey]int, sel WorldsSelection) WorldsPreview {
	switch sel.Kind {
	case SelectWorld:
		return WorldsPreview{World: worldPreview(entry, gamesPerWorld)}
	case SelectWorldGroup:
		return groupPreview(entry, sel.Group)
	case SelectCharacter:
		for _, c := range entry.characters {
			if c.ID == sel.CharacterID {
				return WorldsPreview{Card: characterPreview(entry, c)}
			}
		}
		return WorldsPreview{World: worldPreview(entry, gamesPerWorld)}
	case SelectWorldPersona:
		for _, p := range entry.personas {
			if p.Key == sel.PersonaKey {
				return WorldsPreview{Card: personaPreview(p, entry.world.Key, entry.world.Name)}
			}
		}
		return WorldsPreview{World: worldPreview(entry, gamesPerWorld)}
	case SelectTrigger:
		for i, tr := range entry.world.Triggers {
			if tr.Key == sel.TriggerKey {
				return WorldsPreview{Trigger: triggerPreview(entry, i, tr)}
			}
		}
		return WorldsPreview{World: worldPreview(entry, gamesPerWorld)}
	case SelectStory, SelectObjective, SelectFreePersonas, SelectFreePersona:
		return WorldsPreview{Empty: true}
	default:
		return WorldsPreview{Empty: true}
	}
}

func worldPreview(entry preparedWorld, gamesPerWorld map[ident.WorldKey]int) *WorldPreview {
	wk := entry.world.Key
	return &WorldPreview{
		Key:             string(wk),
		GroupSelections: groupSelectionsFor(wk),
		Name:            entry.world.Name,
		Description:     entry.world.Description,
		GameCount:       gamesPerWorld[wk],
		CharacterCount:  len(entry.characters),
		PersonaCount:    len(entry.personas),
		TriggerCount:    len(entry.world.Triggers),
		RoomCount:       len(entry.world.Map.Rooms()),
		ObjectiveCount:  len(entry.world.Objectives),
		StorySelection:  (WorldsSelection{Kind: SelectStory, WorldKey: wk}).Encode(),
	}
}

func cardListItem(card world.CardSheet, selection WorldsSelection) CardListItem {
	return CardListItem{
		Name: card.Name, ShortDescription: TruncatedPreview(card.Description),
		Selection: selection.Encode(), Thumb: cardThumb(card),
	}
}

func cardGroup(worldName, noun string, items []CardListItem, add CardNewButton) WorldsPreview {
	add.Label = "New " + noun
	return WorldsPreview{CardList: &CardListPreview{
		Title:     noun + "s of " + worldName,
		Subtitle:  pluralCount(len(items), noun, noun+"s"),
		EmptyText: "No " + noun + "s yet.",
		NewButton: &add,
		Items:     items,
	}}
}

func groupPreview(entry preparedWorld, group WorldGroupKind) WorldsPreview {
	wk := entry.world.Key
	switch group {
	case GroupCharacters:
		items := make([]CardListItem, len(entry.characters))
		for i, c := range entry.characters {
			items[i] = cardListItem(c.CardSheet, WorldsSelection{Kind: SelectCharacter, WorldKey: wk, CharacterID: c.ID})
		}
		return cardGroup(entry.world.Name, "Character", items, CardNewButton{
			ID: "character-new-open-" + string(wk), HxGet: "/fragment/worlds/" + string(wk) + "/characters/new",
		})
	case GroupPersonas:
		items := make([]CardListItem, len(entry.personas))
		for i, p := range entry.personas {
			items[i] = cardListItem(p.CardSheet, WorldsSelection{Kind: SelectWorldPersona, WorldKey: wk, PersonaKey: p.Key})
		}
		return cardGroup(entry.world.Name, "World Persona", items, CardNewButton{
			ID: "world-persona-new-open-" + string(wk), HxGet: "/fragment/worlds/" + string(wk) + "/personas/new",
		})
	case GroupTriggers:
		total := len(entry.world.Triggers)
		items := make([]TriggerListItem, total)
		for i, tr := range entry.world.Triggers {
			_, _, canUp := entry.world.TriggerNeighbour(tr.Key, world.MoveUp)
			_, _, canDown := entry.world.TriggerNeighbour(tr.Key, world.MoveDown)
			items[i] = TriggerListItem{
				Number:      i + 1,
				Key:         string(tr.Key),
				Name:        tr.DisplayName(),
				Selection:   (WorldsSelection{Kind: SelectTrigger, WorldKey: wk, TriggerKey: tr.Key}).Encode(),
				Sentence:    buildTriggerSentence(entry, tr),
				Flags:       triggerFlags(entry, tr),
				CanMoveUp:   canUp,
				CanMoveDown: canDown,
			}
		}
		return WorldsPreview{TriggersGroup: &TriggersGroupPreview{
			WorldKey:  string(wk),
			WorldName: entry.world.Name,
			Triggers:  items,
		}}
	default:
		return WorldsPreview{Empty: true}
	}
}

func freePersonasPreview(freePersonas []world.Persona) *CardListPreview {
	items := make([]CardListItem, len(freePersonas))
	for i, p := range freePersonas {
		items[i] = CardListItem{
			Name:             p.Name,
			ShortDescription: TruncatedPreview(p.Description),
			Selection:        (WorldsSelection{Kind: SelectFreePersona, PersonaKey: p.Key}).Encode(),
			Thumb:            cardThumb(p.CardSheet),
		}
	}
	return &CardListPreview{
		Title:     "Free Personas",
		Subtitle:  pluralCount(len(freePersonas), "Persona", "Personas") + " that belong to no World and can play in any World",
		EmptyText: "No Free Personas yet.",
		NewButton: &CardNewButton{
			ID:    "free-persona-new-open",
			HxGet: "/fragment/personas/new",
			Label: "New Free Persona",
		},
		Items: items,
	}
}

func characterPreview(entry preparedWorld, card world.Character) *CardPreview {
	rels := make([]RelationshipPreview, len(card.Relationships))
	for i, rel := range card.Relationships {
		label, missing := string(rel.With), true
		if rel.WithPersona {
			label, missing = "Persona", false
		} else {
			for _, other := range entry.characters {
				if other.ID == rel.With {
					label, missing = other.Name, false
					break
				}
			}
		}
		rels[i] = RelationshipPreview{TargetLabel: label, Missing: missing, StaticText: rel.Static}
	}
	var links []TriggerLink
	for _, tr := range entry.world.Triggers {
		if tr.CharacterID == card.ID {
			links = append(links, TriggerLink{
				Name:      tr.DisplayName(),
				Selection: (WorldsSelection{Kind: SelectTrigger, WorldKey: entry.world.Key, TriggerKey: tr.Key}).Encode(),
			})
		}
	}
	wk, cid := string(entry.world.Key), string(card.ID)
	return &CardPreview{
		Name:              card.Name,
		PlaceLine:         "Character of " + entry.world.Name,
		ProfileImage:      PreviewURLFor(card.ProfileImage),
		HeadshotImage:     PreviewURLFor(card.HeadshotImage),
		Colour:            card.Colour,
		ColourLowContrast: card.Colour != "" && !world.HasReadableDarkContrast(card.Colour),
		Description:       card.Description,
		Personality:       card.Personality,
		Scenario:          card.Scenario,
		ExampleDialogue:   card.ExampleDialogue,
		Secrets:           card.Secrets,
		ShowRelationships: true,
		Relationships:     rels,
		Inventory:         card.Inventory,
		ShowTriggers:      true,
		TriggerLinks:      links,
		EditActions: &CardEditActions{
			EditID:      "character-edit-open-" + wk + "-" + cid,
			EditGet:     "/fragment/worlds/" + wk + "/characters/" + cid + "/edit",
			CopyID:      "character-copy-open-" + wk + "-" + cid,
			CopyGet:     "/fragment/worlds/" + wk + "/characters/" + cid + "/copy",
			DeleteID:    "character-delete-open-" + wk + "-" + cid,
			DeleteIsGet: true,
			DeleteURL:   "/fragment/worlds/" + wk + "/characters/" + cid + "/delete",
		},
	}
}

func personaPreview(p world.Persona, worldKey ident.WorldKey, worldName string) *CardPreview {
	pk := string(p.Key)
	var actions *CardEditActions
	if worldKey != "" {
		wk := string(worldKey)
		actions = &CardEditActions{
			EditID:        "world-persona-edit-open-" + wk + "-" + pk,
			EditGet:       "/fragment/worlds/" + wk + "/personas/" + pk + "/edit",
			CopyID:        "world-persona-copy-open-" + wk + "-" + pk,
			CopyGet:       "/fragment/worlds/" + wk + "/personas/" + pk + "/copy",
			DeleteID:      "world-persona-delete-" + wk + "-" + pk,
			DeleteURL:     "/worlds/" + wk + "/personas/" + pk + "/delete",
			DeleteConfirm: fmt.Sprintf(`Delete Persona %q? This cannot be undone.`, p.Name),
		}
	} else {
		actions = &CardEditActions{
			EditID:        "free-persona-edit-open-" + pk,
			EditGet:       "/fragment/personas/" + pk + "/edit",
			CopyID:        "free-persona-copy-open-" + pk,
			CopyGet:       "/fragment/personas/" + pk + "/copy",
			DeleteID:      "free-persona-delete-" + pk,
			DeleteURL:     "/personas/" + pk + "/delete",
			DeleteConfirm: fmt.Sprintf(`Delete Persona %q? This cannot be undone.`, p.Name),
		}
	}
	return &CardPreview{
		Name:              p.Name,
		PlaceLine:         catalogue.PersonaPlaceLabel(worldName),
		ProfileImage:      PreviewURLFor(p.ProfileImage),
		HeadshotImage:     PreviewURLFor(p.HeadshotImage),
		Colour:            p.Colour,
		ColourLowContrast: p.Colour != "" && !world.HasReadableDarkContrast(p.Colour),
		Description:       p.Description,
		Personality:       p.Personality,
		Scenario:          p.Scenario,
		ExampleDialogue:   p.ExampleDialogue,
		Secrets:           p.Secrets,
		Inventory:         p.Inventory,
		EditActions:       actions,
	}
}

func triggerPreview(entry preparedWorld, index int, tr world.Trigger) *TriggerPreview {
	var direction string
	if tr.Narration != nil {
		direction = tr.Narration.Direction
	}
	var objective *StoryLink
	if o, ok := entry.world.Objective(tr.Objective); ok {
		objective = &StoryLink{Name: o.DisplayName(), Selection: objectiveSelection(entry.world.Key, o.Key)}
	}
	return &TriggerPreview{
		Objective: objective,
		WorldKey:  string(entry.world.Key),
		Name:      tr.DisplayName(),
		WorldName: entry.world.Name,
		Position:  index + 1,
		Total:     len(entry.world.Triggers),
		Key:       string(tr.Key),
		Direction: direction,
		Sentence:  buildTriggerSentence(entry, tr),
		Flags:     triggerFlags(entry, tr),
	}
}

func triggerFlags(entry preparedWorld, tr world.Trigger) []TriggerFlag {
	var flags []TriggerFlag
	if tr.CharacterID != "" {
		found := false
		for _, c := range entry.characters {
			if c.ID == tr.CharacterID {
				found = true
				break
			}
		}
		if !found {
			flags = append(flags, TriggerFlag{
				KindLabel:  "Character",
				MissingKey: string(tr.CharacterID),
				PlaceLabel: "is not in this World",
			})
		}
	}
	if tr.RoomID != "" {
		if _, ok := entry.world.Map.Room(tr.RoomID); !ok {
			flags = append(flags, TriggerFlag{
				KindLabel:  "Room",
				MissingKey: string(tr.RoomID),
				PlaceLabel: "is not on this World’s map",
			})
		}
	}
	return flags
}

func buildTriggerSentence(entry preparedWorld, tr world.Trigger) TriggerSentence {
	var roomLabel string
	var roomMissing bool
	if tr.RoomID != "" {
		if rm, ok := entry.world.Map.Room(tr.RoomID); ok {
			roomLabel = rm.Name
		} else {
			roomLabel = string(tr.RoomID)
			roomMissing = true
		}
	}
	var cond *TriggerCondition
	if tr.CharacterID != "" && tr.Requirement != nil {
		label, missing := string(tr.CharacterID), true
		for _, c := range entry.characters {
			if c.ID == tr.CharacterID {
				label, missing = c.Name, false
				break
			}
		}
		times := pluralCount(tr.Requirement.Threshold, "time", "times")
		cond = &TriggerCondition{
			CharacterLabel:   label,
			CharacterMissing: missing,
			ComparisonText:   ComparisonText(tr.Requirement.Operator, times),
		}
	}
	return TriggerSentence{
		RoomLabel:   roomLabel,
		RoomMissing: roomMissing,
		Condition:   cond,
		TriggerName: tr.DisplayName(),
		Repeat:      tr.Repeat,
	}
}

func ComparisonText(op world.RequirementOperator, times string) string {
	switch op {
	case world.OperatorEq:
		return times
	case world.OperatorLt:
		return "fewer than " + times
	case world.OperatorGte:
		return "at least " + times
	case world.OperatorLte:
		return "at most " + times
	case world.OperatorGt:
		return "more than " + times
	default:
		return times
	}
}

func PreviewURLFor(path string) string {
	if path == "" {
		return ""
	}
	if strings.HasPrefix(path, "/") || strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return path
	}
	return "/" + path
}

func cardThumb(sheet world.CardSheet) TreeThumb {
	return TreeThumb{
		Src:      PreviewURLFor(sheet.PreferredImage()),
		Initials: Initials(sheet.Name),
	}
}

func Initials(name string) string {
	fields := strings.Fields(name)
	var b strings.Builder
	for i := 0; i < len(fields) && i < 2; i++ {
		r, _ := utf8.DecodeRuneInString(fields[i])
		if r != utf8.RuneError {
			b.WriteRune(unicode.ToUpper(r))
		}
	}
	if b.Len() == 0 {
		return "?"
	}
	return b.String()
}

func TruncatedPreview(text string) string {
	const maxChars = 120
	text = strings.TrimSpace(strings.ReplaceAll(text, "\n", " "))
	runes := []rune(text)
	if len(runes) <= maxChars {
		return text
	}
	head := string(runes[:maxChars])
	if idx := strings.LastIndexByte(head, ' '); idx >= 0 {
		head = head[:idx]
	}
	head = strings.TrimRightFunc(head, func(r rune) bool {
		if unicode.IsSpace(r) {
			return true
		}
		return strings.ContainsRune(".,;:!?", r)
	})
	return head + "…"
}

func pluralWord(n int, singular, plural string) string {
	if n == 1 {
		return singular
	}
	return plural
}

func pluralCount(count int, singular, plural string) string {
	return strconv.Itoa(count) + " " + pluralWord(count, singular, plural)
}
