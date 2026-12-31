package render

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"math"
	"regexp"
	"strings"
	"sync"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/markdown"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

//go:embed templates/*.html
var templateFiles embed.FS

// Templates are written one element per line for readability; strip breaks so rendered HTML omits that whitespace.
var lineStart = regexp.MustCompile(`\n[ \t]*`)

const (
	continueTooltip         = "Continue — the narrator writes what happens next (Enter)"
	sendAutoplayBusyTooltip = "Send — unavailable while Autoplay is running"
	moreActionsTooltip      = "More actions"
	moreActionsBusyTooltip  = "More actions — unavailable while the narrator is writing"
	autoplayTooltip         = "Let the engine play the Persona for this many cycles"
	autoplayBusyTooltip     = "Autoplay — unavailable while a Job is running"
	failureBannerFallback   = "no recorded call"
)

type Renderer struct{ t *template.Template }

// Never mutate the parsed set (no Funcs, Clone, or Parse after init); html/template locks first-execution escaping, making concurrent execution safe.
var parsedTemplates = sync.OnceValues(func() (*template.Template, error) {
	t := template.New("").Option("missingkey=error")
	files, err := fs.Glob(templateFiles, "templates/*.html")
	if err != nil {
		return nil, err
	}
	for _, name := range files {
		raw, err := templateFiles.ReadFile(name)
		if err != nil {
			return nil, err
		}
		if _, err := t.Parse(lineStart.ReplaceAllString(string(raw), "")); err != nil {
			return nil, fmt.Errorf("render: %s: %w", name, err)
		}
	}
	return t, nil
})

func New() (*Renderer, error) {
	t, err := parsedTemplates()
	if err != nil {
		return nil, err
	}
	return &Renderer{t: t}, nil
}

func (r *Renderer) run(name string, data any) (string, error) {
	var out strings.Builder
	if err := r.t.ExecuteTemplate(&out, name, data); err != nil {
		return "", fmt.Errorf("render %s: %w", name, err)
	}
	return out.String(), nil
}

func (r *Renderer) Header(h views.Header) (string, error) { return r.run("header", h) }

type entryData struct {
	views.Entry
	HTML               template.HTML
	RawText            string
	DisplaySwipeNumber int
}

type storyLogData struct {
	GameID           int64
	WorldDescription template.HTML
	CurrentRoomName  string
	AllowRoomChange  bool
	HasEarlier       bool
	EarlierFrom      int64
	Entries          []entryData
	IsBusy           bool
	Pending          *views.PendingInput
}

func (r *Renderer) StoryLog(v views.StoryLog) (string, error) {
	data := storyLogData{
		GameID:          int64(v.GameID),
		CurrentRoomName: v.CurrentRoomName,
		AllowRoomChange: v.AllowRoomChange,
		HasEarlier:      v.HasEarlier,
		EarlierFrom:     int64(v.EarlierFrom),
		IsBusy:          v.IsBusy,
		Pending:         v.Pending,
	}
	if v.WorldDescription != "" {
		data.WorldDescription = template.HTML(markdown.ToHTML(v.WorldDescription, markdown.AllImages)) // the converter escapes raw HTML
	}
	for _, e := range v.Entries {
		images := markdown.NoImages
		if e.ShowsImages {
			images = markdown.AllImages
		}
		data.Entries = append(data.Entries, entryData{
			Entry: e, RawText: e.Text,
			DisplaySwipeNumber: e.ActiveSwipeIndex + 1,
			HTML:               template.HTML(markdown.ToHTML(e.Text, images)), // the converter escapes raw HTML
		})
	}
	return r.run("story-log", data)
}

type draftRunData struct {
	IsCut      bool
	IsAdded    bool
	Words      string
	SpaceAfter string
}

type draftArrowsData struct {
	HasPrevious bool
	Previous    int64
	HasNext     bool
	Next        int64
	Counter     string
}

type draftData struct {
	ID      int64
	Text    string
	Used    bool
	Changes []draftRunData
	Arrows  *draftArrowsData
}

