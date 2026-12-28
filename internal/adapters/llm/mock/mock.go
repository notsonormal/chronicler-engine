// Package mock is a scripted ports.Model. Tests and the browser tests use it: it answers
// from a queue, can hold a call until it is let go, and records every request.
package mock

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
)

type Reply struct {
	Text  string
	Err   error
	Delay time.Duration
	Gate  <-chan struct{}
	// Hold holds the call until Release names its kind, for a caller that has no channel
	// to close, such as a script file.
	Hold bool
	// Started, when set, is closed when a call takes this reply.
	Started chan<- struct{}
	Panic   any
	Cut     bool
}

// Model is the scripted model. Replies are queued by the kind of call, as KindOf names it.
// A call with an empty queue gets the default answer of its kind.
type Model struct {
	mu       sync.Mutex
	queues   map[string][]Reply
	requests []ports.ModelRequest
	started  chan struct{}
	// held are the calls that wait for Release, by kind, oldest first. arrived is closed
	// and replaced each time a call joins them.
	held    map[string][]heldCall
	arrived chan struct{}
}

type heldCall struct {
	ctx     context.Context
	release chan struct{}
}

func New() *Model {
	return &Model{
		queues: map[string][]Reply{}, started: make(chan struct{}, 64),
		held: map[string][]heldCall{}, arrived: make(chan struct{}),
	}
}

func (m *Model) Queue(kind string, replies ...Reply) *Model {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.queues[kind] = append(m.queues[kind], replies...)
	return m
}

func (m *Model) Queued() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, q := range m.queues {
		n += len(q)
	}
	return n
}

// Requests are the requests so far, oldest first.
func (m *Model) Requests() []ports.ModelRequest {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]ports.ModelRequest(nil), m.requests...)
}

// Started receives one value each time a call begins. Values that no test received stay, so
// a test that waits for the call of one reply uses Reply.Started.
func (m *Model) Started() <-chan struct{} { return m.started }

// Release lets the oldest held call of a kind answer. When no such call waits yet, it
// waits for one until the context ends, so a caller cannot run ahead of the call.
func (m *Model) Release(ctx context.Context, kind string) error {
	for {
		m.mu.Lock()
		// A call whose context ended no longer waits, though it may not have left yet.
		for len(m.held[kind]) > 0 {
			call := m.held[kind][0]
			m.held[kind] = m.held[kind][1:]
			if call.ctx.Err() == nil {
				close(call.release)
				m.mu.Unlock()
				return nil
			}
		}
		arrived := m.arrived
		m.mu.Unlock()
		select {
		case <-arrived:
		case <-ctx.Done():
			return fmt.Errorf("mock: no held %s call arrived: %w", kind, ctx.Err())
		}
	}
}

