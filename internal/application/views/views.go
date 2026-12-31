package views

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/calls"
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/roommap"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

const StoryWindowSize = 50

const (
	noActiveGame    = "No active game"
	missingGameLine = "Game not found"
	unreadableGame  = "Unknown"
	timeOfDayLayout = "15:04"
)

type boundSnapshot struct {
	game ident.GameID
	data jobspec.GameSnapshot
}

type NextPromptReader interface {
	NextNarratorPrompt(ctx context.Context, gameID ident.GameID, action string) (prompt.NextNarrator, error)
}

type Reader struct {
	store                   ports.Store
	engine                  jobspec.Engine
	nextPrompt              NextPromptReader
	env                     calls.Env
	demo                    calls.DemoKey
	worlds                  *catalogue.Worlds
	historySpace            HistorySpaceReader
	forceStopStoringPrompts bool
	browserStorageMode      bool
	snap                    *boundSnapshot
}

// worlds must be the edit-side Worlds service, which holds Undo state.
func NewReader(store ports.Store, worlds *catalogue.Worlds, engine jobspec.Engine) *Reader {
	return &Reader{store: store, worlds: worlds, engine: engine}
}

func (r *Reader) WithNextPrompt(nextPrompt NextPromptReader) *Reader {
	r.nextPrompt = nextPrompt
	return r
}

func (r *Reader) WithEnv(env calls.Env) *Reader {
	r.env = env
	return r
}

func (r *Reader) WithDemo(demo calls.DemoKey) *Reader {
	r.demo = demo
	return r
}

func (r *Reader) WithHistorySpace(hs HistorySpaceReader) *Reader {
	r.historySpace = hs
	return r
}

func (r *Reader) WithForceStopStoringPrompts(forced bool) *Reader {
	r.forceStopStoringPrompts = forced
	return r
}

func (r *Reader) WithBrowserStorageMode(enabled bool) *Reader {
	r.browserStorageMode = enabled
	return r
}

// Copies r so concurrent requests do not share snap.
func (r *Reader) WithSnapshot(game ident.GameID, snap jobspec.GameSnapshot) *Reader {
	return &Reader{
		store:                   r.store,
		engine:                  r.engine,
		nextPrompt:              r.nextPrompt,
		env:                     r.env,
		demo:                    r.demo,
		worlds:                  r.worlds,
		historySpace:            r.historySpace,
		forceStopStoringPrompts: r.forceStopStoringPrompts,
		browserStorageMode:      r.browserStorageMode,
		snap:                    &boundSnapshot{game: game, data: snap},
	}
}

func (r *Reader) snapshotFor(id ident.GameID) (jobspec.GameSnapshot, bool) {
	if r.snap != nil && r.snap.game == id {
		return r.snap.data, true
	}
	return jobspec.GameSnapshot{}, false
}

func (r *Reader) status(ctx context.Context, id ident.GameID) jobspec.Status {
	if snap, ok := r.snapshotFor(id); ok {
		return snap.Status
	}
	return r.engine.Status(ctx, id)
}

func (r *Reader) failureLine(ctx context.Context, id ident.GameID) (jobspec.FailureLine, bool) {
	if snap, ok := r.snapshotFor(id); ok {
		return snap.Failure, snap.HasFailure
	}
	return r.engine.Failure(ctx, id)
}

func (r *Reader) pending(ctx context.Context, id ident.GameID, msgs []story.Message) (string, bool) {
	if snap, ok := r.snapshotFor(id); ok {
		if !snap.HasPending {
			return "", false
		}
		if len(msgs) > 0 && msgs[len(msgs)-1].ID > snap.PendingAfterID {
			return "", false
		}
		return snap.Pending, true
	}
	return r.engine.Pending(ctx, id)
}

type DemoInfo struct {
	Enabled            bool
	ProviderLabel      string
	TermsURL           string
	PrivacyURL         string
	LockedConnectionID ident.ConnectionID
	BudgetExhausted    bool
}

