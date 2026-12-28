// Package prompt builds the messages of Narration, Impersonate, Options, Story memory writer,
// and Quantifier-adjacent calls. It is pure: no I/O and no clock, so equal inputs produce equal bytes.
package prompt

import (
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

// HistoryMessage is one Message of the story as prompt assembly sees it.
type HistoryMessage struct {
	ID   ident.MessageID
	Role ports.ChatRole
	Text string
}

// Options configures prompt assembly for an Options Agent call.
type Options struct {
	Direction string
	Count     int
}

// Narration holds all inputs for assembling a Narration, Impersonate, Options or Objective check
// prompt.
type Narration struct {
	World       world.World
	Persona     world.Persona
	Perspective string
	Tense       string
	Room        world.Room
	Present     []world.Character
	// Action is the Player Input of this call, already free of `{{user}}`.
	Action       string
	StartPremise string
	History      []HistoryMessage
	AuthorsNote  string
	// ObjectiveProgress places the blocks of the Objectives in the history, and names the current
	// ones for <Objective>. Calls that speak for the player omit them.
	ObjectiveProgress story.ObjectiveProgress
	// Nudges are the due nudge texts, in World Trigger order. Calls that speak for the player
	// and the Objective check show none.
	Nudges []string
	Guide  string
	// When Impersonate is true, the impersonate preset supplies the Persona's profile and scene
	// instructions, so <Persona> holds only extras and any Guide is suppressed.
	Impersonate             bool
	MemoryEntries           []story.MemoryEntry
	CardChanges             []story.CardChange
	LoadedEntries           story.LoadedEntries
	HeldByRepeatingTriggers []world.LoadedEntryKey
	Rewrite                 *Rewrite
	Options                 *Options
	// ObjectiveCheck is the question of the Objective check. A prompt that asks it gives no
	// <Objective> and no <Nudge>, which would tell the model what the author wants to happen.
	ObjectiveCheck string
	Preset         preset.Preset
}

// Built is an assembled prompt together with its Output token limit and the keyed entries rendered.
type Built struct {
	Messages        []ports.Message
	MaxTokens       int
	PromptedEntries []world.LoadedEntryKey
}

// ReservedCut holds a planned history cut and `<StoryMemory>` space for a prompt.
// Pass it to AssembleWithCut with the same inputs (except MemoryEntries).
type ReservedCut struct {
	cut         story.HistoryCut
	entryTokens []int
	memorySpace MemorySpace
}

// Cut returns the planned HistoryCut.
func (r ReservedCut) Cut() story.HistoryCut { return r.cut }

// EntryTokens returns the estimated token count of each history entry used in the cut.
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
		"prose, {{user}}'s Persona card, and established relationships with {{user}} is narrator reference " +
		"only — including lore, map data, and Character cards. Write only from what " +
		"{{user}} has directly seen, heard, or already knows in the story: refer to unintroduced people " +
		"and unseen places only by what the prose shows, never by reference names or unrevealed facts. " +
		"Output ONLY exactly {{option_count}} `<Suggestion>...</Suggestion>` blocks, one per option, with " +
		"no wrapper tags, preamble, or extra commentary."
	optionsClosingLine = "Based on the scene above, respond with options in the format " +
		"the system instructions specify. Each option is a possible player move — something the protagonist " +
		"could say or do next — not a story outcome or another character's reaction."
)

func hasSystemText(p preset.Preset) bool {
	return strings.TrimSpace(p.Role) != "" || strings.TrimSpace(p.Instructions) != ""
}

type resolvedCards struct {
	characters   []world.Character
	persona      world.Persona
	vars         preset.Vars
	system       string
	postHistory  string
	beforeLayers []string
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
	vars := preset.NewVars(persona.Name)
	vars.PersonaDescription = persona.Description
	vars.PersonaPersonality = persona.Personality
	vars.PersonaBackground = persona.Scenario
	vars.NarrativePerspective = r.n.Perspective
	vars.NarrativeTense = r.n.Tense
	vars.ResponseLength = preset.ResponseLengthText(r.n.Preset.ResponseLength)
	vars.StoryFrame = r.n.World.StoryFrame
	vars.WritingStyle = r.n.World.WritingStyle
	if r.n.Options != nil {
		vars.OptionCount = strconv.Itoa(r.n.Options.Count)
	}
	personaBlock := personaLayer(persona, vars)
	if r.n.Impersonate {
		personaBlock = personaExtrasLayer(persona, vars)
	}
	return resolvedCards{
		characters:  chars,
		persona:     persona,
		vars:        vars,
		system:      r.n.Preset.SystemText(r.n.World.GlobalRules, vars),
		postHistory: r.n.Preset.PostHistoryText(vars),
		beforeLayers: []string{
			characterCardsLayerWithPartners(chars, r.alwaysOnIDs, vars),
			personaBlock,
			worldLoreLayer(r.n.World, vars),
		},
	}
}

