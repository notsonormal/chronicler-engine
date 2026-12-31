package views

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/application/storyview"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type ContextSliceKind string

const (
	SliceCharactersAndPersona ContextSliceKind = "characters"
	SliceLore                 ContextSliceKind = "lore"
	SliceObjectives           ContextSliceKind = "objectives"
	SliceStoryMemory          ContextSliceKind = "story_memory"
	SliceMessages             ContextSliceKind = "messages"
	SliceNotes                ContextSliceKind = "notes"
	SliceInstructions         ContextSliceKind = "instructions"
)

type ContextMeter struct {
	UsedTokens   int
	BudgetTokens int
	LeftTokens   int
	Active       bool
}

type ContextWindow struct {
	ConnectionName         string
	MaxContextTokens       int
	InputLimitTokens       int
	UsedTokens             int
	FreeTokens             int
	ReservedForReplyTokens int
	Overflow               bool
	OverflowByTokens       int
	OverflowParts          []string
	OverflowLine           string
}

type ContextField struct {
	Label          string
	Value          string
	CardChange     bool
	CardChangeNote string
	PlayerChange   bool
}

type ContextItem struct {
	Kind                 string
	ID                   string
	Name                 string
	StatusNote           string
	EditTargetKind       story.CardTargetKind
	EditTargetID         string
	HasCardChange        bool
	HasPlayerChange      bool
	ChangedSinceCall     bool
	ChangedSinceCallNote string
	Tokens               int
	Fields               []ContextField
}

type ContextSlice struct {
	Kind             ContextSliceKind
	Label            string
	Tokens           int
	Count            int
	TooLarge         bool
	ChangedSinceCall bool
	Items            []ContextItem
}

type ContextExcludedItem struct {
	ID             string
	Name           string
	Reason         string
	EditTargetKind story.CardTargetKind
	EditTargetID   string
	Tokens         int
	Fields         []ContextField
}

type ContextExcludedGroup struct {
	Kind  string
	Label string
	Count int
	Items []ContextExcludedItem
}

type ContextNotInPrompt struct {
	TotalCount int
	Groups     []ContextExcludedGroup
}

type ContextView struct {
	GameID          ident.GameID
	GameDisplayName string
	IsBusy          bool
	BusyNotice      string
	ForecastNotice  string
	Missing         *failure.Failure
	Window          ContextWindow
	HistorySpace    ContextMeter
	StoryMemory     ContextMeter
	Slices          []ContextSlice
	NotInPrompt     ContextNotInPrompt
}

const (
	contextBusyNotice     = "A Job is running. Context shows what is stored now and refreshes when it finishes."
	contextForecastNotice = "Forecast for the next narrator call. Token sizes are estimates; your next Action can load keyed Lore entries or push a Message out of History space."
	standInLabel          = "your next Action"
)

func (r *Reader) Context(ctx context.Context, gameID ident.GameID, busy bool) (ContextView, error) {
	if r.storyView == nil {
		return ContextView{}, errors.New("views: story view reader is not configured")
	}
	isBusy := busy
	if !isBusy && r.engine != nil {
		isBusy = r.IsBusy(ctx, gameID)
	}
	next, err := r.storyView.NextNarratorPrompt(ctx, gameID, "")
	if err != nil {
		return ContextView{}, err
	}
	return buildContextView(next, isBusy), nil
}

func buildContextView(next storyview.NextNarrator, isBusy bool) ContextView {
	var busyNotice string
	if isBusy {
		busyNotice = contextBusyNotice
	}
	if next.Missing != nil {
		return ContextView{
			GameID:          next.GameID,
			GameDisplayName: next.GameDisplayName,
			IsBusy:          isBusy,
			BusyNotice:      busyNotice,
			Missing:         next.Missing,
			Slices:          missingContextCardSlices(next),
		}
	}
	insp := next.Inspection
	slicesOut := orderedContextSlices()
	sliceIdx := make(map[ContextSliceKind]int, len(slicesOut))
	for i, s := range slicesOut {
		sliceIdx[s.Kind] = i
	}
	idx := newContextLookup(next)
	for _, part := range insp.Built.Parts {
		kind := sliceKindForPartKind(part.Kind)
		item := contextItemForPart(next, idx, part)
		si := sliceIdx[kind]
		slicesOut[si].Items = append(slicesOut[si].Items, item)
		slicesOut[si].Count++
		slicesOut[si].Tokens += item.Tokens
	}
	window := buildContextWindow(next, slicesOut)
	histLeft := max(insp.HistorySpace-insp.HistoryUsed, 0)
	memLeft := max(insp.MemorySpace-insp.MemoryUsed, 0)
	return ContextView{
		GameID:          next.GameID,
		GameDisplayName: next.GameDisplayName,
		IsBusy:          isBusy,
		BusyNotice:      busyNotice,
		ForecastNotice:  contextForecastNotice,
		Window:          window,
		HistorySpace: ContextMeter{
			UsedTokens:   insp.HistoryUsed,
			BudgetTokens: insp.HistorySpace,
			LeftTokens:   histLeft,
			Active:       true,
		},
		StoryMemory: ContextMeter{
			UsedTokens:   insp.MemoryUsed,
			BudgetTokens: insp.MemorySpace,
			LeftTokens:   memLeft,
			Active:       insp.MemorySpace > 0,
		},
		Slices:      slicesOut,
		NotInPrompt: buildNotInPrompt(next),
	}
}