type rewriteRequestData struct {
	ID       int64
	Text     string
	Draft    *draftData
	Writing  bool
	NoDraft  bool
	TryAgain bool
}

type rewritePanelData struct {
	Found       bool
	MessageID   int64
	CurrentText string
	Swipe       int
	SwipeCount  int
	Requests    []rewriteRequestData
	Busy        bool
}

func (r *Renderer) RewritePanel(v views.RewritePanel) (string, error) {
	data := rewritePanelData{
		Found:       v.Found,
		MessageID:   int64(v.MessageID),
		CurrentText: v.CurrentText,
		Swipe:       v.Swipe,
		SwipeCount:  v.SwipeCount,
		Busy:        v.Busy,
		Requests:    make([]rewriteRequestData, 0, len(v.Requests)),
	}
	for _, req := range v.Requests {
		rd := rewriteRequestData{
			ID:       int64(req.ID),
			Text:     req.Text,
			Writing:  req.Writing,
			NoDraft:  req.NoDraft,
			TryAgain: req.TryAgain,
		}
		if req.Draft != nil {
			runs := make([]draftRunData, 0, len(req.Draft.Changes))
			for _, run := range req.Draft.Changes {
				runs = append(runs, draftRunData{
					IsCut:      run.Change == views.WordCut,
					IsAdded:    run.Change == views.WordAdded,
					Words:      run.Words,
					SpaceAfter: run.SpaceAfter,
				})
			}
			dd := &draftData{
				ID:      int64(req.Draft.ID),
				Text:    req.Draft.Text,
				Used:    req.Draft.Used,
				Changes: runs,
			}
			if req.Arrows != nil {
				arr := &draftArrowsData{Counter: req.Arrows.Counter}
				if req.Arrows.Previous != nil {
					arr.HasPrevious = true
					arr.Previous = int64(*req.Arrows.Previous)
				}
				if req.Arrows.Next != nil {
					arr.HasNext = true
					arr.Next = int64(*req.Arrows.Next)
				}
				dd.Arrows = arr
			}
			rd.Draft = dd
		}
		data.Requests = append(data.Requests, rd)
	}
	return r.run("rewrite-panel", data)
}

type optionItemData struct {
	RawText string
	HTML    template.HTML
}

type optionsDockData struct {
	Failure *failure.Failure
	Options []optionItemData
}

func (r *Renderer) OptionsDock(v views.OptionsDock) (string, error) {
	data := optionsDockData{Failure: v.Failure}
	for _, raw := range v.Options {
		data.Options = append(data.Options, optionItemData{
			RawText: raw,
			HTML:    template.HTML(markdown.ToInlineHTML(raw)), // ToInlineHTML escapes raw HTML
		})
	}
	return r.run("options-dock", data)
}

type readyEventData struct {
	Key  string
	Name string
	Vals string
}

type readyEventsData struct {
	Events []readyEventData
	IsBusy bool
}

func (r *Renderer) ReadyEvents(v views.ReadyEvents) (string, error) {
	data := readyEventsData{IsBusy: v.IsBusy}
	for _, ev := range v.Events {
		vals, err := json.Marshal(struct {
			Message int64  `json:"message"`
			Trigger string `json:"trigger"`
		}{Message: int64(v.LastMessageID), Trigger: string(ev.Key)})
		if err != nil {
			return "", err
		}
		data.Events = append(data.Events, readyEventData{
			Key:  string(ev.Key),
			Name: ev.Name,
			Vals: string(vals),
		})
	}
	return r.run("ready-events", data)
}

type statusData struct {
	Kind                string
	Label               string
	Line                string
	Raw                 string
	DemoBudgetExhausted bool
}

func (r *Renderer) Status(v views.Status) (string, error) {
	switch v.Kind {
	case views.Thinking:
		return r.run("status-display", statusData{Kind: "thinking", Label: v.Label})
	case views.Autoplay:
		return r.run("status-display", statusData{Kind: "autoplay", Label: v.Label})
	case views.Failed:
		return r.run("status-display", statusData{
			Kind:                "failed",
			Line:                v.Failure.Line,
			Raw:                 v.Failure.Raw,
			DemoBudgetExhausted: v.DemoBudgetExhausted,
		})
	case views.Idle:
	}
	return r.run("status-display", statusData{Kind: "idle"})
}