func (m *Model) hold(ctx context.Context, kind string) error {
	call := heldCall{ctx: ctx, release: make(chan struct{})}
	m.mu.Lock()
	m.held[kind] = append(m.held[kind], call)
	close(m.arrived)
	m.arrived = make(chan struct{})
	m.mu.Unlock()
	select {
	case <-call.release:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func KindOf(req ports.ModelRequest) string {
	for _, part := range req.Messages {
		if strings.Contains(part.Text, "<ObjectiveCheck>\n") {
			return "objective_check"
		}
		if strings.Contains(part.Text, "<AvailableRooms>") {
			return "quantifier"
		}
		if strings.Contains(part.Text, "<PreviousEntry>") && strings.Contains(part.Text, "<Messages>") {
			return "memory"
		}
		if strings.Contains(part.Text, "Based on the scene above, respond with options in the format the system instructions specify.") {
			return "options"
		}
	}
	return "narration"
}

var (
	playerInput   = regexp.MustCompile(`(?s)<PlayerInput>\n(.*?)\n</PlayerInput>`)
	latestMessage = regexp.MustCompile(`(?s)<LatestMessage>\n(.*?)\n</LatestMessage>`)
	characterID   = regexp.MustCompile(`<Character id="([^"]*)"`)
	presentBlock  = regexp.MustCompile(`(?s)<PreviousCharactersPresent>(.*?)</PreviousCharactersPresent>`)
	errNoQueue    = "mock: no reply"
	_             = errNoQueue
)

func (m *Model) nextLocked(kind string) (Reply, bool) {
	q := m.queues[kind]
	if len(q) == 0 {
		return Reply{}, false
	}
	m.queues[kind] = q[1:]
	return q[0], true
}

func (m *Model) Complete(ctx context.Context, req ports.ModelRequest) (ports.ModelReply, error) {
	kind := KindOf(req)
	// Record the request and pop its reply under one lock so callers waiting on
	// Requests or Started cannot enqueue a later step's reply ahead of this call.
	m.mu.Lock()
	m.requests = append(m.requests, req)
	reply, scripted := m.nextLocked(kind)
	m.mu.Unlock()
	select {
	case m.started <- struct{}{}:
	default:
	}
	if reply.Started != nil {
		close(reply.Started)
	}
	if !scripted {
		reply = Reply{Text: defaultAnswer(kind, req)}
	}
	if reply.Gate != nil {
		select {
		case <-reply.Gate:
		case <-ctx.Done():
			return ports.ModelReply{}, ctx.Err()
		}
	}
	if reply.Hold {
		if err := m.hold(ctx, kind); err != nil {
			return ports.ModelReply{}, err
		}
	}
	if reply.Panic != nil {
		panic(reply.Panic)
	}
	if reply.Delay > 0 {
		select {
		case <-time.After(reply.Delay):
		case <-ctx.Done():
			return ports.ModelReply{}, ctx.Err()
		}
	}
	raw, _ := json.Marshal(map[string]any{"model": req.Connection.Model, "messages": req.Messages})
	if reply.Err != nil {
		return ports.ModelReply{RawRequest: string(raw)}, reply.Err
	}
	rawResponse, _ := json.Marshal(map[string]string{"content": reply.Text})
	return ports.ModelReply{
		Text: reply.Text, StoppedAtLimit: reply.Cut, RawRequest: string(raw), RawResponse: string(rawResponse),
		Backend: "Mock", Model: req.Connection.Model,
	}, nil
}

func defaultAnswer(kind string, req ports.ModelRequest) string {
	if kind == "memory" {
		return `{"entries":[{"from":1,"to":1,"time":"Day 1","place":"Story","took_part":[],"others":[],"what_happened":"Earlier events occurred."}],"card_changes":[]}`
	}
	if kind == "objective_check" {
		return "[]"
	}
	if kind == "options" {
		return "<Suggestion>Look around carefully.</Suggestion>\n<Suggestion>Wait and listen.</Suggestion>\n<Suggestion>Step forward.</Suggestion>"
	}
	if kind == "narration" {
		last := ""
		for _, part := range req.Messages {
			if part.Role == ports.RoleUser {
				last = part.Text
			}
		}
		if found := playerInput.FindStringSubmatch(last); found != nil {
			return "[MockNarration] " + found[1]
		}
		for i := len(req.Messages) - 1; i >= 0; i-- {
			if req.Messages[i].Role == ports.RoleUser {
				if found := latestMessage.FindStringSubmatch(req.Messages[i].Text); found != nil {
					return "[MockNarration] " + found[1]
				}
			}
		}
		line, _, _ := strings.Cut(last, "\n")
		if line == "" {
			line = "..."
		}
		return "[MockNarration] " + line
	}
	ids := []string{}
	for _, part := range req.Messages {
		if block := presentBlock.FindStringSubmatch(part.Text); block != nil {
			for _, id := range characterID.FindAllStringSubmatch(block[1], -1) {
				ids = append(ids, id[1])
			}
		}
	}
	out, _ := json.Marshal(map[string]any{"characters_present": ids, "movement": map[string]any{"destination": nil}})
	return string(out)
}

// scriptFile is the file named in CHRONICLER_MOCK_SCRIPT.
type scriptFile map[string][]struct {
	Text    string `json:"text"`
	DelayMS int    `json:"delay_ms"`
	Hold    bool   `json:"hold"`
	Status  int    `json:"status"`
	Body    string `json:"body"`
}

// FromFile reads a script: `{"narration":[{"text":"…","hold":true}],"quantifier":[…]}`.
func FromFile(path string) (*Model, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var script scriptFile
	if err := json.Unmarshal(data, &script); err != nil {
		return nil, fmt.Errorf("read the mock script %s: %w", path, err)
	}
	m := New()
	for kind, replies := range script {
		for _, r := range replies {
			reply := Reply{Text: r.Text, Delay: time.Duration(r.DelayMS) * time.Millisecond, Hold: r.Hold}
			if r.Status != 0 {
				reply.Err = &ports.ModelError{Kind: ports.ErrHTTP, Status: r.Status, Detail: r.Body}
			}
			m.Queue(kind, reply)
		}
	}
	return m, nil
}