func missingContextCardSlices(next storyview.NextNarrator) []ContextSlice {
	n := next.Narration
	insp := next.Inspection
	if n.World.Key == "" || n.Persona.Key == "" {
		return nil
	}
	worldChars := make(map[ident.CharacterID]bool, len(n.World.Characters))
	for _, ch := range n.World.Characters {
		worldChars[ch.ID] = true
	}
	msgOrdinal := buildMessageOrdinalsFromRows(next.SavedRows)

	items := make([]ContextItem, 0, len(insp.Overlaid.CharacterMeta)+1)
	for _, meta := range insp.Overlaid.CharacterMeta {
		cid := meta.TargetID
		kind := string(prompt.PartCharacter)
		modeLabel := "Always on"
		if n.World.Lorebook.IsCharacterKeyed(cid) {
			kind = string(prompt.PartLoadedCharacter)
			modeLabel = "Keyed"
		}
		item := buildCardContextItem(kind, string(meta.TargetID), modeLabel, 0, meta, insp.Vars, nil, worldChars, msgOrdinal)
		if worldChars[cid] {
			item.EditTargetKind = story.CardCharacter
			item.EditTargetID = string(meta.TargetID)
		}
		items = append(items, item)
	}
	item := buildCardContextItem(string(prompt.PartPersona), string(n.Persona.Key), "Always on", 0, insp.Overlaid.PersonaMeta, insp.Vars, nil, nil, msgOrdinal)
	item.EditTargetKind = story.CardPersona
	item.EditTargetID = ""
	items = append(items, item)
	return []ContextSlice{{
		Kind:  SliceCharactersAndPersona,
		Label: "Characters & Persona",
		Count: len(items),
		Items: items,
	}}
}

func orderedContextSlices() []ContextSlice {
	return []ContextSlice{
		{Kind: SliceCharactersAndPersona, Label: "Characters & Persona"},
		{Kind: SliceLore, Label: "Lore"},
		{Kind: SliceObjectives, Label: "Objectives"},
		{Kind: SliceStoryMemory, Label: "Story memory"},
		{Kind: SliceMessages, Label: "Messages"},
		{Kind: SliceNotes, Label: "World & State"},
		{Kind: SliceInstructions, Label: "Instructions"},
	}
}

type contextLookup struct {
	worldChars map[ident.CharacterID]bool
	charMeta   map[string]story.CardOverlayMetadata
	lore       map[ident.LoreKey]world.LoreEntry
	objectives map[ident.ObjectiveKey]world.Objective
	memory     map[string]story.MemoryEntry
	history    map[ident.MessageID]prompt.HistoryMessage
	savedRows  map[ident.MessageID]story.Row
	msgOrdinal map[ident.MessageID]int
}

func newContextLookup(next storyview.NextNarrator) contextLookup {
	n := next.Narration
	insp := next.Inspection
	l := contextLookup{
		worldChars: make(map[ident.CharacterID]bool, len(n.World.Characters)),
		charMeta:   make(map[string]story.CardOverlayMetadata, len(insp.Overlaid.CharacterMeta)),
		lore:       make(map[ident.LoreKey]world.LoreEntry, len(n.World.Lorebook.Entries)),
		objectives: make(map[ident.ObjectiveKey]world.Objective, len(n.World.Objectives)),
		memory:     indexMemoryEntries(n.MemoryEntries),
		history:    make(map[ident.MessageID]prompt.HistoryMessage, len(n.History)),
		savedRows:  make(map[ident.MessageID]story.Row, len(next.SavedRows)),
		msgOrdinal: buildMessageOrdinalsFromRows(next.SavedRows),
	}
	for _, ch := range n.World.Characters {
		l.worldChars[ch.ID] = true
	}
	for _, meta := range insp.Overlaid.CharacterMeta {
		l.charMeta[string(meta.TargetID)] = meta
	}
	for _, entry := range n.World.Lorebook.Entries {
		l.lore[entry.Key] = entry
	}
	for _, obj := range n.World.Objectives {
		l.objectives[obj.Key] = obj
	}
	for _, msg := range n.History {
		l.history[msg.ID] = msg
	}
	for _, row := range next.SavedRows {
		l.savedRows[row.ID] = row
	}
	return l
}

func buildMessageOrdinalsFromRows(rows []story.Row) map[ident.MessageID]int {
	msgOrdinal := make(map[ident.MessageID]int, len(rows))
	for i, row := range rows {
		msgOrdinal[row.ID] = i + 1
	}
	return msgOrdinal
}

func buildMessageOrdinalsFromOutline(outline []story.OutlineRow) (map[ident.MessageID]int, map[string]string) {
	msgOrdinal := make(map[ident.MessageID]int, len(outline))
	msgNames := make(map[string]string, len(outline))
	for i, row := range outline {
		ord := i + 1
		msgOrdinal[row.ID] = ord
		msgNames[strconv.FormatInt(int64(row.ID), 10)] = messageDisplayName(row.Kind, ord)
	}
	return msgOrdinal, msgNames
}

func indexMemoryEntries(entries []story.MemoryEntry) map[string]story.MemoryEntry {
	byItem := make(map[string]story.MemoryEntry, len(entries)*2)
	for _, entry := range entries {
		if entry.ID != 0 {
			byItem[strconv.FormatInt(int64(entry.ID), 10)] = entry
		}
		byItem[fmt.Sprintf("%d-%d", entry.FirstMessageID, entry.LastMessageID)] = entry
	}
	return byItem
}

func formatMessageOrdinal(msgOrdinal map[ident.MessageID]int, id ident.MessageID) int {
	if ord, ok := msgOrdinal[id]; ok {
		return ord
	}
	return int(id)
}

func formatMessageRange(first, last int) string {
	if first == last {
		return fmt.Sprintf("#%d", first)
	}
	return fmt.Sprintf("#%d–#%d", first, last)
}

func openingPartDisplayName(msgOrdinal map[ident.MessageID]int, rawID string) string {
	if id, err := strconv.ParseInt(rawID, 10, 64); err == nil {
		return messageDisplayName(story.MessageOpeningNarration, formatMessageOrdinal(msgOrdinal, ident.MessageID(id)))
	}
	return fmt.Sprintf("Opening Narration (#%s)", rawID)
}