type sendData struct {
	ShowsSend, ShowsStop, SendDisabled bool
	SendLabel                          string
}

func (r *Renderer) SendControl(mode views.SendMode) (string, error) {
	switch mode {
	case views.SendStop:
		return r.run("send-control", sendData{ShowsStop: true})
	case views.SendBoth:
		return r.run("send-control", sendData{ShowsSend: true, ShowsStop: true, SendLabel: continueTooltip})
	case views.SendAutoplay:
		return r.run("send-control", sendData{ShowsSend: true, SendDisabled: true, SendLabel: sendAutoplayBusyTooltip})
	case views.SendIdle:
	}
	return r.run("send-control", sendData{ShowsSend: true, SendLabel: continueTooltip})
}

func (r *Renderer) MoreActions(disabled bool) (string, error) {
	label := moreActionsTooltip
	if disabled {
		label = moreActionsBusyTooltip
	}
	return r.run("more-actions-control", struct {
		Disabled bool
		Label    string
	}{disabled, label})
}

func (r *Renderer) AutoplayStart(disabled bool) (string, error) {
	label := autoplayTooltip
	if disabled {
		label = autoplayBusyTooltip
	}
	return r.run("autoplay-start-control", struct {
		Disabled bool
		Label    string
	}{disabled, label})
}

func (r *Renderer) AutoplayControls(showsStop bool) (string, error) {
	return r.run("autoplay-controls", struct{ ShowsStop bool }{showsStop})
}

type bannerLine struct {
	Agent, Label, Sentence string
	FailureID              int64
}

type bannerDetail struct {
	Class, Name, Backend, Error string
	Succeeded                   bool
}

func (r *Renderer) FailureBanner(roles []views.RoleHealth) (string, error) {
	var data struct {
		Lines   []bannerLine
		Details []bannerDetail
	}
	for _, h := range roles {
		backend := h.BackendModel
		if backend == "" {
			backend = failureBannerFallback
		}
		class := "error-role"
		if h.LastError != "" {
			class = "error-role degraded"
			data.Lines = append(data.Lines, bannerLine{
				Agent: string(h.Role), Label: h.Role.Label(), Sentence: h.Role.Sentence(), FailureID: h.FailureID,
			})
		}
		data.Details = append(data.Details, bannerDetail{
			Class: class, Name: h.Role.Label(), Backend: backend, Error: h.LastError,
			Succeeded: h.LastError == "" && h.BackendModel != "",
		})
	}
	return r.run("failure-banner", data)
}

type worldOption struct {
	views.WorldChoice
	SettingsJSON string
}

type personaOption struct {
	views.PersonaChoice
	WorldsJSON string
}

type personaPickerData struct {
	views.PersonaPicker
	WorldGroup, FreeGroup []personaOption
}

type newGameData struct {
	views.NewGameForm
	Worlds           []worldOption
	Personas         personaPickerData
	ModeDefaultsJSON string
}

// settingsFields are the names that the form sends and the dialog script reads back from
// the `data-settings` of a World option.
type settingsFields struct {
	NarratorMode    string  `json:"narrator_mode"`
	Perspective     string  `json:"narrative_perspective"`
	Tense           string  `json:"narrative_tense"`
	System          string  `json:"system_preset_id"`
	Quantifier      string  `json:"quantifier_preset_id"`
	ObjectiveCheck  string  `json:"objective_check_preset_id"`
	Impersonate     string  `json:"impersonate_preset_id"`
	Options         string  `json:"options_preset_id"`
	OptionsAlwaysOn *string `json:"options_always_on"`
}

type modeFields struct {
	Perspective    string `json:"narrative_perspective"`
	System         string `json:"system_preset_id"`
	Quantifier     string `json:"quantifier_preset_id"`
	ObjectiveCheck string `json:"objective_check_preset_id"`
	Impersonate    string `json:"impersonate_preset_id"`
	Options        string `json:"options_preset_id"`
}

