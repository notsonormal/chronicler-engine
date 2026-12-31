package render

import (
	"encoding/json"
	"html/template"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/markdown"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
)

const (
	continueTooltip         = "Continue — the narrator writes what happens next (Enter)"
	sendAutoplayBusyTooltip = "Send — unavailable while Autoplay is running"
	moreActionsTooltip      = "More actions"
	moreActionsBusyTooltip  = "More actions — unavailable while the narrator is writing"
	autoplayTooltip         = "Let the engine play the Persona for this many cycles"
	autoplayBusyTooltip     = "Autoplay — unavailable while a Job is running"
)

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
	LastJobEnd          string
	Line                string
	Raw                 string
	DemoBudgetExhausted bool
}

func (r *Renderer) Status(v views.Status) (string, error) {
	switch v.Kind {
	case views.Thinking:
		return r.run("status-display", statusData{Kind: "thinking", Label: v.Label, LastJobEnd: string(v.LastJobEnd)})
	case views.Autoplay:
		return r.run("status-display", statusData{Kind: "autoplay", Label: v.Label, LastJobEnd: string(v.LastJobEnd)})
	case views.Failed:
		return r.run("status-display", statusData{
			Kind:                "failed",
			LastJobEnd:          string(v.LastJobEnd),
			Line:                v.Failure.Line,
			Raw:                 v.Failure.Raw,
			DemoBudgetExhausted: v.DemoBudgetExhausted,
		})
	case views.Idle:
	}
	return r.run("status-display", statusData{Kind: "idle", LastJobEnd: string(v.LastJobEnd)})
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

func (r *Renderer) RoomDialog(v views.RoomDialog) (string, error) {
	return r.run("room-dialog", v)
}

func (r *Renderer) TextCheckPreview(v views.TextCheckPreview) (string, error) {
	return r.run("text-check-preview", v)
}