func memoryEntryDisplayName(msgOrdinal map[ident.MessageID]int, firstID, lastID ident.MessageID) (string, string) {
	firstOrd := formatMessageOrdinal(msgOrdinal, firstID)
	lastOrd := formatMessageOrdinal(msgOrdinal, lastID)
	rangeLabel := formatMessageRange(firstOrd, lastOrd)
	return "Messages " + rangeLabel, rangeLabel
}

func contextPartDisplayName(kind prompt.PartKind, item string) string {
	switch kind {
	case prompt.PartPresetRole:
		return "Role"
	case prompt.PartPresetInstructions:
		return "Instructions"
	case prompt.PartStoryFrame:
		return "Story frame"
	case prompt.PartPresetWritingStyle:
		return "Writing style"
	case prompt.PartWorldWritingStyle:
		return "World writing style"
	case prompt.PartPresetOutputFormat:
		return "Output format"
	case prompt.PartClosing:
		return "Dramatic irony closing"
	case prompt.PartPlayerInput:
		return "Player Input"
	case prompt.PartGuide:
		return "Guided Generation"
	case prompt.PartEvent:
		return "Trigger event"
	case prompt.PartAuthorsNote:
		return "Author's Note"
	case prompt.PartNudge:
		return "Trigger nudge"
	case prompt.PartStartPremise:
		return "Start premise"
	case prompt.PartRewrite:
		return "Rewrite request"
	case prompt.PartCharactersPresent:
		return "Characters present"
	case prompt.PartHistoryEmpty:
		return "History note"
	case prompt.PartWorld:
		return "World description"
	case prompt.PartCharacterEmpty:
		return "No Characters in this World"
	case prompt.PartOptionsDirection:
		return "Options direction"
	case prompt.PartOptionsClosing:
		return "Options closing"
	case prompt.PartObjectiveCheck:
		return "Objective check"
	case prompt.PartMemoryEntry:
		return "Memory entry"
	case prompt.PartMessage:
		if item != "" {
			return "Message #" + item
		}
		return "Message"
	default:
		if item != "" {
			return item
		}
		return string(kind)
	}
}

func buildContextWindow(next storyview.NextNarrator, slicesOut []ContextSlice) ContextWindow {
	insp := next.Inspection
	freeTokens := max(insp.InputLimit-insp.PromptTokens, 0)
	win := ContextWindow{
		ConnectionName:         next.ConnectionName,
		MaxContextTokens:       insp.Budget.MaxContext,
		InputLimitTokens:       insp.InputLimit,
		UsedTokens:             insp.PromptTokens,
		FreeTokens:             freeTokens,
		ReservedForReplyTokens: max(insp.Budget.MaxContext-insp.InputLimit, 0),
	}
	if insp.Overflow == nil {
		return win
	}
	win.Overflow = true
	win.FreeTokens = 0
	win.OverflowByTokens = max(insp.Overflow.Requested-insp.Overflow.Max, 0)
	oversized := markOversizedSlices(slicesOut, insp)
	win.OverflowParts = oversized
	if len(oversized) > 0 {
		win.OverflowLine = fmt.Sprintf("%s Too large: %s (%d tokens over the %d-token limit).",
			failure.LinePromptTooLong, strings.Join(oversized, ", "), win.OverflowByTokens, insp.Overflow.Max)
	} else {
		win.OverflowLine = failure.LinePromptTooLong
	}
	return win
}

func markOversizedSlices(slicesOut []ContextSlice, insp prompt.Inspection) []string {
	marked := make([]bool, len(slicesOut))
	if insp.SystemOverflow {
		for i := range slicesOut {
			if slicesOut[i].Kind == SliceInstructions {
				slicesOut[i].TooLarge = true
				marked[i] = true
			}
		}
	}
	anySingleOverLimit := false
	for i := range slicesOut {
		if slicesOut[i].Tokens > insp.InputLimit {
			slicesOut[i].TooLarge = true
			marked[i] = true
			anySingleOverLimit = true
		}
	}
	if !anySingleOverLimit && insp.PromptTokens > insp.InputLimit {
		excess := insp.PromptTokens - insp.InputLimit
		order := make([]int, 0, len(slicesOut))
		for i := range slicesOut {
			if slicesOut[i].Tokens > 0 && !marked[i] {
				order = append(order, i)
			}
		}
		slices.SortStableFunc(order, func(a, b int) int {
			return slicesOut[b].Tokens - slicesOut[a].Tokens
		})
		covered := 0
		for _, idx := range order {
			slicesOut[idx].TooLarge = true
			marked[idx] = true
			covered += slicesOut[idx].Tokens
			if covered >= excess {
				break
			}
		}
	}
	var names []string
	for i := range slicesOut {
		if marked[i] {
			names = append(names, slicesOut[i].Label)
		}
	}
	return names
}

func sliceKindForPartKind(kind prompt.PartKind) ContextSliceKind {
	switch kind {
	case prompt.PartPersona, prompt.PartCharacter, prompt.PartLoadedCharacter, prompt.PartCharacterEmpty:
		return SliceCharactersAndPersona
	case prompt.PartWorldLore, prompt.PartLoadedLore, prompt.PartObjectiveLore:
		return SliceLore
	case prompt.PartObjective, prompt.PartObjectiveStarted, prompt.PartObjectiveEnded:
		return SliceObjectives
	case prompt.PartOpening, prompt.PartMemoryEntry:
		return SliceStoryMemory
	case prompt.PartMessage, prompt.PartHistoryEmpty, prompt.PartPlayerInput:
		return SliceMessages
	case prompt.PartWorld, prompt.PartStartPremise, prompt.PartAuthorsNote,
		prompt.PartGameState, prompt.PartCharactersPresent, prompt.PartNudge, prompt.PartGuide:
		return SliceNotes
	case prompt.PartPresetRole, prompt.PartPresetInstructions, prompt.PartStoryFrame,
		prompt.PartPresetWritingStyle, prompt.PartWorldWritingStyle, prompt.PartPresetOutputFormat,
		prompt.PartClosing, prompt.PartEvent, prompt.PartRewrite, prompt.PartOptionsDirection,
		prompt.PartOptionsClosing, prompt.PartObjectiveCheck:
		return SliceInstructions
	default:
		return SliceInstructions
	}
}