func (r *Reader) demoBudgetExhausted(ctx context.Context, gameID *ident.GameID) bool {
	if !r.demo.Policy.Enabled {
		return false
	}
	if gameID != nil {
		st := r.status(ctx, *gameID)
		switch st.State {
		case jobspec.StatusFailed:
			if fl, ok := r.failureLine(ctx, *gameID); ok {
				return fl.Line == failure.LineDemoLimitReached
			}
			return st.Label == failure.LineDemoLimitReached
		case jobspec.StatusThinking, jobspec.StatusAutoplay:
			return false
		case jobspec.StatusIdle:
		}
	}
	if cfg, err := r.store.Settings(ctx); err == nil {
		locked := r.demo.Policy.LockedConnection.ID
		slots := cfg.Slots
		if slots.Narration != locked &&
			slots.Quantifier != locked &&
			slots.ObjectiveCheck != locked &&
			slots.Impersonate != locked &&
			slots.Options != locked {
			return false
		}
	}
	newest, err := r.store.NewestPerRole(ctx)
	if err != nil {
		return false
	}
	for _, msg := range newest {
		if msg.Error == failure.LineDemoLimitReached {
			return true
		}
	}
	return false
}

func (r *Reader) DemoInfo(ctx context.Context, gameID *ident.GameID) DemoInfo {
	if !r.demo.Policy.Enabled {
		return DemoInfo{}
	}
	return DemoInfo{
		Enabled:            true,
		ProviderLabel:      r.demo.Policy.ProviderLabel,
		TermsURL:           r.demo.Policy.TermsURL,
		PrivacyURL:         r.demo.Policy.PrivacyURL,
		LockedConnectionID: r.demo.Policy.LockedConnection.ID,
		BudgetExhausted:    r.demoBudgetExhausted(ctx, gameID),
	}
}

func (r *Reader) NeedsPrivacyAck(ctx context.Context, gameID *ident.GameID) bool {
	if !r.demo.Policy.Enabled {
		return false
	}
	newest, err := r.store.NewestPerRole(ctx)
	if err == nil && len(newest) > 0 {
		return false
	}
	if gameID != nil {
		win, err := r.store.StoryWindow(ctx, *gameID, ports.StoryWindowQuery{Limit: 2})
		if err == nil && win.Total > 1 {
			return false
		}
	}
	return true
}

type Header struct {
	Line            string
	Demo            DemoInfo
	NeedsPrivacyAck bool
}

// Header gives a fallback line beside the error of a failed read, so the rest of the screen still loads.
func (r *Reader) Header(ctx context.Context, game *ident.GameID, missing bool) (Header, error) {
	demo := r.DemoInfo(ctx, game)
	needsAck := r.NeedsPrivacyAck(ctx, game)
	if game == nil {
		if missing {
			return Header{Line: missingGameLine, Demo: demo, NeedsPrivacyAck: needsAck}, nil
		}
		return Header{Line: noActiveGame, Demo: demo, NeedsPrivacyAck: needsAck}, nil
	}
	g, err := r.store.Game(ctx, *game)
	if err != nil {
		return Header{Line: unreadableGame, Demo: demo, NeedsPrivacyAck: needsAck}, err
	}
	return Header{Line: g.DisplayName, Demo: demo, NeedsPrivacyAck: needsAck}, nil
}

type LastControls struct {
	CanDelete        bool
	CanRetrigger     bool
	CanRetry         bool
	ShowsSwipeArrows bool
	HasPrevious      bool
	PreviousSwipe    int
	HasNext          bool
	NextSwipe        int
}

type Entry struct {
	ID               ident.MessageID
	Time             string
	LogType          string
	Text             string
	ShowsImages      bool
	RoomHeader       string
	EventHeader      string
	SwipeCount       int
	ActiveSwipeIndex int
	Controls         *LastControls
}

type PendingInput struct {
	Time string
	Text string
}

type StoryLog struct {
	GameID           ident.GameID
	WorldDescription string
	CurrentRoomName  string
	AllowRoomChange  bool
	HasEarlier       bool
	EarlierFrom      ident.MessageID
	Entries          []Entry
	IsBusy           bool
	Pending          *PendingInput
	Demo             DemoInfo
	NeedsPrivacyAck  bool
}

