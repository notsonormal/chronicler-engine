// Package views builds the read models of the screen parts from the store and the job
// engine. A read model holds data and no HTML, so a renderer is a pure function of it.
package views

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/calls"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/roommap"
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

// NextPromptReader reads the prompt that the next narrator call will build from stored state.
type NextPromptReader interface {
	NextNarratorPrompt(ctx context.Context, gameID ident.GameID, action string) (prompt.NextNarrator, error)
}

type Reader struct {
	store                   ports.Store
	engine                  jobspec.Engine
	nextPrompt              NextPromptReader
	env                     calls.Env
	historySpace            HistorySpaceReader
	forceStopStoringPrompts bool
	snap                    *boundSnapshot
}

func NewReader(store ports.Store, engine jobspec.Engine) *Reader {
	return &Reader{store: store, engine: engine}
}

func (r *Reader) WithNextPrompt(nextPrompt NextPromptReader) *Reader {
	r.nextPrompt = nextPrompt
	return r
}

// The environment reader supplies the API key availability warnings in Settings.
func (r *Reader) WithEnv(env calls.Env) *Reader {
	r.env = env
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

// Returns a new Reader copy so concurrent requests do not share snap.
func (r *Reader) WithSnapshot(game ident.GameID, snap jobspec.GameSnapshot) *Reader {
	return &Reader{
		store:                   r.store,
		engine:                  r.engine,
		nextPrompt:              r.nextPrompt,
		env:                     r.env,
		historySpace:            r.historySpace,
		forceStopStoringPrompts: r.forceStopStoringPrompts,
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

type Header struct{ Line string }

// Falls back to a short line when there is no Game or it cannot be read, so the rest of the
// screen still loads.
func (r *Reader) Header(ctx context.Context, game *ident.GameID, missing bool) Header {
	if game == nil {
		if missing {
			return Header{Line: missingGameLine}
		}
		return Header{Line: noActiveGame}
	}
	g, err := r.store.Game(ctx, *game)
	if err != nil {
		return Header{Line: unreadableGame}
	}
	return Header{Line: g.DisplayName}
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
	Text             string // Markdown source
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
	WorldDescription string // Markdown source, empty for none
	CurrentRoomName  string // empty when the last Message's Room is unknown
	AllowRoomChange  bool
	HasEarlier       bool
	EarlierFrom      ident.MessageID
	Entries          []Entry
	IsBusy           bool
	WritesMemory     bool
	Pending          *PendingInput
}

func WritesMemory(st jobspec.Status) bool {
	return st.Busy && (st.Step == jobspec.StepWrite || st.Step == jobspec.StepWriteAhead) && strings.HasSuffix(st.Label, jobspec.LabelMemory)
}

func (r *Reader) StoryLog(ctx context.Context, id ident.GameID, fromID ident.MessageID) (StoryLog, error) {
	view := StoryLog{GameID: id, IsBusy: r.IsBusy(ctx, id)}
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
	// If fromID was past the last Message (for example after Delete-last), fall back to the newest window.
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
	if WritesMemory(r.status(ctx, id)) {
		view.WritesMemory = true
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
		view.WorldDescription = story.ShownWorldDescription(w, persona.Name)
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

type StatusKind int

const (
	Idle StatusKind = iota
	Thinking
	Autoplay
	Failed
)

type Status struct {
	Kind    StatusKind
	Label   string
	Failure failure.Failure
}

func (r *Reader) Status(ctx context.Context, id ident.GameID) Status {
	st := r.status(ctx, id)
	switch st.State {
	case jobspec.StatusThinking:
		return Status{Kind: Thinking, Label: st.Label}
	case jobspec.StatusAutoplay:
		return Status{Kind: Autoplay, Label: st.Label}
	case jobspec.StatusFailed:
		if line, ok := r.failureLine(ctx, id); ok {
			return Status{Kind: Failed, Failure: line.Failure}
		}
		return Status{Kind: Failed, Failure: failure.Failure{Line: st.Label}}
	case jobspec.StatusIdle:
		return Status{Kind: Idle}
	default:
		return Status{Kind: Idle}
	}
}

type SendMode int

const (
	SendIdle     SendMode = iota
	SendStop              // a Job holds Send: the Stop button alone
	SendBoth              // a tail runs after Send freed: Send + Stop
	SendAutoplay          // an Autoplay run holds the Game: disabled Send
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

// The newest call of a Role, as the failure banner and Settings panel read it.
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

// Returns the health of every Role in failure.AllRoles order.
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

// Empty while no Role's newest call failed. When one failed, it lists every Role, so the
// Details show the healthy ones too.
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