func contextItemForPart(next storyview.NextNarrator, idx contextLookup, part prompt.Part) ContextItem {
	tokens := prompt.EstimateTokens(part.Text)
	vars := next.Inspection.Vars
	switch part.Kind {
	case prompt.PartPersona:
		item := buildCardContextItem(string(part.Kind), part.Item, "Always on", tokens, next.Inspection.Overlaid.PersonaMeta, vars, nil, nil, idx.msgOrdinal)
		item.EditTargetKind = story.CardPersona
		item.EditTargetID = ""
		return item
	case prompt.PartCharacter:
		meta := idx.charMeta[part.Item]
		visible := next.Inspection.CardPartners[ident.CharacterID(part.Item)]
		item := buildCardContextItem(string(part.Kind), part.Item, "Always on", tokens, meta, vars, visible, idx.worldChars, idx.msgOrdinal)
		if idx.worldChars[ident.CharacterID(part.Item)] {
			item.EditTargetKind = story.CardCharacter
			item.EditTargetID = part.Item
		}
		return item
	case prompt.PartLoadedCharacter:
		meta := idx.charMeta[part.Item]
		visible := next.Inspection.CardPartners[ident.CharacterID(part.Item)]
		item := buildCardContextItem(string(part.Kind), part.Item, "Keyed", tokens, meta, vars, visible, idx.worldChars, idx.msgOrdinal)
		if idx.worldChars[ident.CharacterID(part.Item)] {
			item.EditTargetKind = story.CardCharacter
			item.EditTargetID = part.Item
		}
		return item
	case prompt.PartCharacterEmpty:
		return ContextItem{
			Kind:   string(part.Kind),
			Name:   contextPartDisplayName(part.Kind, part.Item),
			Tokens: tokens,
			Fields: []ContextField{{Label: "Note", Value: "No Characters in this World."}},
		}
	case prompt.PartWorldLore:
		return buildLoreContextItem(part, tokens, idx.lore, vars, "Always on")
	case prompt.PartLoadedLore:
		return buildLoreContextItem(part, tokens, idx.lore, vars, "Keyed")
	case prompt.PartObjectiveLore:
		return buildLoreContextItem(part, tokens, idx.lore, vars, "Loaded by Objective")
	case prompt.PartObjective, prompt.PartObjectiveStarted, prompt.PartObjectiveEnded:
		return buildObjectiveContextItem(next, part, tokens, idx.objectives, vars)
	case prompt.PartOpening:
		var text string
		if len(next.Narration.History) > 0 {
			text = strings.TrimSpace(next.Narration.History[0].Text)
		}
		displayNum := "#" + part.Item
		if msgIDVal, err := strconv.ParseInt(part.Item, 10, 64); err == nil {
			displayNum = fmt.Sprintf("#%d", formatMessageOrdinal(idx.msgOrdinal, ident.MessageID(msgIDVal)))
		}
		return ContextItem{
			Kind:       string(part.Kind),
			ID:         part.Item,
			Name:       openingPartDisplayName(idx.msgOrdinal, part.Item),
			StatusNote: "Story memory",
			Tokens:     tokens,
			Fields: []ContextField{
				{Label: "Message", Value: displayNum},
				{Label: "Text", Value: text},
			},
		}
	case prompt.PartMemoryEntry:
		return buildMemoryContextItem(part, tokens, idx.memory, idx.msgOrdinal)
	case prompt.PartMessage, prompt.PartHistoryEmpty, prompt.PartPlayerInput:
		return buildMessageContextItem(next, part, tokens, idx)
	case prompt.PartWorld:
		desc := strings.TrimSpace(vars.Render(next.Narration.World.Description))
		return simpleContextItem(part, contextPartDisplayName(part.Kind, part.Item), next.Narration.World.Name, tokens,
			ContextField{Label: "World", Value: next.Narration.World.Name},
			ContextField{Label: "Description", Value: desc},
		)
	case prompt.PartStartPremise:
		text := strings.TrimSpace(next.Narration.StartPremise)
		return simpleContextItem(part, contextPartDisplayName(part.Kind, part.Item), "", tokens, ContextField{Label: "Text", Value: text})
	case prompt.PartAuthorsNote:
		text := strings.TrimSpace(vars.Render(next.Narration.AuthorsNote))
		return simpleContextItem(part, contextPartDisplayName(part.Kind, part.Item), "", tokens, ContextField{Label: "Text", Value: text})
	case prompt.PartGameState:
		desc := strings.TrimSpace(vars.Render(next.Narration.Room.Description))
		fields := []ContextField{{Label: "Room", Value: next.Narration.Room.Name}}
		if desc != "" {
			fields = append(fields, ContextField{Label: "Description", Value: desc})
		}
		return simpleContextItem(part, "Room: "+next.Narration.Room.Name, "Current Room", tokens, fields...)
	case prompt.PartCharactersPresent:
		body := prompt.StripPartFraming(part.Kind, part.Text)
		return simpleContextItem(part, contextPartDisplayName(part.Kind, part.Item), "", tokens, ContextField{Label: "Present", Value: body})
	case prompt.PartNudge:
		body := prompt.StripPartFraming(part.Kind, part.Text)
		return simpleContextItem(part, contextPartDisplayName(part.Kind, part.Item), "Active Trigger", tokens, ContextField{Label: "Nudge", Value: body})
	case prompt.PartGuide:
		text := strings.TrimSpace(next.Narration.Guide)
		return simpleContextItem(part, contextPartDisplayName(part.Kind, part.Item), "", tokens, ContextField{Label: "Direction", Value: text})
	case prompt.PartPresetRole:
		text := prompt.StripPartFraming(part.Kind, part.Text)
		return simpleContextItem(part, contextPartDisplayName(part.Kind, part.Item), next.Narration.Preset.Name, tokens, ContextField{Label: "Text", Value: text})
	case prompt.PartPresetInstructions:
		text := prompt.StripPartFraming(part.Kind, part.Text)
		return simpleContextItem(part, contextPartDisplayName(part.Kind, part.Item), next.Narration.Preset.Name, tokens, ContextField{Label: "Text", Value: text})
	case prompt.PartStoryFrame:
		text := strings.TrimSpace(vars.Render(next.Narration.World.StoryFrame))
		return simpleContextItem(part, contextPartDisplayName(part.Kind, part.Item), next.Narration.World.Name, tokens, ContextField{Label: "Text", Value: text})
	case prompt.PartPresetWritingStyle:
		text := prompt.StripPartFraming(part.Kind, part.Text)
		return simpleContextItem(part, contextPartDisplayName(part.Kind, part.Item), next.Narration.Preset.Name, tokens, ContextField{Label: "Text", Value: text})
	case prompt.PartWorldWritingStyle:
		text := strings.TrimSpace(vars.Render(next.Narration.World.WritingStyle))
		return simpleContextItem(part, contextPartDisplayName(part.Kind, part.Item), next.Narration.World.Name, tokens, ContextField{Label: "Text", Value: text})
	case prompt.PartPresetOutputFormat:
		text := prompt.StripPartFraming(part.Kind, part.Text)
		return simpleContextItem(part, contextPartDisplayName(part.Kind, part.Item), next.Narration.Preset.Name, tokens, ContextField{Label: "Text", Value: text})
	case prompt.PartClosing:
		text := strings.TrimSpace(part.Text)
		return simpleContextItem(part, contextPartDisplayName(part.Kind, part.Item), "Always on", tokens, ContextField{Label: "Text", Value: text})
	case prompt.PartEvent:
		text := prompt.StripPartFraming(part.Kind, part.Text)
		return simpleContextItem(part, contextPartDisplayName(part.Kind, part.Item), "", tokens, ContextField{Label: "Direction", Value: text})
	case prompt.PartRewrite:
		text := prompt.StripPartFraming(part.Kind, part.Text)
		return simpleContextItem(part, contextPartDisplayName(part.Kind, part.Item), "", tokens, ContextField{Label: "Text", Value: text})
	case prompt.PartOptionsDirection:
		text := prompt.StripPartFraming(part.Kind, part.Text)
		return simpleContextItem(part, contextPartDisplayName(part.Kind, part.Item), "", tokens, ContextField{Label: "Direction", Value: text})
	case prompt.PartOptionsClosing:
		text := strings.TrimSpace(part.Text)
		return simpleContextItem(part, contextPartDisplayName(part.Kind, part.Item), "Always on", tokens, ContextField{Label: "Text", Value: text})
	case prompt.PartObjectiveCheck:
		text := strings.TrimSpace(part.Text)
		return simpleContextItem(part, contextPartDisplayName(part.Kind, part.Item), "", tokens, ContextField{Label: "Text", Value: text})
	default:
		text := strings.TrimSpace(part.Text)
		return simpleContextItem(part, "Instructions", "", tokens, ContextField{Label: "Text", Value: text})
	}
}