func (r *Reader) StoryLog(ctx context.Context, id ident.GameID, fromID ident.MessageID) (StoryLog, error) {
	view := StoryLog{
		GameID:          id,
		IsBusy:          r.IsBusy(ctx, id),
		Demo:            r.DemoInfo(ctx, &id),
		NeedsPrivacyAck: r.NeedsPrivacyAck(ctx, &id),
	}
	// Read persisted Messages before checking Pending: live reads rely on Story-before-Pending
	// ordering, while snapshot reads (captured before Story) suppress Pending once a Message
	// newer than snap.PendingAfterID has committed so the typed Input is never shown twice.
	query := ports.StoryWindowQuery{Limit: StoryWindowSize}
	if fromID > 0 {
		query = ports.StoryWindowQuery{FromID: fromID}
	}
	win, err := r.store.StoryWindow(ctx, id, query)
	if errors.Is(err, errtext.ErrNotFound) {
		return view, nil
	}
	if err != nil {
		return StoryLog{}, err
	}
	if fromID > 0 && win.Total > 0 && len(win.Messages) == 0 {
		win, err = r.store.StoryWindow(ctx, id, ports.StoryWindowQuery{Limit: StoryWindowSize})
		if err != nil {
			return StoryLog{}, err
		}
	}
	msgs := win.Messages
	if text, ok := r.pending(ctx, id, msgs); ok {
		view.Pending = &PendingInput{Text: text}
	}
	if len(msgs) == 0 {
		return view, nil
	}
	if win.HasEarlier {
		prevWin, err := r.store.StoryWindow(ctx, id, ports.StoryWindowQuery{BeforeID: msgs[0].ID, Limit: StoryWindowSize})
		if err != nil {
			return StoryLog{}, err
		}
		if len(prevWin.Messages) > 0 {
			view.HasEarlier = true
			view.EarlierFrom = prevWin.Messages[0].ID
		}
	}
	totalMsgs := win.Total
	holdsFirst := !view.HasEarlier
	game, err := r.store.Game(ctx, id)
	if err != nil {
		return StoryLog{}, err
	}
	w, err := r.store.World(ctx, game.WorldKey)
	if err != nil {
		return StoryLog{}, err
	}
	roomNames := make([]string, len(msgs))
	for i, msg := range msgs {
		sw := activeSwipe(msg)
		if room, ok := sw.State.Room(w.Map); ok {
			roomNames[i] = room.Name
		}
	}
	if holdsFirst {
		persona, err := r.store.Persona(ctx, game.PersonaKey)
		if err != nil {
			return StoryLog{}, err
		}
		view.WorldDescription = story.ShownWorldDescription(w, persona, game.Settings.Perspective, game.Settings.Tense)
	}
	if len(roomNames) > 0 {
		view.CurrentRoomName = roomNames[len(roomNames)-1]
	}
	view.AllowRoomChange = game.Settings.AllowRoomChange
	headers := story.RoomHeaders(roomNames)
	for i, msg := range msgs {
		sw := activeSwipe(msg)
		var eventHeader string
		if sw.EventRecord != nil {
			eventHeader = sw.EventRecord.Name
		}
		entry := Entry{
			ID: msg.ID, Time: msg.Timestamp.UTC().Format(timeOfDayLayout), LogType: logType(msg.Kind),
			Text: sw.Text, ShowsImages: sw.Authored,
			RoomHeader: headers[i], EventHeader: eventHeader,
			SwipeCount: len(msg.Swipes), ActiveSwipeIndex: msg.ActiveSwipeIndex,
		}
		if i == len(msgs)-1 {
			canRetry := story.HasRetry(msg.Kind)
			canRetrigger := story.HasRetrigger(msg.Kind) && sw.State.EventRecord != nil
			swipeCount := len(msg.Swipes)
			showsSwipeArrows := canRetry || swipeCount > 1
			active := msg.ActiveSwipeIndex
			entry.Controls = &LastControls{
				CanDelete:        story.CanDeleteLast(totalMsgs),
				CanRetrigger:     canRetrigger,
				CanRetry:         canRetry,
				ShowsSwipeArrows: showsSwipeArrows,
				HasPrevious:      active > 0,
				PreviousSwipe:    active - 1,
				HasNext:          active+1 < swipeCount,
				NextSwipe:        active + 1,
			}
		}
		view.Entries = append(view.Entries, entry)
	}
	return view, nil
}

