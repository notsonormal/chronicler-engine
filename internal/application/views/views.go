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
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

// StoryWindowSize is the number of Messages that the story log shows.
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

// Reader reads the screen's data.
type Reader struct {
	store                   ports.Store
	engine                  jobspec.Engine
	env                     calls.Env
	forceStopStoringPrompts bool
	snap                    *boundSnapshot
}

func NewReader(store ports.Store, engine jobspec.Engine) *Reader {
	return &Reader{store: store, engine: engine}
}

// WithEnv configures the environment reader used for API key availability warnings in Settings.
func (r *Reader) WithEnv(env calls.Env) *Reader {
	r.env = env
	return r
}

// WithForceStopStoringPrompts configures whether the Instance file forces Stop storing prompts on.
func (r *Reader) WithForceStopStoringPrompts(forced bool) *Reader {
	r.forceStopStoringPrompts = forced
	return r
}

// WithSnapshot returns a shallow copy of Reader bound to one immutable Engine snapshot for game.
// Concurrent requests keep separate Reader copies.
func (r *Reader) WithSnapshot(game ident.GameID, snap jobspec.GameSnapshot) *Reader {
	return &Reader{
		store:                   r.store,
		engine:                  r.engine,
		env:                     r.env,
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

// Header is the title line: the Display name of the active Game.
type Header struct{ Line string }

// Header falls back to a short line when there is no Game or it cannot be read, so the
// rest of the screen still loads.
func (r *Reader) Header(ctx context.Context, game *ident.GameID, missing ...bool) Header {
	if game == nil {
		if len(missing) > 0 && missing[0] {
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

// LastControls are the actions rendered on the last Message of the story log.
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

// Entry is one row of the story log.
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

// StoryLog is the read model of the `story-log` part.
type StoryLog struct {
	GameID           ident.GameID
	WorldDescription string // Markdown source, empty for none
	CurrentRoomName  string // empty when the last Message's Room is unknown
	Entries          []Entry
	IsBusy           bool
	WritesMemory     bool
	Pending          *PendingInput
}

func (r *Reader) StoryLog(ctx context.Context, id ident.GameID) (StoryLog, error) {
	view := StoryLog{GameID: id, IsBusy: r.IsBusy(ctx, id)}
	// Read persisted Messages before checking Pending: live reads rely on Story-before-Pending
	// ordering, while snapshot reads (captured before Story) suppress Pending once a Message
	// newer than snap.PendingAfterID has committed so the typed Input is never shown twice.
	msgs, err := r.store.Story(ctx, id)
	if errors.Is(err, errtext.ErrNotFound) {
		return view, nil
	}
	if err != nil {
		return StoryLog{}, err
	}
	if text, ok := r.pending(ctx, id, msgs); ok {
		view.Pending = &PendingInput{Text: text}
	}
	st := r.status(ctx, id)
	if st.Busy && (st.Step == jobspec.StepWrite || st.Step == jobspec.StepWriteAhead) && strings.HasSuffix(st.Label, jobspec.LabelMemory) {
		view.WritesMemory = true
	}
	if len(msgs) == 0 {
		return view, nil
	}
	totalMsgs := len(msgs)
	holdsFirst := totalMsgs <= StoryWindowSize
	if !holdsFirst {
		msgs = msgs[totalMsgs-StoryWindowSize:]
	}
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

// Portrait is a Character's image in the sidebar.
type Portrait struct{ Image, Name string }

// Sidebar is the read model of the `visual-sidebar` part.
type Sidebar struct {
	RoomImage  string // empty for none
	RoomName   string
	Characters []Portrait
}

func (r *Reader) Sidebar(ctx context.Context, id ident.GameID) (Sidebar, error) {
	msgs, err := r.store.Story(ctx, id)
	if err != nil {
		return Sidebar{}, err
	}
	if len(msgs) == 0 {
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
	state := activeSwipe(msgs[len(msgs)-1]).State
	room, ok := state.Room(w.Map)
	if !ok {
		return Sidebar{}, errors.New("the current Room is not in the map: " + string(state.CurrentRoomID))
	}
	out := Sidebar{RoomImage: room.ImagePath, RoomName: room.Name}
	if out.RoomImage == "" {
		out.RoomImage = w.DefaultRoomImage
	}
	// The order of the World keeps each portrait in its place from one Narration to the next.
	for _, c := range chars {
		if !slices.Contains(state.CharactersPresent, c.ID) || c.PreferredImage() == "" {
			continue
		}
		out.Characters = append(out.Characters, Portrait{Image: c.PreferredImage(), Name: c.Name})
	}
	return out, nil
}

// OptionsDock is the read model of the `options-dock` part.
type OptionsDock struct {
	Options []string
	IsBusy  bool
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
	return OptionsDock{
		Options: dock.Offered,
		IsBusy:  r.status(ctx, id).SendHeld,
		Failure: dock.Failure,
	}, nil
}

// StatusKind is which status element the status display shows.
type StatusKind int

const (
	Idle StatusKind = iota
	Thinking
	Autoplay
	Failed
)

// Status is the read model of the `status-display` part.
type Status struct {
	Kind    StatusKind
	Label   string // for Thinking or Autoplay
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

// SendMode is what the `send-control` part shows.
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

// MoreActionsDisabled is true while a Job holds Send.
func (r *Reader) MoreActionsDisabled(ctx context.Context, id ident.GameID) bool {
	return r.status(ctx, id).SendHeld
}

// AutoplayStartDisabled is true while any Job or Autoplay run holds the Game.
func (r *Reader) AutoplayStartDisabled(ctx context.Context, id ident.GameID) bool {
	return r.status(ctx, id).Busy
}

// AutoplayStopShown is true while an Autoplay run holds the Game.
func (r *Reader) AutoplayStopShown(ctx context.Context, id ident.GameID) bool {
	return r.status(ctx, id).State == jobspec.StatusAutoplay
}

// RoleHealth is the newest call of a Role, as the failure banner and Settings panel read it.
type RoleHealth struct {
	Role         failure.Role
	HasCalls     bool
	FailureID    int64
	BackendModel string
	LastError    string
	At           time.Time
}

// Summary formats the Settings panel summary line for a degraded Role.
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

// RoleHealthAll returns the engine-wide health of every Role in failure.AllRoles order.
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

// FailureBanner is the engine-wide role health, from the newest call of each Role. It is
// empty while no Role's newest call failed. When one failed, it lists every Role, so the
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

// IsBusy is true while a Job or run holds the Game.
func (r *Reader) IsBusy(ctx context.Context, id ident.GameID) bool {
	return r.status(ctx, id).Busy
}