func simpleContextItem(part prompt.Part, name, statusNote string, tokens int, fields ...ContextField) ContextItem {
	return ContextItem{
		Kind:       string(part.Kind),
		ID:         part.Item,
		Name:       name,
		StatusNote: statusNote,
		Tokens:     tokens,
		Fields:     fields,
	}
}

func buildCardContextItem(
	kind, id, modeLabel string,
	tokens int,
	meta story.CardOverlayMetadata,
	vars preset.Vars,
	visible map[ident.CharacterID]bool,
	worldChars map[ident.CharacterID]bool,
	msgOrdinal map[ident.MessageID]int,
) ContextItem {
	type cardFieldSpec struct {
		field story.CardField
		label string
		keep  bool
	}
	fieldSpecs := []cardFieldSpec{
		{story.FieldDescription, "Role / Description", true},
		{story.FieldPersonality, "Personality", false},
		{story.FieldScenario, "Scenario / Background", true},
		{story.FieldSecrets, "Secrets", false},
		{story.FieldExampleDialogue, "Example dialogue", false},
	}
	if meta.TargetKind == story.CardPersona {
		fieldSpecs[2].label = "Background"
	}
	var fields []ContextField
	hasCardChange := false
	hasPlayerChange := false
	recordChangeFlags := func(st story.CardFieldState, cf *ContextField) {
		if len(st.AppliedStoryChanges) > 0 {
			hasCardChange = true
			cf.CardChange = true
			src := st.AppliedStoryChanges[len(st.AppliedStoryChanges)-1].SourceMessageID
			if src != 0 {
				cf.CardChangeNote = fmt.Sprintf("Engine Card change (from Message #%d)", formatMessageOrdinal(msgOrdinal, src))
			} else {
				cf.CardChangeNote = "Engine Card change"
			}
		}
		if st.PlayerChange != nil && !st.PlayerChange.UseWorld {
			hasPlayerChange = true
			cf.PlayerChange = true
		}
	}
	for _, spec := range fieldSpecs {
		st, ok := meta.Fields[spec.field]
		if !ok {
			continue
		}
		rendered := strings.TrimSpace(vars.Render(st.EffectiveText))
		if !spec.keep && rendered == "" && len(st.AppliedStoryChanges) == 0 && (st.PlayerChange == nil || st.PlayerChange.UseWorld) {
			continue
		}
		cf := ContextField{Label: spec.label, Value: rendered}
		recordChangeFlags(st, &cf)
		fields = append(fields, cf)
	}
	for _, rel := range meta.Relationships {
		if !rel.EffectiveHasLine {
			continue
		}
		if visible != nil && rel.PartnerKind == story.CardCharacter && worldChars[rel.PartnerID] && !visible[rel.PartnerID] {
			continue
		}
		partner := rel.PartnerName
		if partner == "" {
			partner = string(rel.PartnerID)
		}
		cf := ContextField{
			Label: "Relationship: " + partner,
			Value: strings.TrimSpace(vars.Render(rel.EffectiveText)),
		}
		recordChangeFlags(rel, &cf)
		fields = append(fields, cf)
	}
	var notes []string
	if modeLabel != "" {
		notes = append(notes, modeLabel)
	}
	if hasCardChange {
		notes = append(notes, "Engine Card change")
	}
	if hasPlayerChange {
		notes = append(notes, "Edited")
	}
	name := meta.Name
	if name == "" {
		name = id
	}
	return ContextItem{
		Kind:            kind,
		ID:              id,
		Name:            name,
		StatusNote:      strings.Join(notes, " · "),
		HasCardChange:   hasCardChange,
		HasPlayerChange: hasPlayerChange,
		Tokens:          tokens,
		Fields:          fields,
	}
}