func (r *renderer) resolveCards(firstKept *ident.MessageID) resolvedCards {
	shown := story.CardChangesShownBefore(r.n.CardChanges, firstKept)
	if len(shown) == 0 {
		return r.base
	}
	chars, persona, _ := story.ApplyCardChanges(r.n.World.Characters, r.n.Persona, shown)
	return r.buildCards(chars, persona)
}

// ReserveCut plans the history cut and `<StoryMemory>` space for n under budget.
func ReserveCut(n Narration, budget Budget) ReservedCut {
	return newRenderer(n).reserveCut(budget, nil)
}

// ReserveCutWithin plans the cut while capping KeptFrom at maxKeptFrom so no uncovered Message
// leaves the prompt.
func ReserveCutWithin(n Narration, budget Budget, maxKeptFrom int) ReservedCut {
	return newRenderer(n).reserveCut(budget, &maxKeptFrom)
}

// AssembleWithCut renders n using reserved and validates the response token budget.
func AssembleWithCut(n Narration, budget Budget, reserved ReservedCut) (Built, error) {
	r := newRenderer(n)
	entries := r.historyEntries()
	parts, prompted := r.renderPromptInner(entries, reserved.cut.KeptFrom(), reserved.memorySpace, false)
	maxTokens, err := budget.ResponseTokens(MessageTokens(parts[0].Text), tokensAfterSystem(parts))
	if err != nil {
		return Built{}, err
	}
	return Built{Messages: parts, MaxTokens: maxTokens, PromptedEntries: prompted}, nil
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
	initial := r.resolveCards(initialKept)
	entries := r.historyEntries()
	systemTokens := MessageTokens(initial.system)
	fixedTokens := r.fixedTokens(initial)
	unreservedSpace := budget.HistorySpace(systemTokens, fixedTokens)
	unreserved := r.cutWithReserve(entries, budget, fixedTokens, systemTokens, MemorySpace{}, maxKeptFrom)
	// Without a drop the history starts at the first Message, so no entry is shown and a
	// <StoryMemory> block would only repeat the opening.
	if len(unreserved.cut.Blocks()) == 0 {
		return unreserved
	}
	reserve := NewMemorySpace(unreservedSpace / 2)
	return r.cutWithReserve(entries, budget, fixedTokens, systemTokens, reserve, maxKeptFrom)
}

func (r *renderer) cutWithReserve(
	entries []ports.Message,
	budget Budget,
	fixedTokens, systemTokens int,
	reserve MemorySpace,
	maxKeptFrom *int,
) ReservedCut {
	entryTokens := make([]int, len(entries))
	for i, entry := range entries {
		entryTokens[i] = MessageTokens(entry.Text)
	}
	space := budget.HistorySpace(systemTokens, fixedTokens+reserve.Tokens())
	cut := story.CutHistory(entryTokens, space)
	// Keep the guard block at 1 token so the search stays monotonic: only the opening renders.
	var guardSpace MemorySpace
	if reserve.IsSet() {
		guardSpace = NewMemorySpace(1)
	}
	cut.DropUntilFits(func(keptFrom int) bool {
		parts, _ := r.renderPromptInner(entries, keptFrom, guardSpace, false)
		allowed := max(budget.InputLimit()-MessageTokens(parts[0].Text), 0)
		return tokensAfterSystem(parts) <= allowed
	})
	if maxKeptFrom != nil {
		cut.ClampKeptFrom(*maxKeptFrom)
	}
	roomParts, _ := r.renderPromptInner(entries, cut.KeptFrom(), MemorySpace{}, reserve.IsSet())
	roomTokens := max(budget.InputLimit()-(MessageTokens(roomParts[0].Text)+tokensAfterSystem(roomParts)), 0)
	return ReservedCut{
		cut:         cut,
		entryTokens: entryTokens,
		memorySpace: reserve.AtMost(roomTokens),
	}
}

func (r *renderer) fixedTokens(cards resolvedCards) int {
	tags := historyOpen + historyClose + lastMessageOpen + lastMessageClose
	before := append(slices.Clone(cards.beforeLayers), startPremiseLayer(r.n.StartPremise))
	after := append(r.fixedAfterLayers(cards), closingLine)
	return EstimateTokens(joinLayers(before)) + EstimateTokens(joinLayers(after)) +
		EstimateTokens(tags) + fixedUserParts*messageOverhead
}