type gameSettingsFormData struct {
	views.GameSettingsForm
	ModeDefaultsJSON string
}

func marshalModeDefaults(defaults map[string]views.ModeDefaults) (string, error) {
	modes := map[string]modeFields{}
	for mode, d := range defaults {
		modes[mode] = modeFields{d.Perspective, d.System, d.Quantifier, d.ObjectiveCheck, d.Impersonate, d.Options}
	}
	raw, err := json.Marshal(modes)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func personaOptions(list []views.PersonaChoice) ([]personaOption, error) {
	out := make([]personaOption, 0, len(list))
	for _, p := range list {
		fits := p.FitsWorlds
		if fits == nil {
			fits = []string{}
		}
		raw, err := json.Marshal(fits)
		if err != nil {
			return nil, err
		}
		out = append(out, personaOption{PersonaChoice: p, WorldsJSON: string(raw)})
	}
	return out, nil
}

func (r *Renderer) NewGameForm(f views.NewGameForm) (string, error) {
	worldGroup, err := personaOptions(f.Personas.WorldGroup)
	if err != nil {
		return "", err
	}
	freeGroup, err := personaOptions(f.Personas.FreeGroup)
	if err != nil {
		return "", err
	}
	data := newGameData{
		NewGameForm: f,
		Personas:    personaPickerData{PersonaPicker: f.Personas, WorldGroup: worldGroup, FreeGroup: freeGroup},
	}
	for _, w := range f.Worlds {
		fields := settingsFields{
			NarratorMode: w.Settings.NarratorMode, Perspective: w.Settings.Perspective, Tense: w.Settings.Tense,
			System: w.Settings.System, Quantifier: w.Settings.Quantifier, ObjectiveCheck: w.Settings.ObjectiveCheck,
			Impersonate: w.Settings.Impersonate, Options: w.Settings.Options,
		}
		if w.Settings.OptionsAlwaysOn {
			on := "true"
			fields.OptionsAlwaysOn = &on
		}
		raw, err := json.Marshal(fields)
		if err != nil {
			return "", err
		}
		data.Worlds = append(data.Worlds, worldOption{WorldChoice: w, SettingsJSON: string(raw)})
	}
	modesJSON, err := marshalModeDefaults(f.ModeDefaults)
	if err != nil {
		return "", err
	}
	data.ModeDefaultsJSON = modesJSON
	return r.run("new-game-form", data)
}

func (r *Renderer) Games(v views.GamesPanel) (string, error) { return r.run("games", v) }

func (r *Renderer) GameSettingsForm(f views.GameSettingsForm) (string, error) {
	modesJSON, err := marshalModeDefaults(f.ModeDefaults)
	if err != nil {
		return "", err
	}
	return r.run("game-settings-form", gameSettingsFormData{
		GameSettingsForm: f,
		ModeDefaultsJSON: modesJSON,
	})
}

type ConnectionTestResult struct {
	BackendName string
	ModelName   string
	ElapsedMs   int64
	Error       string
	PopoverID   string
}

type ConnectionTestDialog struct {
	ConnectionName string
	Result         ConnectionTestResult
}

func (r *Renderer) Settings(v views.SettingsPanel) (string, error) { return r.run("settings", v) }

func (r *Renderer) PromptStorageEnableDialog() (string, error) {
	return r.run("prompt-storage-enable-dialog", nil)
}

func (r *Renderer) PromptStoragePurgeDialog() (string, error) {
	return r.run("prompt-storage-purge-dialog", nil)
}

func (r *Renderer) ConnectionForm(v views.ConnectionForm) (string, error) {
	return r.run("connection-form", v)
}

func (r *Renderer) ConnectionTestResult(v ConnectionTestResult) (string, error) {
	return r.run("connection-test-result", v)
}

func (r *Renderer) ConnectionTestDialog(v ConnectionTestDialog) (string, error) {
	return r.run("connection-test-dialog", v)
}

func (r *Renderer) LLMMessages(v views.LLMMessagesPanel) (string, error) {
	return r.run("llm-messages", v)
}

func (r *Renderer) LLMMessageRecord(v views.LLMMessageRecord) (string, error) {
	return r.run("llm-message-record", v)
}

func (r *Renderer) RoomDialog(v views.RoomDialog) (string, error) {
	return r.run("room-dialog", v)
}

func (r *Renderer) PromptPresets(v views.PromptPresetsPanel) (string, error) {
	return r.run("prompt-presets", v)
}

func (r *Renderer) PromptPresetAddForm(v views.PromptPresetAddForm) (string, error) {
	return r.run("prompt-preset-add-form", v)
}

func (r *Renderer) PromptPresetEditForm(v views.PromptPresetEditForm) (string, error) {
	return r.run("prompt-preset-edit-form", v)
}

func (r *Renderer) PromptPresetViewForm(v views.PromptPresetViewForm) (string, error) {
	return r.run("prompt-preset-view-form", v)
}

func (r *Renderer) Worlds(v views.WorldsPanel) (string, error) {
	return r.run("worlds", v)
}

func (r *Renderer) ObjectiveForm(v views.NewObjectiveForm) (string, error) {
	return r.run("new-objective-form", v)
}

func (r *Renderer) WorldForm(v views.WorldForm) (string, error) {
	return r.run("world-form", v)
}

func (r *Renderer) WorldImportForm() (string, error) {
	return r.run("world-import-form", nil)
}

func (r *Renderer) GameImportForm() (string, error) {
	return r.run("game-import-form", nil)
}

func (r *Renderer) CharacterForm(v views.CharacterForm) (string, error) {
	return r.run("character-form", v)
}

func (r *Renderer) CharacterDeleteConfirm(v views.CharacterDeleteConfirm) (string, error) {
	return r.run("character-delete-confirm", v)
}

func (r *Renderer) CopyDialog(v views.CopyDialog) (string, error) {
	return r.run("copy-dialog", v)
}

func (r *Renderer) PersonaForm(v views.PersonaForm) (string, error) {
	return r.run("persona-form", v)
}

func (r *Renderer) TriggerForm(v views.TriggerForm) (string, error) {
	return r.run("trigger-form", v)
}

func (r *Renderer) TextCheckPreview(v views.TextCheckPreview) (string, error) {
	return r.run("text-check-preview", v)
}

func (r *Renderer) GameCharacterPreview(v views.GameCharacterPreview) (string, error) {
	return r.run("game-character-preview", v)
}

func (r *Renderer) GameCharacterCard(v views.GameCharacterCard) (string, error) {
	return r.run("game-character-form", v)
}

type storyHistoryBandData struct {
	RoomName   string
	RegionName string
	AddedRoom  bool
	Class      string
	WidthPct   string
	Title      string
	StartIndex int
	EndIndex   int
}

type storyHistoryMarkerData struct {
	Index          int
	MessageID      int64
	TargetPage     int
	LeftPct        string
	Label          string
	HasCardChanges bool
}

type storyHistoryCharTagData struct {
	Name  string
	Color string
}

type storyHistoryStateHeaderData struct {
	RoomName          string
	RegionName        string
	AddedRoom         bool
	StoryStart        bool
	CharactersPresent []storyHistoryCharTagData
}

type storyHistoryMemoryEntryData struct {
	FirstIndex   int
	LastIndex    int
	StoryTime    string
	Place        string
	TookPartText string
	OthersText   string
	WhatHappened string
}

type storyHistoryCardChangeData struct {
	SourceIndex  int
	TargetName   string
	FieldLabel   string
	ReplacedText string
	NewText      string
	Undone       bool
}

type storyHistoryCutData struct {
	RangeText         string
	DroppedLore       []views.StoryHistoryDroppedItem
	DroppedCharacters []views.StoryHistoryDroppedItem
}

type storyHistoryMemoryWriteData struct {
	OwningIndex     int
	OwningMessageID int64
	SummaryText     string
	CardChangeBadge string
	EntriesTitle    string
	Entries         []storyHistoryMemoryEntryData
	CardChanges     []storyHistoryCardChangeData
	HistoryCut      *storyHistoryCutData
}

type storyHistoryEntryData struct {
	Index              int
	ID                 int64
	Time               string
	LogType            string
	KindLabel          string
	SpeakerName        string
	EventHeader        string
	IsEvent            bool
	HTML               template.HTML
	HasMultipleSwipes  bool
	DisplaySwipeNumber int
	SwipeCount         int
	StateHeader        *storyHistoryStateHeaderData
	StartsHistorySpace bool
	MemoryWrite        *storyHistoryMemoryWriteData
}

type storyHistoryData struct {
	HasMessages     bool
	Page            int
	TotalPages      int
	PageSize        int
	TotalMessages   int
	FirstIndex      int
	LastIndex       int
	HasPrevious     bool
	HasNext         bool
	PreviousPage    int
	NextPage        int
	ScrubberReadout string
	BracketLeftPct  string
	BracketWidthPct string
	RoomBands       []storyHistoryBandData
	EventMarkers    []storyHistoryMarkerData
	MemoryMarkers   []storyHistoryMarkerData
	Ticks           []int
	Entries         []storyHistoryEntryData
}

func (r *Renderer) StoryHistory(v views.StoryHistory) (string, error) {
	if v.TotalMessages == 0 {
		return r.run("story-history", storyHistoryData{})
	}
	pageSize := v.PageSize
	if pageSize <= 0 {
		pageSize = views.StoryWindowSize
	}
	total := v.TotalMessages
	leftPct := float64(max(0, v.FirstIndex-1)) / float64(total) * 100
	rawWidthPct := float64(max(1, v.LastIndex-v.FirstIndex+1)) / float64(total) * 100
	widthPct := min(100.0, max(2.4, rawWidthPct))
	clampedLeft := min(leftPct, 100.0-widthPct)

	data := storyHistoryData{
		HasMessages:     true,
		Page:            v.Page,
		TotalPages:      v.TotalPages,
		PageSize:        pageSize,
		TotalMessages:   total,
		FirstIndex:      v.FirstIndex,
		LastIndex:       v.LastIndex,
		HasPrevious:     v.HasPrevious,
		HasNext:         v.HasNext,
		PreviousPage:    v.PreviousPage,
		NextPage:        v.NextPage,
		ScrubberReadout: fmt.Sprintf("Page %d of %d · Messages #%d–#%d", v.Page, v.TotalPages, v.FirstIndex, v.LastIndex),
		BracketLeftPct:  fmt.Sprintf("%.4f", clampedLeft),
		BracketWidthPct: fmt.Sprintf("%.4f", widthPct),
		Ticks:           storyHistoryTicks(total),
	}

	data.RoomBands = make([]storyHistoryBandData, 0, len(v.Timeline.RoomBands))
	for idx, b := range v.Timeline.RoomBands {
		count := max(1, b.EndIndex-b.StartIndex+1)
		bandWidth := float64(count) / float64(total) * 100
		cls := "is-odd"
		if b.AddedRoom {
			cls = "is-added"
		} else if idx%2 == 0 {
			cls = "is-even"
		}
		title := b.RoomName
		if b.RegionName != "" {
			title = fmt.Sprintf("%s (%s)", b.RoomName, b.RegionName)
		}
		data.RoomBands = append(data.RoomBands, storyHistoryBandData{
			RoomName:   b.RoomName,
			RegionName: b.RegionName,
			AddedRoom:  b.AddedRoom,
			Class:      cls,
			WidthPct:   fmt.Sprintf("%.4f", bandWidth),
			Title:      title,
			StartIndex: b.StartIndex,
			EndIndex:   b.EndIndex,
		})
	}

	data.EventMarkers = make([]storyHistoryMarkerData, 0, len(v.Timeline.EventMarkers))
	for _, ev := range v.Timeline.EventMarkers {
		pct := (float64(ev.Index-1) + 0.5) / float64(total) * 100
		label := fmt.Sprintf("#%d · %s", ev.Index, ev.EventName)
		if ev.RoomName != "" {
			label = fmt.Sprintf("#%d · %s (%s)", ev.Index, ev.EventName, ev.RoomName)
		}
		data.EventMarkers = append(data.EventMarkers, storyHistoryMarkerData{
			Index:      ev.Index,
			MessageID:  int64(ev.MessageID),
			TargetPage: (ev.Index-1)/pageSize + 1,
			LeftPct:    fmt.Sprintf("%.4f", pct),
			Label:      label,
		})
	}

	data.MemoryMarkers = make([]storyHistoryMarkerData, 0, len(v.Timeline.MemoryMarkers))
	for _, mw := range v.Timeline.MemoryMarkers {
		pct := (float64(mw.Index-1) + 0.5) / float64(total) * 100
		label := fmt.Sprintf("#%d · Story memory updated", mw.Index)
		if mw.EntryCount > 0 {
			label = fmt.Sprintf("#%d · Story memory updated (+%d %s, #%d–#%d)",
				mw.Index, mw.EntryCount, pluralWord(mw.EntryCount, "entry", "entries"), mw.FirstIndex, mw.LastIndex)
		}
		if mw.HasCardChanges {
			label += " · Card change"
		}
		data.MemoryMarkers = append(data.MemoryMarkers, storyHistoryMarkerData{
			Index:          mw.Index,
			MessageID:      int64(mw.MessageID),
			TargetPage:     (mw.Index-1)/pageSize + 1,
			LeftPct:        fmt.Sprintf("%.4f", pct),
			Label:          label,
			HasCardChanges: mw.HasCardChanges,
		})
	}

	data.Entries = make([]storyHistoryEntryData, 0, len(v.Entries))
	for _, e := range v.Entries {
		images := markdown.NoImages
		if e.ShowsImages {
			images = markdown.AllImages
		}
		data.Entries = append(data.Entries, storyHistoryEntryData{
			Index:              e.Index,
			ID:                 int64(e.ID),
			Time:               e.Time,
			LogType:            e.LogType,
			KindLabel:          e.KindLabel,
			SpeakerName:        e.SpeakerName,
			EventHeader:        e.EventHeader,
			IsEvent:            e.Kind == story.MessageEventNarration,
			HTML:               template.HTML(markdown.ToHTML(e.Text, images)), // the converter escapes raw HTML
			HasMultipleSwipes:  e.SwipeCount > 1,
			DisplaySwipeNumber: e.ActiveSwipeIndex + 1,
			SwipeCount:         e.SwipeCount,
			StateHeader:        renderStoryHistoryStateHeader(e.Index, e.StateHeader),
			StartsHistorySpace: e.StartsHistorySpace,
			MemoryWrite:        renderStoryHistoryMemoryWrite(e.MemoryWrite),
		})
	}
	return r.run("story-history", data)
}

func pluralWord(n int, singular, plural string) string {
	if n == 1 {
		return singular
	}
	return plural
}

func storyHistoryTicks(total int) []int {
	var raw []int
	if total > 10 {
		raw = []int{
			1,
			int(math.Round(float64(total) * 0.25)),
			int(math.Round(float64(total) * 0.5)),
			int(math.Round(float64(total) * 0.75)),
			total,
		}
	} else {
		raw = []int{1, total}
	}
	var out []int
	for _, n := range raw {
		if n >= 1 && n <= total && (len(out) == 0 || out[len(out)-1] < n) {
			out = append(out, n)
		}
	}
	return out
}

func renderStoryHistoryStateHeader(index int, h *views.StoryHistoryStateHeader) *storyHistoryStateHeaderData {
	if h == nil {
		return nil
	}
	chars := make([]storyHistoryCharTagData, 0, len(h.CharactersPresent))
	for _, ch := range h.CharactersPresent {
		color := ch.Color
		if color == "" {
			color = "#a3a3a3"
		}
		chars = append(chars, storyHistoryCharTagData{Name: ch.Name, Color: color})
	}
	return &storyHistoryStateHeaderData{
		RoomName:          h.RoomName,
		RegionName:        h.RegionName,
		AddedRoom:         h.AddedRoom,
		StoryStart:        index == 1,
		CharactersPresent: chars,
	}
}

func renderStoryHistoryMemoryWrite(mw *views.StoryHistoryMemoryWrite) *storyHistoryMemoryWriteData {
	if mw == nil {
		return nil
	}
	var summaryParts []string
	if len(mw.Entries) > 0 {
		first := mw.Entries[0].FirstIndex
		last := mw.Entries[len(mw.Entries)-1].LastIndex
		summaryParts = append(summaryParts, fmt.Sprintf("Added %d %s (#%d–#%d)",
			len(mw.Entries), pluralWord(len(mw.Entries), "entry", "entries"), first, last))
	}
	if mw.HistoryCut != nil {
		c := mw.HistoryCut
		summaryParts = append(summaryParts, fmt.Sprintf("%d %s left History space",
			c.LeftCount, pluralWord(c.LeftCount, "Message", "Messages")))
		if dropped := len(c.DroppedLore) + len(c.DroppedCharacters); dropped > 0 {
			summaryParts = append(summaryParts, fmt.Sprintf("%d dropped", dropped))
		}
	}
	if len(summaryParts) == 0 && len(mw.CardChanges) > 0 {
		summaryParts = append(summaryParts, "Card changes written")
	}

	var cardBadge string
	if n := len(mw.CardChanges); n > 0 {
		cardBadge = fmt.Sprintf("%d Card %s", n, pluralWord(n, "change", "changes"))
	}

	entries := make([]storyHistoryMemoryEntryData, 0, len(mw.Entries))
	for _, e := range mw.Entries {
		entries = append(entries, storyHistoryMemoryEntryData{
			FirstIndex:   e.FirstIndex,
			LastIndex:    e.LastIndex,
			StoryTime:    e.StoryTime,
			Place:        e.Place,
			TookPartText: strings.Join(e.TookPart, ", "),
			OthersText:   strings.Join(e.Others, ", "),
			WhatHappened: e.WhatHappened,
		})
	}

	changes := make([]storyHistoryCardChangeData, 0, len(mw.CardChanges))
	for _, c := range mw.CardChanges {
		changes = append(changes, storyHistoryCardChangeData{
			SourceIndex:  c.SourceIndex,
			TargetName:   c.TargetName,
			FieldLabel:   storyHistoryFieldLabel(c.Field, c.PartnerName),
			ReplacedText: c.ReplacedText,
			NewText:      c.NewText,
			Undone:       c.Undone,
		})
	}

	var cut *storyHistoryCutData
	if mw.HistoryCut != nil {
		hc := mw.HistoryCut
		cut = &storyHistoryCutData{
			RangeText: fmt.Sprintf("#%d–#%d (%d %s)",
				hc.FirstLeftIndex, hc.LastLeftIndex, hc.LeftCount, pluralWord(hc.LeftCount, "Message", "Messages")),
			DroppedLore:       hc.DroppedLore,
			DroppedCharacters: hc.DroppedCharacters,
		}
	}

	return &storyHistoryMemoryWriteData{
		OwningIndex:     mw.OwningIndex,
		OwningMessageID: int64(mw.OwningMessageID),
		SummaryText:     strings.Join(summaryParts, " · "),
		CardChangeBadge: cardBadge,
		EntriesTitle:    pluralWord(len(mw.Entries), "Memory entry added", "Memory entries added"),
		Entries:         entries,
		CardChanges:     changes,
		HistoryCut:      cut,
	}
}

func storyHistoryFieldLabel(field story.CardField, partner string) string {
	switch field {
	case story.FieldRole:
		return "Role"
	case story.FieldDescription:
		return "Description"
	case story.FieldPersonality:
		return "Personality"
	case story.FieldScenario:
		return "Scenario"
	case story.FieldExampleDialogue:
		return "Example dialogue"
	case story.FieldSecrets:
		return "Secrets"
	case story.FieldRelationship:
		if partner != "" {
			return "Relationship (" + partner + ")"
		}
		return "Relationship"
	default:
		return string(field)
	}
}