func buildLoreContextItem(part prompt.Part, tokens int, entries map[ident.LoreKey]world.LoreEntry, vars preset.Vars, status string) ContextItem {
	entry, ok := entries[ident.LoreKey(part.Item)]
	name := part.Item
	var content string
	var keys string
	if ok {
		name = entry.Name
		content = strings.TrimSpace(vars.Render(entry.Text))
		keys = strings.Join(entry.Keys, ", ")
	}
	fields := []ContextField{{Label: "Content", Value: content}}
	if entry.Mode == world.LoadKeyed && keys != "" {
		fields = append([]ContextField{{Label: "Key words", Value: keys}}, fields...)
	}
	return ContextItem{
		Kind:       string(part.Kind),
		ID:         part.Item,
		Name:       name,
		StatusNote: status,
		Tokens:     tokens,
		Fields:     fields,
	}
}

func buildObjectiveContextItem(
	next storyview.NextNarrator,
	part prompt.Part,
	tokens int,
	objectives map[ident.ObjectiveKey]world.Objective,
	vars preset.Vars,
) ContextItem {
	key := ident.ObjectiveKey(part.Item)
	obj, ok := objectives[key]
	name := part.Item
	if ok {
		name = obj.DisplayName()
	}
	state := next.Narration.ObjectiveProgress[key]
	switch part.Kind {
	case prompt.PartObjectiveStarted:
		var fields []ContextField
		if ok {
			fields = append(fields, ContextField{Label: "Description", Value: strings.TrimSpace(vars.Render(obj.Direction))})
			if strings.TrimSpace(obj.DoneWhen) != "" {
				fields = append(fields, ContextField{Label: "Done when", Value: strings.TrimSpace(obj.DoneWhen)})
			}
		}
		return ContextItem{
			Kind:       string(part.Kind),
			ID:         part.Item,
			Name:       name + " (started)",
			StatusNote: "Started",
			Tokens:     tokens,
			Fields:     fields,
		}
	case prompt.PartObjectiveEnded:
		fields := []ContextField{{Label: "Status", Value: string(state.Status)}}
		if strings.TrimSpace(state.Quote) != "" {
			fields = append(fields, ContextField{Label: "Quote", Value: strings.TrimSpace(state.Quote)})
		}
		return ContextItem{
			Kind:       string(part.Kind),
			ID:         part.Item,
			Name:       name + " (ended)",
			StatusNote: string(state.Status),
			Tokens:     tokens,
			Fields:     fields,
		}
	default:
		var fields []ContextField
		var desc string
		if ok {
			desc = strings.TrimSpace(vars.Render(obj.Direction))
			fields = append(fields, ContextField{Label: "Description", Value: desc})
			if strings.TrimSpace(obj.DoneWhen) != "" {
				fields = append(fields, ContextField{Label: "Done when", Value: strings.TrimSpace(obj.DoneWhen)})
			}
		}
		return ContextItem{
			Kind:       string(part.Kind),
			ID:         part.Item,
			Name:       name,
			StatusNote: "Current",
			Tokens:     tokens,
			Fields:     fields,
		}
	}
}

func buildMemoryContextItem(part prompt.Part, tokens int, entries map[string]story.MemoryEntry, msgOrdinal map[ident.MessageID]int) ContextItem {
	entry, ok := entries[part.Item]
	if !ok {
		return ContextItem{
			Kind:   string(part.Kind),
			ID:     part.Item,
			Name:   "Memory entry",
			Tokens: tokens,
			Fields: []ContextField{{Label: "Text", Value: strings.TrimSpace(part.Text)}},
		}
	}
	tookPart := "nobody of the cast"
	if len(entry.TookPart) > 0 {
		tookPart = strings.Join(entry.TookPart, ", ")
	}
	name, rangeLabel := memoryEntryDisplayName(msgOrdinal, entry.FirstMessageID, entry.LastMessageID)
	fields := []ContextField{
		{Label: "Message range", Value: rangeLabel},
		{Label: "Story time", Value: entry.StoryTime},
		{Label: "Place", Value: entry.Place},
		{Label: "Took part", Value: tookPart},
	}
	if len(entry.Others) > 0 {
		fields = append(fields, ContextField{Label: "Others", Value: strings.Join(entry.Others, ", ")})
	}
	what := strings.TrimSpace(entry.WhatHappened)
	fields = append(fields, ContextField{Label: "What happened", Value: what})
	return ContextItem{
		Kind:       string(part.Kind),
		ID:         part.Item,
		Name:       name,
		StatusNote: entry.StoryTime,
		Tokens:     tokens,
		Fields:     fields,
	}
}