func (r *renderer) fixedAfterLayers(cards resolvedCards) []string {
	return []string{
		gameStateLayer(r.n.Room, cards.vars),
		charactersPresentLayer(r.n.Present),
		authorsNoteLayer(r.n.AuthorsNote, cards.vars),
		objectiveLayer(r.currentObjectives(), cards.vars),
		nudgeLayer(r.currentNudges(), cards.vars),
		cards.postHistory,
	}
}

// speaksForPlayer reports whether this call writes or offers words for the Persona:
// Options, Impersonate, or a Draft of an Input.
func (r *renderer) speaksForPlayer() bool {
	return r.n.Impersonate || (r.n.Rewrite != nil && r.n.Rewrite.Of == story.DraftOfInput) || r.n.Options != nil
}

// currentObjectives are the Objectives that <Objective> names. Calls that speak for the
// player omit the author's plan, and the Objective check only reads the story.
func (r *renderer) currentObjectives() []world.Objective {
	if r.speaksForPlayer() || r.n.ObjectiveCheck != "" {
		return nil
	}
	return r.n.ObjectiveProgress.Current(r.n.World.Objectives)
}

// currentNudges are the due nudges <Nudge> shows. Calls that speak for the player omit
// them, and the Objective check only reads the story.
func (r *renderer) currentNudges() []string {
	if r.speaksForPlayer() || r.n.ObjectiveCheck != "" {
		return nil
	}
	return r.n.Nudges
}