func activeSwipe(m story.Message) story.Swipe {
	if m.ActiveSwipeIndex >= 0 && m.ActiveSwipeIndex < len(m.Swipes) {
		return m.Swipes[m.ActiveSwipeIndex]
	}
	return story.Swipe{}
}

func logType(k story.MessageKind) string {
	if story.IsNarrationKind(k) {
		return "narration"
	}
	return "input"
}

type Portrait struct {
	ID    string
	Image string
	Name  string
}

type Sidebar struct {
	RoomImage  string
	RoomName   string
	Characters []Portrait
	RoomMap    roommap.Map
}

func (r *Reader) Sidebar(ctx context.Context, id ident.GameID) (Sidebar, error) {
	states, err := r.store.ActiveSwipeStates(ctx, id)
	if err != nil {
		return Sidebar{}, err
	}
	if len(states) == 0 {
		return Sidebar{}, errors.New("stories_tail: the current state is missing")
	}
	game, err := r.store.Game(ctx, id)
	if err != nil {
		return Sidebar{}, err
	}
	w, err := r.store.World(ctx, game.WorldKey)
	if err != nil {
		return Sidebar{}, err
	}
	chars, err := r.store.Characters(ctx, game.WorldKey)
	if err != nil {
		return Sidebar{}, err
	}
	w.Characters = chars
	state := states[len(states)-1]
	room, ok := state.Room(w.Map)
	if !ok {
		return Sidebar{}, errors.New("the current Room is not in the map: " + string(state.CurrentRoomID))
	}
	out := Sidebar{RoomImage: room.ImagePath, RoomName: room.Name, RoomMap: roommap.Build(w, states)}
	if out.RoomImage == "" {
		out.RoomImage = w.DefaultRoomImage
	}
	// The order of the World keeps each portrait in its place from one Narration to the next.
	for _, c := range chars {
		if !slices.Contains(state.CharactersPresent, c.ID) || c.PreferredImage() == "" {
			continue
		}
		out.Characters = append(out.Characters, Portrait{ID: string(c.ID), Image: c.PreferredImage(), Name: c.Name})
	}
	return out, nil
}

type OptionsDock struct {
	Options []string
	Failure *failure.Failure
}

func (r *Reader) OptionsDock(ctx context.Context, id ident.GameID) (OptionsDock, error) {
	dock, err := r.store.Dock(ctx, id)
	if errors.Is(err, errtext.ErrNotFound) {
		return OptionsDock{}, nil
	}
	if err != nil {
		return OptionsDock{}, err
	}
	out := OptionsDock{Failure: dock.Failure}
	if !r.status(ctx, id).SendHeld {
		out.Options = dock.Offered
	}
	return out, nil
}

type ReadyEvent struct {
	Key  ident.TriggerKey
	Name string
}

type ReadyEvents struct {
	LastMessageID ident.MessageID
	Events        []ReadyEvent
	IsBusy        bool
}

func (r *Reader) ReadyEvents(ctx context.Context, id ident.GameID) (ReadyEvents, error) {
	game, err := r.store.Game(ctx, id)
	if errors.Is(err, errtext.ErrNotFound) {
		return ReadyEvents{}, nil
	}
	if err != nil {
		return ReadyEvents{}, err
	}
	if game.Settings.Events.OrDefault() != story.EventsManual {
		return ReadyEvents{}, nil
	}
	win, err := r.store.StoryWindow(ctx, id, ports.StoryWindowQuery{Limit: 1})
	if err != nil {
		return ReadyEvents{}, err
	}
	if len(win.Messages) == 0 {
		return ReadyEvents{}, nil
	}
	last := win.Messages[len(win.Messages)-1]
	if last.Kind == story.MessageTypedInput {
		return ReadyEvents{}, nil
	}
	w, err := r.store.World(ctx, game.WorldKey)
	if err != nil {
		return ReadyEvents{}, err
	}
	chars, err := r.store.Characters(ctx, game.WorldKey)
	if err != nil {
		return ReadyEvents{}, err
	}
	w.Characters = chars
	ready := rules.ReadyEvents(activeSwipe(last).State, w, game.Settings)
	if len(ready) == 0 {
		return ReadyEvents{}, nil
	}
	events := make([]ReadyEvent, len(ready))
	for i, tr := range ready {
		name := strings.TrimSpace(tr.Narration.Name)
		if name == "" {
			name = string(tr.Key)
		}
		events[i] = ReadyEvent{Key: tr.Key, Name: name}
	}
	return ReadyEvents{
		LastMessageID: last.ID,
		Events:        events,
		IsBusy:        r.IsBusy(ctx, id),
	}, nil
}