func buildMessageContextItem(next storyview.NextNarrator, part prompt.Part, tokens int, idx contextLookup) ContextItem {
	if part.Kind == prompt.PartHistoryEmpty {
		text := prompt.StripPartFraming(part.Kind, part.Text)
		return ContextItem{
			Kind:   string(part.Kind),
			Name:   contextPartDisplayName(part.Kind, part.Item),
			Tokens: tokens,
			Fields: []ContextField{{Label: "Text", Value: text}},
		}
	}
	if part.Kind == prompt.PartPlayerInput {
		if next.UsedStandIn {
			return ContextItem{
				Kind:       string(part.Kind),
				Name:       standInLabel,
				StatusNote: "Stand-in",
				Tokens:     tokens,
				Fields:     []ContextField{{Label: "Note", Value: "Estimated space reserved for your next Action."}},
			}
		}
		text := strings.TrimSpace(next.Narration.Action)
		return ContextItem{
			Kind:   string(part.Kind),
			Name:   contextPartDisplayName(part.Kind, part.Item),
			Tokens: tokens,
			Fields: []ContextField{{Label: "Text", Value: text}},
		}
	}
	msgIDVal, err := strconv.ParseInt(part.Item, 10, 64)
	msgID := ident.MessageID(msgIDVal)
	if err == nil && next.UsedStandIn && msgID == next.StandInMessageID {
		return ContextItem{
			Kind:       string(part.Kind),
			ID:         part.Item,
			Name:       standInLabel,
			StatusNote: "Stand-in",
			Tokens:     tokens,
			Fields:     []ContextField{{Label: "Note", Value: "Estimated space reserved for your next Action."}},
		}
	}
	var text string
	if hm, ok := idx.history[msgID]; ok {
		text = hm.Text
	}
	ord := formatMessageOrdinal(idx.msgOrdinal, msgID)
	name := messageDisplayName("", ord)
	status := "Message"
	if row, ok := idx.savedRows[msgID]; ok {
		name = messageDisplayName(row.Kind, ord)
		switch row.Kind {
		case story.MessageOpeningNarration:
			status = "Opening"
		case story.MessageTypedInput, story.MessageImpersonateInput:
			status = "Input"
		case story.MessageEventNarration:
			status = "Event"
		case story.MessageNarration:
			status = "Narration"
		}
	}
	return ContextItem{
		Kind:       string(part.Kind),
		ID:         part.Item,
		Name:       name,
		StatusNote: status,
		Tokens:     tokens,
		Fields:     []ContextField{{Label: "Text", Value: text}},
	}
}

func messageDisplayName(kind story.MessageKind, num int) string {
	switch kind {
	case story.MessageOpeningNarration:
		return fmt.Sprintf("Opening Narration (#%d)", num)
	case story.MessageTypedInput, story.MessageImpersonateInput:
		return fmt.Sprintf("Input (#%d)", num)
	case story.MessageEventNarration:
		return fmt.Sprintf("Event Narration (#%d)", num)
	case story.MessageNarration:
		return fmt.Sprintf("Narration (#%d)", num)
	default:
		return fmt.Sprintf("Message #%d", num)
	}
}

