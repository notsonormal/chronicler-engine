package prompt

import (
	"errors"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type HistoryMessage struct {
	ID    ident.MessageID
	Role  ports.ChatRole
	Text  string
	Runes int
}

func (m HistoryMessage) tokens() int {
	if m.Text != "" {
		return MessageTokens(m.Text)
	}
	return MessageTokensFromRunes(m.Runes)
}

type Options struct {
	Direction string
	Count     int
}

type Event struct {
	Direction   string
	CharacterID ident.CharacterID
}

type Narration struct {
	World             world.World
	Persona           world.Persona
	Perspective       string
	Tense             string
	Room              world.Room
	Present           []world.Character
	Action            string
	StartPremise      string
	History           []HistoryMessage
	AuthorsNote       string
	ObjectiveProgress story.ObjectiveProgress
	Nudges            []string
	Guide             string
	// Impersonate uses a preset that already supplies the Persona's profile and scene instructions.
	Impersonate             bool
	MemoryEntries           []story.MemoryEntry
	CardChanges             []story.CardChange
	PlayerChanges           []story.PlayerChange
	LoadedEntries           story.LoadedEntries
	HeldByRepeatingTriggers []world.LoadedEntryKey
	Rewrite                 *Rewrite
	Options                 *Options
	Event                   *Event
	// ObjectiveCheck omits <Objective> and <Nudge> so the check does not see what the author wants to happen.
	ObjectiveCheck string
	Preset         preset.Preset
}

type Built struct {
	Messages             []ports.Message
	Parts                []Part
	MaxTokens            int
	PromptedEntries      []world.LoadedEntryKey
	DroppedMemoryEntries []story.MemoryEntry
}

type Inspection struct {
	Built          Built
	Budget         Budget
	InputLimit     int
	SystemTokens   int
	PromptTokens   int
	KeptFrom       int
	HistorySpace   int
	HistoryUsed    int
	MemorySpace    int
	MemoryUsed     int
	SystemOverflow bool
	Overflow       *OverflowError
	Overlaid       story.OverlaidCards
	Vars           preset.Vars
	CardPartners   map[ident.CharacterID]map[ident.CharacterID]bool
}

// Pass ReservedCut to AssembleWithCut with the same inputs (except MemoryEntries).
type ReservedCut struct {
	cut         story.HistoryCut
	entryTokens []int
	memorySpace MemorySpace
}

func (r ReservedCut) Cut() story.HistoryCut { return r.cut }

func (r ReservedCut) EntryTokens() []int { return append([]int(nil), r.entryTokens...) }

const (
	historyOpen      = "<ConversationHistory>\n"
	historyClose     = "\n</ConversationHistory>"
	lastMessageOpen  = "<LatestMessage>\n"
	lastMessageClose = "\n</LatestMessage>"
	fixedUserParts   = 2

	optionsFallbackSystemPrompt = "You write pickable next options for {{user}} in a " +
		"story. Offer exactly {{option_count}} distinct, grounded options for what {{user}} can say or " +
		"do next in the current scene. Write only what {{user}} says, thinks, or does, in " +
		"{{narrative_perspective}} person and {{narrative_tense}} tense. Everything outside the story " +
		"prose, what <StartPremise> says {{user}} knows, {{user}}'s Persona card, and established " +
		"relationships with {{user}} is narrator reference " +
		"only — including lore, map data, and Character cards. Write only from what " +
		"{{user}} has directly seen, heard, or already knows in the story: refer to unintroduced people " +
		"and unseen places only by what the prose shows, never by reference names or unrevealed facts. " +
		"Output ONLY exactly {{option_count}} `<Option>...</Option>` blocks, one per option, with " +
		"no wrapper tags, preamble, or extra commentary."
	optionsClosingLine = "Based on the scene above, respond with options in the format " +
		"the system instructions specify. Each option is a possible player move — something the protagonist " +
		"could say or do next — not a story outcome or another character's reaction."
)

func hasSystemText(p preset.Preset) bool {
	return strings.TrimSpace(p.Role) != "" || strings.TrimSpace(p.Instructions) != ""
}

type resolvedCards struct {
	characters       []world.Character
	persona          world.Persona
	overlaid         story.OverlaidCards
	vars             preset.Vars
	rawVars          preset.Vars
	systemParts      []Part
	postHistoryParts []Part
	characterParts   []Part
	personaParts     []Part
	worldParts       []Part
}

type renderer struct {
	n           Narration
	base        resolvedCards
	alwaysOnIDs map[ident.CharacterID]bool
	scan        loreScan
	held        map[world.LoadedEntryKey]bool
}

func newRenderer(n Narration) *renderer {
	if n.Rewrite != nil {
		n.Impersonate = n.Rewrite.Of == story.DraftOfInput
		n.Guide = ""
	}
	if n.Impersonate {
		n.Guide = ""
	}
	if n.Options != nil && !hasSystemText(n.Preset) {
		n.Preset.Role = optionsFallbackSystemPrompt
	}
	alwaysOn := alwaysOnCharacterIDs(n.World.Characters, n.World.Lorebook)
	r := &renderer{
		n:           n,
		alwaysOnIDs: alwaysOn,
		scan:        newLoreScan(n),
		held:        keySet(n.HeldByRepeatingTriggers),
	}
	r.base = r.buildCards(n.World.Characters, n.Persona)
	return r
}

func (r *renderer) buildCards(chars []world.Character, persona world.Persona) resolvedCards {
	rawVars := preset.VarsFor(persona, world.Perspective(r.n.Perspective), world.Tense(r.n.Tense))
	rawVars.ResponseLength = preset.ResponseLengthText(r.n.Preset.ResponseLength)
	rawVars.StoryFrame = r.n.World.StoryFrame
	rawVars.WritingStyle = r.n.World.WritingStyle
	if r.n.Options != nil {
		rawVars.OptionCount = strconv.Itoa(r.n.Options.Count)
	}
	vars := EscapeVars(rawVars)
	personaBlock := personaParts(persona, chars, vars)
	if r.n.Impersonate {
		personaBlock = personaExtrasParts(persona, chars, vars)
	}
	sysParts := mapPresetParts(r.n.Preset.SystemParts(vars), r.n.Preset.ID, r.n.World.Key)
	postParts := mapPresetParts(r.n.Preset.PostHistoryParts(vars), r.n.Preset.ID, r.n.World.Key)
	return resolvedCards{
		characters:       chars,
		persona:          persona,
		vars:             vars,
		rawVars:          rawVars,
		systemParts:      sysParts,
		postHistoryParts: postParts,
		characterParts:   characterCardsPartsWithPartners(chars, r.alwaysOnIDs, vars),
		personaParts:     personaBlock,
		worldParts:       worldLoreParts(r.n.World, vars),
	}
}

func (r *renderer) resolveCards(firstKept *ident.MessageID, needMeta bool) resolvedCards {
	shown := story.CardChangesShownBefore(r.n.CardChanges, firstKept)
	if len(shown) == 0 && len(r.n.PlayerChanges) == 0 && !needMeta {
		return r.base
	}
	overlaid := story.OverlayCards(r.n.World.Characters, r.n.Persona, r.n.CardChanges, r.n.PlayerChanges, firstKept)
	cards := r.buildCards(overlaid.Characters, overlaid.Persona)
	cards.overlaid = overlaid
	return cards
}

func ReserveCut(n Narration, budget Budget) ReservedCut {
	return newRenderer(n).reserveCut(budget, nil)
}

// ReserveCutWithin keeps Messages not yet covered by Story Memory from being dropped.
func ReserveCutWithin(n Narration, budget Budget, maxKeptFrom int) ReservedCut {
	return newRenderer(n).reserveCut(budget, &maxKeptFrom)
}

// LowerBoundKeptFrom computes a safe lower bound on the KeptFrom index that ReserveCut
// will pick for n and budget. Entries before the bound only need ID, Role, and Runes.
func LowerBoundKeptFrom(n Narration, budget Budget) int {
	r := newRenderer(n)
	var initialKept *ident.MessageID
	if len(r.n.History) > 0 {
		id := r.n.History[0].ID
		initialKept = &id
	}
	initial := r.resolveCards(initialKept, false)
	entryTokens := r.historyEntryTokens()
	systemTokens := MessageTokens(partsText(initial.systemParts))
	fixedTokens := r.fixedTokens(initial)
	unreservedSpace := budget.HistorySpace(systemTokens, fixedTokens)
	cut1 := story.CutHistory(entryTokens, unreservedSpace)
	if cut1.KeptFrom() == 0 {
		return 0
	}
	reserve := NewMemorySpace(unreservedSpace / 2)
	reservedSpace := budget.HistorySpace(systemTokens, fixedTokens+reserve.Tokens())
	cut2 := story.CutHistory(entryTokens, reservedSpace)
	return min(cut1.KeptFrom(), cut2.KeptFrom())
}

// InspectCards returns the overlaid cards and rendered template variables for n
// without assembling a prompt, used when fallback context still shows editable cards.
func InspectCards(n Narration) Inspection {
	cards := newRenderer(n).resolveCards(nil, true)
	return Inspection{
		Overlaid: cards.overlaid,
		Vars:     cards.rawVars,
	}
}

func AssembleWithCut(n Narration, budget Budget, reserved ReservedCut) (Built, error) {
	built, _, _, _, err := newRenderer(n).buildWithCut(budget, reserved, false)
	if err != nil {
		return Built{}, err
	}
	return built, nil
}

func InspectWithCut(n Narration, budget Budget, reserved ReservedCut) Inspection {
	keptFrom := reserved.cut.KeptFrom()
	built, out, systemTokens, promptTokens, err := newRenderer(n).buildWithCut(budget, reserved, true)
	var overflow *OverflowError
	if err != nil {
		errors.As(err, &overflow)
		built.MaxTokens = 0
	}
	historyUsed := 0
	if keptFrom < len(reserved.entryTokens) {
		for _, tok := range reserved.entryTokens[keptFrom:] {
			historyUsed += tok
		}
	}
	return Inspection{
		Built:          built,
		Budget:         budget,
		InputLimit:     budget.InputLimit(),
		SystemTokens:   systemTokens,
		PromptTokens:   promptTokens,
		KeptFrom:       keptFrom,
		HistorySpace:   reserved.cut.HistorySpace(),
		HistoryUsed:    historyUsed,
		MemorySpace:    reserved.memorySpace.Tokens(),
		MemoryUsed:     out.memoryUsed,
		SystemOverflow: systemTokens+safetyMarginTokens+minInputBudgetTokens > budget.MaxContext,
		Overflow:       overflow,
		Overlaid:       out.overlaid,
		Vars:           out.rawVars,
		CardPartners:   out.cardPartners,
	}
}

func (r *renderer) buildWithCut(budget Budget, reserved ReservedCut, keepOnOverflow bool) (Built, renderOutcome, int, int, error) {
	entries := r.historyEntries()
	out := r.renderPromptInner(entries, reserved.cut.KeptFrom(), reserved.memorySpace, false, keepOnOverflow)
	systemTokens := MessageTokens(out.msgs[0].Text)
	afterTokens := tokensAfterSystem(out.msgs)
	maxTokens, err := budget.ResponseTokens(systemTokens, afterTokens)
	built := Built{
		Messages:             out.msgs,
		Parts:                out.parts,
		MaxTokens:            maxTokens,
		PromptedEntries:      out.prompted,
		DroppedMemoryEntries: out.droppedMemory,
	}
	return built, out, systemTokens, systemTokens + afterTokens, err
}

// Returns keyed Lore and Characters prompted at firstLeft that stop being prompted past lastLeft (with newEntries).
func DroppedByCut(n Narration, budget Budget, firstLeft, lastLeft ident.MessageID, newEntries []story.MemoryEntry) ([]ident.LoreKey, []ident.CharacterID) {
	fromKept, toKept := -1, -1
	for i, msg := range n.History {
		if msg.ID == firstLeft && fromKept < 0 {
			fromKept = i
		}
		if msg.ID == lastLeft {
			toKept = i + 1
		}
	}
	if fromKept < 0 || toKept <= fromKept {
		return nil, nil
	}
	rBefore := newRenderer(n)
	entriesBefore := rBefore.historyEntries()
	beforeOut := rBefore.renderPromptInner(entriesBefore, fromKept, rBefore.memorySpaceAt(entriesBefore, budget, fromKept), false, false)

	nAfter := n
	nAfter.MemoryEntries = append(slices.Clone(n.MemoryEntries), newEntries...)
	rAfter := newRenderer(nAfter)
	entriesAfter := rAfter.historyEntries()
	afterOut := rAfter.renderPromptInner(entriesAfter, toKept, rAfter.memorySpaceAt(entriesAfter, budget, toKept), false, false)

	afterSet := keySet(afterOut.prompted)
	var lore []ident.LoreKey
	var chars []ident.CharacterID
	for _, key := range beforeOut.prompted {
		if afterSet[key] || !n.World.Lorebook.IsKeyedEntry(key) {
			continue
		}
		if key.Kind == world.EntryCharacter {
			chars = append(chars, key.CharacterID)
		} else {
			lore = append(lore, key.LoreKey)
		}
	}
	return lore, chars
}

func (r *renderer) memorySpaceAt(entries []ports.Message, budget Budget, keptFrom int) MemorySpace {
	if keptFrom <= 0 {
		return MemorySpace{}
	}
	var initialKept *ident.MessageID
	if len(r.n.History) > 0 {
		id := r.n.History[0].ID
		initialKept = &id
	}
	initial := r.resolveCards(initialKept, false)
	systemTokens := MessageTokens(partsText(initial.systemParts))
	fixedTokens := r.fixedTokens(initial)
	reserve := NewMemorySpace(budget.HistorySpace(systemTokens, fixedTokens) / 2)
	roomOut := r.renderPromptInner(entries, keptFrom, MemorySpace{}, reserve.IsSet(), false)
	roomTokens := max(budget.InputLimit()-(MessageTokens(roomOut.msgs[0].Text)+tokensAfterSystem(roomOut.msgs)), 0)
	return reserve.AtMost(roomTokens)
}

func (r *renderer) historyEntries() []ports.Message {
	entries := make([]ports.Message, len(r.n.History))
	for i, past := range r.n.History {
		entries[i] = ports.Message{Role: past.Role, Text: past.Text}
	}
	return entries
}

func (r *renderer) reserveCut(budget Budget, maxKeptFrom *int) ReservedCut {
	var initialKept *ident.MessageID
	if len(r.n.History) > 0 {
		id := r.n.History[0].ID
		initialKept = &id
	}
	initial := r.resolveCards(initialKept, false)
	entries := r.historyEntries()
	systemTokens := MessageTokens(partsText(initial.systemParts))
	fixedTokens := r.fixedTokens(initial)
	unreservedSpace := budget.HistorySpace(systemTokens, fixedTokens)
	unreserved := r.cutWithReserve(entries, budget, fixedTokens, systemTokens, MemorySpace{}, maxKeptFrom)
	// Without a drop, history[0] is still in the prompt and <StoryMemory> would repeat it.
	if len(unreserved.cut.Blocks()) == 0 {
		return unreserved
	}
	reserve := NewMemorySpace(unreservedSpace / 2)
	return r.cutWithReserve(entries, budget, fixedTokens, systemTokens, reserve, maxKeptFrom)
}

func (r *renderer) historyEntryTokens() []int {
	tokens := make([]int, len(r.n.History))
	for i, msg := range r.n.History {
		tokens[i] = msg.tokens()
	}
	return tokens
}

func (r *renderer) cutWithReserve(
	entries []ports.Message,
	budget Budget,
	fixedTokens, systemTokens int,
	reserve MemorySpace,
	maxKeptFrom *int,
) ReservedCut {
	entryTokens := r.historyEntryTokens()
	space := budget.HistorySpace(systemTokens, fixedTokens+reserve.Tokens())
	cut := story.CutHistory(entryTokens, space)
	// A 1-token guard keeps the search monotonic because only <Opening> renders.
	var guardSpace MemorySpace
	if reserve.IsSet() {
		guardSpace = NewMemorySpace(1)
	}
	cut.DropUntilFits(func(keptFrom int) bool {
		out := r.renderPromptInner(entries, keptFrom, guardSpace, false, false)
		allowed := max(budget.InputLimit()-MessageTokens(out.msgs[0].Text), 0)
		return tokensAfterSystem(out.msgs) <= allowed
	})
	if maxKeptFrom != nil {
		cut.ClampKeptFrom(*maxKeptFrom)
	}
	roomOut := r.renderPromptInner(entries, cut.KeptFrom(), MemorySpace{}, reserve.IsSet(), false)
	roomTokens := max(budget.InputLimit()-(MessageTokens(roomOut.msgs[0].Text)+tokensAfterSystem(roomOut.msgs)), 0)
	return ReservedCut{
		cut:         cut,
		entryTokens: entryTokens,
		memorySpace: reserve.AtMost(roomTokens),
	}
}

func (r *renderer) fixedTokens(cards resolvedCards) int {
	tags := historyOpen + historyClose + lastMessageOpen + lastMessageClose
	before := joinPartGroupsText(cards.characterParts, cards.personaParts, cards.worldParts, startPremiseParts(r.n.StartPremise))
	afterGroups := append(r.fixedAfterPartGroups(cards), []Part{{Kind: PartClosing, Text: closingLine}})
	after := joinPartGroupsText(afterGroups...)
	return EstimateTokens(before) + EstimateTokens(after) +
		EstimateTokens(tags) + fixedUserParts*messageOverhead
}

func (r *renderer) fixedAfterPartGroups(cards resolvedCards) [][]Part {
	return [][]Part{
		gameStateParts(r.n.Room, cards.vars),
		r.charactersPresent(),
		authorsNoteParts(r.n.AuthorsNote, cards.vars),
		objectiveParts(r.currentObjectives(), cards.vars),
		nudgeParts(r.currentNudges(), cards.vars),
		cards.postHistoryParts,
	}
}

func (r *renderer) speaksForPlayer() bool {
	return r.n.Impersonate || r.n.Options != nil
}

// The list gives real names, and Options then uses a name before the story has said it.
func (r *renderer) charactersPresent() []Part {
	if r.speaksForPlayer() {
		return nil
	}
	return charactersPresentParts(r.n.Present)
}

func (r *renderer) currentObjectives() []world.Objective {
	if r.speaksForPlayer() || r.n.ObjectiveCheck != "" {
		return nil
	}
	return r.n.ObjectiveProgress.Current(r.n.World.Objectives)
}

func (r *renderer) currentNudges() []string {
	if r.speaksForPlayer() || r.n.ObjectiveCheck != "" {
		return nil
	}
	return r.n.Nudges
}

func (r *renderer) afterLayerGroups(cards resolvedCards, lastKept *ports.Message) [][]Part {
	groups := r.fixedAfterPartGroups(cards)
	if r.n.Rewrite != nil {
		return append(groups,
			[]Part{{Kind: PartClosing, Name: "Dramatic irony closing", Text: closingLine}},
			renderRewriteParts(*r.n.Rewrite, cards.vars),
		)
	}
	if r.n.Options != nil {
		return append(groups,
			optionsDirectionParts(r.n.Options.Direction),
			[]Part{{Kind: PartClosing, Name: "Dramatic irony closing", Text: closingLine}},
			[]Part{{Kind: PartOptionsClosing, Name: "Options closing", Text: optionsClosingLine}},
		)
	}
	if r.n.ObjectiveCheck != "" {
		return append(groups, []Part{{Kind: PartObjectiveCheck, Name: "Objective check", Text: r.n.ObjectiveCheck}})
	}
	if r.n.Event != nil {
		groups = append(groups, eventParts(r.n.Event.Direction))
		return append(groups, []Part{{Kind: PartClosing, Name: "Dramatic irony closing", Text: closingLine}})
	}
	inputInHistory := lastKept != nil && lastKept.Role == ports.RoleUser &&
		strings.TrimSpace(lastKept.Text) == strings.TrimSpace(r.n.Action)
	if !inputInHistory {
		groups = append(groups, playerInputParts(r.n.Action))
	}
	if !r.n.Impersonate {
		groups = append(groups, guideParts(r.n.Guide))
	}
	return append(groups, []Part{{Kind: PartClosing, Name: "Dramatic irony closing", Text: closingLine}})
}

func (r *renderer) placer(cards resolvedCards) lorePlacer {
	return lorePlacer{
		world:                   r.n.World,
		allCharacters:           cards.characters,
		history:                 r.n.History,
		loadedEntries:           r.n.LoadedEntries,
		heldByRepeatingTriggers: r.held,
		vars:                    cards.vars,
		scan:                    r.scan,
	}
}

type renderOutcome struct {
	msgs          []ports.Message
	parts         []Part
	prompted      []world.LoadedEntryKey
	droppedMemory []story.MemoryEntry
	memoryUsed    int
	overlaid      story.OverlaidCards
	rawVars       preset.Vars
	cardPartners  map[ident.CharacterID]map[ident.CharacterID]bool
}

func (r *renderer) renderPromptInner(
	entries []ports.Message,
	keptFrom int,
	memorySpace MemorySpace,
	excludePersistentPostCutFromKept bool,
	needMeta bool,
) renderOutcome {
	keptStart := min(keptFrom, len(entries))
	kept := entries[keptStart:]
	keptHist := r.n.History[min(keptFrom, len(r.n.History)):]
	var firstKept *ident.MessageID
	if keptFrom < len(r.n.History) {
		id := r.n.History[keptFrom].ID
		firstKept = &id
	}
	cards := r.resolveCards(firstKept, needMeta)
	placer := r.placer(cards)
	storyMemory, postCutLore, handledBeforeKept, droppedMemory, memoryUsed := r.buildStoryMemoryAndPostCut(
		cards, placer, keptFrom, firstKept, memorySpace, excludePersistentPostCutFromKept,
	)
	placements := placer.resolveLorePlacements(keptFrom, firstKept, handledBeforeKept)
	var extraEventCardKey *world.LoadedEntryKey
	if r.n.Event != nil && r.n.Event.CharacterID != "" {
		id := r.n.Event.CharacterID
		key := world.CharacterEntryKey(id)
		if hasCharacterID(cards.characters, id) && !r.alwaysOnIDs[id] && !isEntryPlaced(placements, handledBeforeKept, key) {
			if len(placements.perKept) > 0 {
				lastIdx := len(placements.perKept) - 1
				placements.perKept[lastIdx] = append(placements.perKept[lastIdx], key)
			} else {
				extraEventCardKey = &key
			}
		}
	}
	objectives := r.placeObjectives(cards.vars, keptFrom)

	var cardPartners map[ident.CharacterID]map[ident.CharacterID]bool
	recordPartners := func(charIDs []world.LoadedEntryKey, partners map[ident.CharacterID]bool) {
		if !needMeta {
			return
		}
		if cardPartners == nil {
			cardPartners = make(map[ident.CharacterID]map[ident.CharacterID]bool)
		}
		snap := maps.Clone(partners)
		for _, k := range charIDs {
			if k.Kind == world.EntryCharacter {
				cardPartners[k.CharacterID] = snap
			}
		}
	}
	if needMeta {
		cardPartners = make(map[ident.CharacterID]map[ident.CharacterID]bool)
		baseSnap := maps.Clone(r.alwaysOnIDs)
		for id := range r.alwaysOnIDs {
			cardPartners[id] = baseSnap
		}
	}

	visiblePartners := maps.Clone(r.alwaysOnIDs)
	beforeGroups := [][]Part{
		cards.characterParts,
		cards.personaParts,
		cards.worldParts,
	}
	if len(placements.atOpening) > 0 {
		extendVisiblePartners(visiblePartners, placements.atOpening)
		recordPartners(placements.atOpening, visiblePartners)
		beforeGroups = append(beforeGroups, renderLoadedLoreParts(
			r.n.World,
			cards.characters,
			placements.atOpening,
			visiblePartners,
			loadedLoreAddedHeader,
			cards.vars,
		))
	}
	beforeGroups = append(beforeGroups, objectives.atOpening...)
	beforeGroups = append(beforeGroups, startPremiseParts(r.n.StartPremise), storyMemory)
	if len(handledBeforeKept) > 0 {
		extendVisiblePartnersMap(visiblePartners, handledBeforeKept)
		if needMeta {
			postCutPartners := maps.Clone(r.alwaysOnIDs)
			extendVisiblePartnersMap(postCutPartners, handledBeforeKept)
			recordPartners(mapKeys(handledBeforeKept), postCutPartners)
		}
	}
	if len(postCutLore) > 0 {
		beforeGroups = append(beforeGroups, postCutLore)
	}
	beforeGroups = append(beforeGroups, objectives.postCut...)
	if len(kept) == 0 {
		beforeGroups = append(beforeGroups, emptyHistoryParts(len(entries) == 0))
	}

	perKeptBlocks := placer.renderPerKeptParts(placements.perKept, visiblePartners)
	if needMeta {
		trackPartners := maps.Clone(r.alwaysOnIDs)
		extendVisiblePartners(trackPartners, placements.atOpening)
		extendVisiblePartnersMap(trackPartners, handledBeforeKept)
		for _, keys := range placements.perKept {
			if len(keys) == 0 {
				continue
			}
			extendVisiblePartners(trackPartners, keys)
			recordPartners(keys, trackPartners)
		}
	}
	for i, objParts := range objectives.perKept {
		switch {
		case len(objParts) == 0:
		case len(perKeptBlocks[i]) == 0:
			perKeptBlocks[i] = objParts
		default:
			last := len(perKeptBlocks[i]) - 1
			perKeptBlocks[i][last].Text += "\n"
			perKeptBlocks[i] = append(perKeptBlocks[i], objParts...)
		}
	}
	promptedCandidates := objectives.prompted
	for _, key := range placements.atOpening {
		if placer.rendersKeyedEntry(key) {
			promptedCandidates = append(promptedCandidates, key)
		}
	}
	for key := range handledBeforeKept {
		if placer.rendersKeyedEntry(key) {
			promptedCandidates = append(promptedCandidates, key)
		}
	}
	for _, keys := range placements.perKept {
		for _, key := range keys {
			if placer.rendersKeyedEntry(key) {
				promptedCandidates = append(promptedCandidates, key)
			}
		}
	}
	var extraEventLore []Part
	if extraEventCardKey != nil && placer.rendersKeyedEntry(*extraEventCardKey) {
		extendVisiblePartners(visiblePartners, []world.LoadedEntryKey{*extraEventCardKey})
		recordPartners([]world.LoadedEntryKey{*extraEventCardKey}, visiblePartners)
		extraEventLore = renderLoadedLoreParts(
			r.n.World,
			cards.characters,
			[]world.LoadedEntryKey{*extraEventCardKey},
			visiblePartners,
			loadedLoreAddedHeader,
			cards.vars,
		)
		promptedCandidates = append(promptedCandidates, *extraEventCardKey)
	}
	prompted := dedupeAndSortKeys(promptedCandidates)

	roles := make([]ports.ChatRole, 2, 2+len(kept)+2)
	roles[0] = ports.RoleSystem
	roles[1] = ports.RoleUser
	parts := make([]Part, 0, 24+len(kept))
	parts = appendPartsAt(parts, 0, cards.systemParts)
	parts = appendLayerGroups(parts, 1, beforeGroups...)
	roles, parts = appendWrappedKeptParts(roles, parts, kept, keptHist, perKeptBlocks)
	var lastKept *ports.Message
	if len(kept) > 0 {
		lastKept = &kept[len(kept)-1]
	}
	afterGroups := r.afterLayerGroups(cards, lastKept)
	if len(extraEventLore) > 0 {
		afterGroups = append([][]Part{extraEventLore}, afterGroups...)
	}
	afterParts := appendLayerGroups(nil, 0, afterGroups...)
	if len(afterParts) > 0 {
		// Two user messages in a row would merge unpredictably on some providers.
		var msgIdx int
		if roles[len(roles)-1] == ports.RoleUser {
			msgIdx = len(roles) - 1
			afterParts[0].Text = layerSeparator + afterParts[0].Text
		} else {
			msgIdx = len(roles)
			roles = append(roles, ports.RoleUser)
		}
		parts = appendPartsAt(parts, msgIdx, afterParts)
	}
	return renderOutcome{
		msgs:          buildMessages(roles, parts),
		parts:         parts,
		prompted:      prompted,
		droppedMemory: droppedMemory,
		memoryUsed:    memoryUsed,
		overlaid:      cards.overlaid,
		rawVars:       cards.rawVars,
		cardPartners:  cardPartners,
	}
}

func isEntryPlaced(placements lorePlacements, handledBeforeKept map[world.LoadedEntryKey]bool, key world.LoadedEntryKey) bool {
	if handledBeforeKept[key] || slices.Contains(placements.atOpening, key) {
		return true
	}
	for _, keys := range placements.perKept {
		if slices.Contains(keys, key) {
			return true
		}
	}
	return false
}

func (r *renderer) buildStoryMemoryAndPostCut(
	cards resolvedCards,
	placer lorePlacer,
	keptFrom int,
	firstKept *ident.MessageID,
	memorySpace MemorySpace,
	excludePersistentPostCutFromKept bool,
) (storyMemory, postCut []Part, handled map[world.LoadedEntryKey]bool, dropped []story.MemoryEntry, memoryUsed int) {
	shown := story.MemoryEntriesShownBefore(r.n.MemoryEntries, firstKept)
	if keptFrom == 0 {
		mem, _, _, used := renderStoryMemoryFitParts(r.n.History, shown, memorySpace, func(int) ([]Part, int) {
			return nil, 0
		})
		return mem, nil, nil, nil, used
	}
	var shownIndices []int
	for idx, entry := range r.n.MemoryEntries {
		if firstKept == nil || entry.FirstMessageID < *firstKept {
			shownIndices = append(shownIndices, idx)
		}
	}
	if !memorySpace.IsSet() {
		if excludePersistentPostCutFromKept {
			return nil, nil, placer.postCutKeys(firstKept, nil), nil, 0
		}
		var allDropped []story.MemoryEntry
		if len(shown) > 0 {
			allDropped = slices.Clone(shown)
		}
		return nil, nil, nil, allDropped, 0
	}
	persistentKeys := placer.postCutKeys(firstKept, nil)
	basePlacements := placer.resolveLorePlacements(keptFrom, firstKept, persistentKeys)
	basePartnersBeforeKept := maps.Clone(r.alwaysOnIDs)
	extendVisiblePartners(basePartnersBeforeKept, basePlacements.atOpening)
	extendVisiblePartnersMap(basePartnersBeforeKept, persistentKeys)

	mem, postCutParts, chosenDropped, used := renderStoryMemoryFitParts(r.n.History, shown, memorySpace, func(dropped int) ([]Part, int) {
		keys := placer.postCutKeys(firstKept, shownIndices[dropped:])
		partners := maps.Clone(r.alwaysOnIDs)
		extendVisiblePartnersMap(partners, keys)
		block := renderLoadedLoreParts(
			r.n.World,
			cards.characters,
			mapKeys(keys),
			partners,
			loadedLorePostCutHeader,
			cards.vars,
		)
		extraTokens := placer.extraPartnerDeltaTokens(basePlacements, basePartnersBeforeKept, persistentKeys, keys)
		return block, extraTokens
	})
	var droppedEntries []story.MemoryEntry
	if chosenDropped > 0 {
		droppedEntries = slices.Clone(shown[:chosenDropped])
	}
	return mem, postCutParts, placer.postCutKeys(firstKept, shownIndices[chosenDropped:]), droppedEntries, used
}

func mapKeys(set map[world.LoadedEntryKey]bool) []world.LoadedEntryKey {
	if len(set) == 0 {
		return nil
	}
	out := make([]world.LoadedEntryKey, 0, len(set))
	for key := range set {
		out = append(out, key)
	}
	return out
}

func appendPartsAt(parts []Part, msgIdx int, src []Part) []Part {
	for _, p := range src {
		p.Message = msgIdx
		parts = append(parts, p)
	}
	return parts
}

func appendWrappedKeptParts(
	roles []ports.ChatRole,
	parts []Part,
	kept []ports.Message,
	keptHist []HistoryMessage,
	perKeptBlocks [][]Part,
) ([]ports.ChatRole, []Part) {
	var pendingLore []Part
	last := len(kept) - 1
	for i, msg := range kept {
		text := EscapeXML(msg.Text)
		if last > 0 {
			if i == 0 {
				text = historyOpen + text
			}
			if i == last-1 {
				text += historyClose
			}
		}
		if i == last {
			text = lastMessageOpen + text + lastMessageClose
		}
		msgIDStr := strconv.FormatInt(int64(keptHist[i].ID), 10)
		msgPart := Part{
			Kind: PartMessage,
			Item: msgIDStr,
			Name: "Message #" + msgIDStr,
			Text: text,
		}
		var lore []Part
		if i < len(perKeptBlocks) {
			lore = perKeptBlocks[i]
		}
		if len(pendingLore) > 0 {
			if msg.Role == ports.RoleUser {
				msgIdx := len(roles)
				roles = append(roles, msg.Role)
				pendingLore[len(pendingLore)-1].Text += layerSeparator
				parts = appendPartsAt(parts, msgIdx, pendingLore)
				pendingLore = nil
				msgPart.Message = msgIdx
				parts = append(parts, msgPart)
				if len(lore) > 0 {
					lore[0].Text = layerSeparator + lore[0].Text
					parts = appendPartsAt(parts, msgIdx, lore)
				}
				continue
			}
			loreIdx := len(roles)
			roles = append(roles, ports.RoleUser)
			parts = appendPartsAt(parts, loreIdx, pendingLore)
			pendingLore = nil
		}
		msgIdx := len(roles)
		roles = append(roles, msg.Role)
		msgPart.Message = msgIdx
		parts = append(parts, msgPart)
		if len(lore) > 0 {
			if msg.Role == ports.RoleUser {
				lore[0].Text = layerSeparator + lore[0].Text
				parts = appendPartsAt(parts, msgIdx, lore)
			} else {
				pendingLore = lore
			}
		}
	}
	if len(pendingLore) > 0 {
		loreIdx := len(roles)
		roles = append(roles, ports.RoleUser)
		parts = appendPartsAt(parts, loreIdx, pendingLore)
	}
	return roles, parts
}

func emptyHistoryParts(noHistoryYet bool) []Part {
	body := "(History truncated to fit context window)"
	if noHistoryYet {
		body = "(No history yet - this is the start of the conversation)"
	}
	return []Part{{Kind: PartHistoryEmpty, Name: "History note", Text: historyOpen + body + historyClose + "\n"}}
}

func tokensAfterSystem(parts []ports.Message) int {
	sum := 0
	for _, part := range parts[1:] {
		sum += MessageTokens(part.Text)
	}
	return sum
}