type StatusKind int

const (
	Idle StatusKind = iota
	Thinking
	Autoplay
	Failed
)

type Status struct {
	Kind                StatusKind
	Label               string
	Failure             failure.Failure
	DemoBudgetExhausted bool
}

func (r *Reader) Status(ctx context.Context, id ident.GameID) Status {
	st := r.status(ctx, id)
	var base Status
	switch st.State {
	case jobspec.StatusThinking:
		base.Kind = Thinking
		base.Label = st.Label
		return base
	case jobspec.StatusAutoplay:
		base.Kind = Autoplay
		base.Label = st.Label
		return base
	case jobspec.StatusFailed:
		f := failure.Failure{Line: st.Label}
		if line, ok := r.failureLine(ctx, id); ok {
			f = line.Failure
		}
		base.Kind = Failed
		base.Failure = f
		base.DemoBudgetExhausted = r.demo.Policy.Enabled && f.Line == failure.LineDemoLimitReached
		return base
	case jobspec.StatusIdle:
		base.Kind = Idle
		return base
	default:
		base.Kind = Idle
		return base
	}
}

type SendMode int

const (
	SendIdle SendMode = iota
	SendStop
	SendBoth
	SendAutoplay
)

func (r *Reader) SendMode(ctx context.Context, id ident.GameID) SendMode {
	st := r.status(ctx, id)
	switch {
	case st.State == jobspec.StatusAutoplay:
		return SendAutoplay
	case st.SendHeld:
		return SendStop
	case st.Busy:
		return SendBoth
	default:
		return SendIdle
	}
}

func (r *Reader) MoreActionsDisabled(ctx context.Context, id ident.GameID) bool {
	return r.status(ctx, id).SendHeld
}

func (r *Reader) AutoplayStartDisabled(ctx context.Context, id ident.GameID) bool {
	return r.status(ctx, id).Busy
}

func (r *Reader) AutoplayStopShown(ctx context.Context, id ident.GameID) bool {
	return r.status(ctx, id).State == jobspec.StatusAutoplay
}

type RoleHealth struct {
	Role         failure.Role
	HasCalls     bool
	FailureID    int64
	BackendModel string
	LastError    string
	At           time.Time
}

func (h RoleHealth) Summary() string {
	var b strings.Builder
	b.WriteString("Last call failed")
	if !h.At.IsZero() {
		b.WriteString(" at ")
		b.WriteString(h.At.UTC().Format("2006-01-02 15:04:05 UTC"))
	}
	if h.BackendModel != "" {
		b.WriteString(" — ")
		b.WriteString(h.BackendModel)
	}
	return b.String()
}

func (r *Reader) RoleHealthAll(ctx context.Context) ([]RoleHealth, error) {
	newest, err := r.store.NewestPerRole(ctx)
	if err != nil {
		return nil, err
	}
	all := make([]RoleHealth, 0, len(failure.AllRoles))
	for _, role := range failure.AllRoles {
		h := RoleHealth{Role: role}
		if c, ok := newest[role]; ok {
			h.HasCalls = true
			h.FailureID, h.LastError, h.At = c.ID, c.Error, c.At
			h.BackendModel = strings.TrimSpace(c.Provider + " " + c.Model)
		}
		all = append(all, h)
	}
	return all, nil
}

// Lists every Role when any failed so Details show healthy Roles too.
func (r *Reader) FailureBanner(ctx context.Context) ([]RoleHealth, error) {
	all, err := r.RoleHealthAll(ctx)
	if err != nil {
		return nil, err
	}
	for _, h := range all {
		if h.LastError != "" {
			return all, nil
		}
	}
	return nil, nil
}

func (r *Reader) IsBusy(ctx context.Context, id ident.GameID) bool {
	return r.status(ctx, id).Busy
}