func buildNotInPrompt(next storyview.NextNarrator) ContextNotInPrompt {
	n := next.Narration
	insp := next.Inspection
	msgOrdinal := buildMessageOrdinalsFromRows(next.SavedRows)
	inPromptLore := make(map[ident.LoreKey]bool)
	inPromptChars := make(map[ident.CharacterID]bool)
	inPromptObjectives := make(map[ident.ObjectiveKey]bool)
	for _, p := range insp.Built.Parts {
		switch p.Kind {
		case prompt.PartWorldLore, prompt.PartLoadedLore, prompt.PartObjectiveLore:
			inPromptLore[ident.LoreKey(p.Item)] = true
		case prompt.PartCharacter, prompt.PartLoadedCharacter:
			inPromptChars[ident.CharacterID(p.Item)] = true
		case prompt.PartObjective, prompt.PartObjectiveStarted, prompt.PartObjectiveEnded:
			inPromptObjectives[ident.ObjectiveKey(p.Item)] = true
		}
	}

	var loreExcluded []ContextExcludedItem
	for _, entry := range n.World.Lorebook.Entries {
		if entry.Mode != world.LoadKeyed || inPromptLore[entry.Key] {
			continue
		}
		var reason string
		if _, wasLoaded := n.LoadedEntries.Get(world.LoreEntryKey(entry.Key)); wasLoaded {
			reason = "Keyed Lore entry loaded earlier, but its Message left History space and no kept Message or Story memory mentions it"
		} else if len(entry.Keys) > 0 {
			reason = fmt.Sprintf("Keyed Lore entry has not loaded; none of its key words (%s) matched yet", strings.Join(entry.Keys, ", "))
		} else {
			reason = "Keyed Lore entry has no key words and no Objective or Trigger loaded it"
		}
		loreExcluded = append(loreExcluded, ContextExcludedItem{
			ID:     string(entry.Key),
			Name:   entry.Name,
			Reason: reason,
			Fields: []ContextField{
				{Label: "Key words", Value: strings.Join(entry.Keys, ", ")},
				{Label: "Content", Value: strings.TrimSpace(insp.Vars.Render(entry.Text))},
			},
		})
	}

	presentSet := make(map[ident.CharacterID]bool, len(n.Present))
	for _, ch := range n.Present {
		presentSet[ch.ID] = true
	}
	var charsExcluded []ContextExcludedItem
	for _, meta := range insp.Overlaid.CharacterMeta {
		cid := meta.TargetID
		if !n.World.Lorebook.IsCharacterKeyed(cid) || inPromptChars[cid] {
			continue
		}
		keys := n.World.Lorebook.CharacterKeys(cid, meta.Name)
		var reason string
		if _, wasLoaded := n.LoadedEntries.Get(world.CharacterEntryKey(cid)); wasLoaded {
			reason = "Keyed Character loaded earlier, but their Message left History space and no kept Message or Story memory mentions them"
		} else if !presentSet[cid] {
			reason = fmt.Sprintf("Absent keyed Character; not in the Room and no key word (%s) matched yet", strings.Join(keys, ", "))
		} else {
			reason = "Keyed Character has not loaded into the prompt"
		}
		charsExcluded = append(charsExcluded, ContextExcludedItem{
			ID:             string(meta.TargetID),
			Name:           meta.Name,
			Reason:         reason,
			EditTargetKind: story.CardCharacter,
			EditTargetID:   string(meta.TargetID),
			Fields:         []ContextField{{Label: "Key words", Value: strings.Join(keys, ", ")}},
		})
	}

	progress := n.ObjectiveProgress.Clone()
	progress.Join(n.World.Objectives)
	objByKey := make(map[ident.ObjectiveKey]world.Objective, len(n.World.Objectives))
	for _, obj := range n.World.Objectives {
		objByKey[obj.Key] = obj
	}
	var objExcluded []ContextExcludedItem
	for _, obj := range n.World.Objectives {
		if inPromptObjectives[obj.Key] {
			continue
		}
		st := progress[obj.Key]
		var reason string
		switch st.Status {
		case story.ObjectiveCurrent, story.ObjectiveDone:
			continue
		case story.ObjectiveSkipped:
			reason = "Skipped; the story already passed this Objective"
		case story.ObjectiveWaiting, "":
			var unended []string
			for _, need := range obj.Needs {
				if nst, exists := progress[need]; !exists || !nst.Ended() {
					if needed, ok := objByKey[need]; ok {
						unended = append(unended, needed.DisplayName())
					} else {
						unended = append(unended, string(need))
					}
				}
			}
			reason = "Has not started yet"
			if len(unended) > 0 {
				reason = "Waiting for needed Objectives to finish: " + strings.Join(unended, ", ")
			}
		}
		fields := []ContextField{{Label: "Description", Value: strings.TrimSpace(insp.Vars.Render(obj.Direction))}}
		if strings.TrimSpace(obj.DoneWhen) != "" {
			fields = append(fields, ContextField{Label: "Done when", Value: strings.TrimSpace(obj.DoneWhen)})
		}
		objExcluded = append(objExcluded, ContextExcludedItem{
			ID:     string(obj.Key),
			Name:   obj.DisplayName(),
			Reason: reason,
			Fields: fields,
		})
	}

	var uncoveredExcluded []ContextExcludedItem
	droppedSavedCount := min(insp.KeptFrom, len(next.SavedRows))
	droppedSaved := next.SavedRows[:droppedSavedCount]
	firstUncovered := story.FirstUncovered(n.MemoryEntries, droppedSaved)
	for _, row := range droppedSaved[firstUncovered:] {
		label := "Narration"
		if !story.IsNarrationKind(row.Kind) {
			label = "Input"
		}
		uncoveredExcluded = append(uncoveredExcluded, ContextExcludedItem{
			ID:     strconv.FormatInt(int64(row.ID), 10),
			Name:   fmt.Sprintf("Message #%d (%s)", formatMessageOrdinal(msgOrdinal, row.ID), label),
			Reason: "Left History space and no Memory entry covers it yet",
			Tokens: prompt.MessageTokens(row.Text),
			Fields: []ContextField{{Label: "Text", Value: row.Text}},
		})
	}

	var droppedMemExcluded []ContextExcludedItem
	for _, entry := range insp.Built.DroppedMemoryEntries {
		id := fmt.Sprintf("%d-%d", entry.FirstMessageID, entry.LastMessageID)
		if entry.ID != 0 {
			id = strconv.FormatInt(int64(entry.ID), 10)
		}
		firstOrd := formatMessageOrdinal(msgOrdinal, entry.FirstMessageID)
		lastOrd := formatMessageOrdinal(msgOrdinal, entry.LastMessageID)
		rangeLabel := formatMessageRange(firstOrd, lastOrd)
		what := strings.TrimSpace(entry.WhatHappened)
		droppedMemExcluded = append(droppedMemExcluded, ContextExcludedItem{
			ID:     id,
			Name:   "Memory entry " + rangeLabel,
			Reason: "Dropped from Story memory because older entries no longer fit in Memory space",
			Tokens: prompt.EstimateTokens(what),
			Fields: []ContextField{
				{Label: "Message range", Value: rangeLabel},
				{Label: "Story time", Value: entry.StoryTime},
				{Label: "Place", Value: entry.Place},
				{Label: "What happened", Value: what},
			},
		})
	}

	groups := []ContextExcludedGroup{
		{Kind: "lore", Label: "Lore entries that have not loaded", Count: len(loreExcluded), Items: loreExcluded},
		{Kind: "characters", Label: "Absent keyed Characters", Count: len(charsExcluded), Items: charsExcluded},
		{Kind: "objectives", Label: "Waiting or skipped Objectives", Count: len(objExcluded), Items: objExcluded},
		{Kind: "uncovered_messages", Label: "Messages that left History space with no Memory entry yet", Count: len(uncoveredExcluded), Items: uncoveredExcluded},
		{Kind: "dropped_memory", Label: "Memory entries that no longer fit", Count: len(droppedMemExcluded), Items: droppedMemExcluded},
	}
	total := 0
	for _, g := range groups {
		total += g.Count
	}
	return ContextNotInPrompt{TotalCount: total, Groups: groups}
}