func (r *renderer) afterLayers(cards resolvedCards, lastKept *ports.Message) []string {
	if r.n.Rewrite != nil {
		layers := r.fixedAfterLayers(cards)
		return append(layers, closingLine, renderRewriteLayer(*r.n.Rewrite, cards.vars))
	}
	if r.n.Options != nil {
		layers := r.fixedAfterLayers(cards)
		return append(layers, optionsDirectionLayer(r.n.Options.Direction), closingLine, optionsClosingLine)
	}
	if r.n.ObjectiveCheck != "" {
		return append(r.fixedAfterLayers(cards), r.n.ObjectiveCheck)
	}
	inputInHistory := lastKept != nil && lastKept.Role == ports.RoleUser &&
		strings.TrimSpace(lastKept.Text) == strings.TrimSpace(r.n.Action)
	layers := r.fixedAfterLayers(cards)
	if !inputInHistory {
		layers = append(layers, playerInputLayer(r.n.Action))
	}
	guide := ""
	if !r.n.Impersonate {
		guide = guideLayer(r.n.Guide)
	}
	return append(layers, guide, closingLine)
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

func (r *renderer) renderPromptInner(
	entries []ports.Message,
	keptFrom int,
	memorySpace MemorySpace,
	excludePersistentPostCutFromKept bool,
) ([]ports.Message, []world.LoadedEntryKey) {
	kept := entries[min(keptFrom, len(entries)):]
	var firstKept *ident.MessageID
	if keptFrom < len(r.n.History) {
		id := r.n.History[keptFrom].ID
		firstKept = &id
	}
	cards := r.resolveCards(firstKept)
	placer := r.placer(cards)
	storyMemory, postCutLore, handledBeforeKept := r.buildStoryMemoryAndPostCut(
		cards, placer, keptFrom, firstKept, memorySpace, excludePersistentPostCutFromKept,
	)
	placements := placer.resolveLorePlacements(keptFrom, firstKept, handledBeforeKept)
	objectives := r.placeObjectives(cards.vars, keptFrom)

	visiblePartners := maps.Clone(r.alwaysOnIDs)
	before := append([]string(nil), cards.beforeLayers...)
	if len(placements.atOpening) > 0 {
		extendVisiblePartners(visiblePartners, placements.atOpening)
		before = append(before, renderLoadedLoreBlock(
			r.n.World,
			cards.characters,
			placements.atOpening,
			visiblePartners,
			loadedLoreAddedHeader,
			cards.vars,
		))
	}
	before = append(before, objectives.atOpening...)
	before = append(before, startPremiseLayer(r.n.StartPremise))
	before = append(before, storyMemory)
	if len(handledBeforeKept) > 0 {
		extendVisiblePartnersMap(visiblePartners, handledBeforeKept)
	}
	if postCutLore != "" {
		before = append(before, postCutLore)
	}
	before = append(before, objectives.postCut...)
	if len(kept) == 0 {
		before = append(before, emptyHistoryLayer(len(entries) == 0))
	}

	perKeptBlocks := placer.renderPerKeptBlocks(placements.perKept, visiblePartners)
	for i, block := range objectives.perKept {
		switch {
		case block == "":
		case perKeptBlocks[i] == "":
			perKeptBlocks[i] = block
		default:
			perKeptBlocks[i] += "\n" + block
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
	prompted := dedupeAndSortKeys(promptedCandidates)

	parts := []ports.Message{
		{Role: ports.RoleSystem, Text: cards.system},
		{Role: ports.RoleUser, Text: joinLayers(before)},
	}
	parts = appendWrappedKept(parts, wrapHistory(kept), perKeptBlocks)
	var lastKept *ports.Message
	if len(kept) > 0 {
		lastKept = &kept[len(kept)-1]
	}
	after := joinLayers(r.afterLayers(cards, lastKept))
	if after == "" {
		return parts, prompted
	}
	// Two user messages in a row would merge unpredictably on some providers.
	if last := &parts[len(parts)-1]; last.Role == ports.RoleUser {
		last.Text += "\n\n" + after
	} else {
		parts = append(parts, ports.Message{Role: ports.RoleUser, Text: after})
	}
	return parts, prompted
}

func (r *renderer) buildStoryMemoryAndPostCut(
	cards resolvedCards,
	placer lorePlacer,
	keptFrom int,
	firstKept *ident.MessageID,
	memorySpace MemorySpace,
	excludePersistentPostCutFromKept bool,
) (storyMemory, postCut string, handled map[world.LoadedEntryKey]bool) {
	shown := story.MemoryEntriesShownBefore(r.n.MemoryEntries, firstKept)
	if keptFrom == 0 {
		mem, _, _ := renderStoryMemoryFit(r.n.History, shown, memorySpace, func(int) (string, int) {
			return "", 0
		})
		return mem, "", nil
	}
	var shownIndices []int
	for idx, entry := range r.n.MemoryEntries {
		if firstKept == nil || entry.FirstMessageID < *firstKept {
			shownIndices = append(shownIndices, idx)
		}
	}
	if !memorySpace.IsSet() {
		if excludePersistentPostCutFromKept {
			return "", "", placer.postCutKeys(firstKept, nil)
		}
		return "", "", nil
	}
	persistentKeys := placer.postCutKeys(firstKept, nil)
	basePlacements := placer.resolveLorePlacements(keptFrom, firstKept, persistentKeys)
	basePartnersBeforeKept := maps.Clone(r.alwaysOnIDs)
	extendVisiblePartners(basePartnersBeforeKept, basePlacements.atOpening)
	extendVisiblePartnersMap(basePartnersBeforeKept, persistentKeys)

	mem, postCutBlock, chosenDropped := renderStoryMemoryFit(r.n.History, shown, memorySpace, func(dropped int) (string, int) {
		keys := placer.postCutKeys(firstKept, shownIndices[dropped:])
		partners := maps.Clone(r.alwaysOnIDs)
		extendVisiblePartnersMap(partners, keys)
		block := renderLoadedLoreBlock(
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
	return mem, postCutBlock, placer.postCutKeys(firstKept, shownIndices[chosenDropped:])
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

func appendWrappedKept(parts, wrapped []ports.Message, perKeptBlocks []string) []ports.Message {
	pendingLore := ""
	for i, part := range wrapped {
		lore := ""
		if i < len(perKeptBlocks) {
			lore = perKeptBlocks[i]
		}
		if pendingLore != "" {
			if part.Role == ports.RoleUser {
				part.Text = pendingLore + "\n\n" + part.Text
			} else {
				parts = append(parts, ports.Message{Role: ports.RoleUser, Text: pendingLore})
			}
			pendingLore = ""
		}
		if lore != "" && part.Role == ports.RoleUser {
			part.Text += "\n\n" + lore
		} else if lore != "" {
			pendingLore = lore
		}
		parts = append(parts, part)
	}
	if pendingLore != "" {
		parts = append(parts, ports.Message{Role: ports.RoleUser, Text: pendingLore})
	}
	return parts
}

func joinLayers(layers []string) string {
	var kept []string
	for _, layer := range layers {
		if layer != "" {
			kept = append(kept, layer)
		}
	}
	return strings.TrimRight(strings.Join(kept, layerSeparator), " \t\r\n")
}

func emptyHistoryLayer(noHistoryYet bool) string {
	body := "(History truncated to fit context window)"
	if noHistoryYet {
		body = "(No history yet - this is the start of the conversation)"
	}
	return historyOpen + body + historyClose + "\n"
}

func wrapHistory(kept []ports.Message) []ports.Message {
	messages := append([]ports.Message(nil), kept...)
	if len(messages) == 0 {
		return messages
	}
	last := len(messages) - 1
	if last > 0 {
		messages[0].Text = historyOpen + messages[0].Text
		messages[last-1].Text += historyClose
	}
	messages[last].Text = lastMessageOpen + messages[last].Text + lastMessageClose
	return messages
}

func tokensAfterSystem(parts []ports.Message) int {
	sum := 0
	for _, part := range parts[1:] {
		sum += MessageTokens(part.Text)
	}
	return sum
}
