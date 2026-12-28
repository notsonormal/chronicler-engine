package jobsuite

import (
	"bytes"
	"fmt"
	"sync"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/observe"
	"github.com/notsonormal/chronicler-engine/internal/testkit/tlc"
)

// Step is a step that the Recorder was told of.
type recStep struct {
	Name   string
	Fields observe.Fields
}

// Recorder is the Observer of a test. It writes the NDJSON log that `models/d1/Trace.tla` reads,
// keeps the steps for the test to read, and notes each step that does not follow the contract of
// `observer.go` (an unknown name, a missing or mistyped field). It is safe for concurrent use.
type recorder struct {
	gate
	mu       sync.Mutex
	buf      bytes.Buffer
	log      *tlc.Log
	steps    []recStep
	problems []string
	onStep   func(recStep)
}

var _ observe.Observer = (*recorder)(nil)

// New is an empty Recorder.
func newRecorder() *recorder {
	r := &recorder{}
	r.log = tlc.NewLog(&r.buf)
	return r
}

// OnStep sets a function that is called, under the lock of the Recorder, for each step.
func (r *recorder) OnStep(fn func(recStep)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.onStep = fn
}

// Step records a step of the design.
func (r *recorder) Step(name string, fields observe.Fields) { r.add(name, fields, false) }

// Harness records a step of the page: Start, Typing or PageLoad.
func (r *recorder) Harness(name string, fields observe.Fields) { r.add(name, fields, true) }

func (r *recorder) add(name string, fields observe.Fields, harness bool) {
	r.Pass()
	r.mu.Lock()
	defer r.mu.Unlock()
	if problem := recCheck(name, fields, harness); problem != "" {
		r.problems = append(r.problems, fmt.Sprintf("step %d: %s", len(r.steps)+1, problem))
	}
	copied := observe.Fields{}
	for k, v := range fields {
		copied[k] = v
	}
	st := recStep{Name: name, Fields: copied}
	r.steps = append(r.steps, st)
	r.log.Step(name, copied)
	if r.onStep != nil {
		r.onStep(st)
	}
}

// Log is the NDJSON log so far.
func (r *recorder) Log() []byte {
	r.mu.Lock()
	defer r.mu.Unlock()
	return bytes.Clone(r.buf.Bytes())
}

// Steps are the steps so far.
func (r *recorder) Steps() []recStep {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]recStep(nil), r.steps...)
}

// Count is the number of steps with the name.
func (r *recorder) Count(name string) int {
	n := 0
	for _, s := range r.Steps() {
		if s.Name == name {
			n++
		}
	}
	return n
}

// Problems are the steps that broke the contract of the Observer, and the error of the writer.
func (r *recorder) Problems() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := append([]string(nil), r.problems...)
	if err := r.log.Err(); err != nil {
		out = append(out, "log writer: "+err.Error())
	}
	return out
}

type recKind int

const (
	str recKind = iota
	boolean
	integer
	strList
	boolList
)

type recShape struct {
	required map[string]recKind
	optional map[string]recKind
	harness  bool
}

var recGame = map[string]recKind{jobspec.FieldGame: str}

func recWith(base map[string]recKind, extra map[string]recKind) map[string]recKind {
	out := map[string]recKind{}
	for k, v := range base {
		out[k] = v
	}
	for k, v := range extra {
		out[k] = v
	}
	return out
}

var recJobOnly = map[string]recKind{jobspec.FieldJob: str}

var recShapes = map[string]recShape{
	jobspec.ActStart:    {required: map[string]recKind{jobspec.FieldGames: strList, jobspec.FieldActive: str, jobspec.FieldToggles: boolList}, harness: true},
	jobspec.ActTyping:   {required: recGame, harness: true},
	jobspec.ActPageLoad: {harness: true},

	jobspec.ActStaleRefused: {required: recGame},
	jobspec.ActRefused:      {required: recWith(recGame, map[string]recKind{jobspec.FieldRequest: str})},
	jobspec.ActSendAccept: {required: recWith(recGame, map[string]recKind{
		jobspec.FieldKind: str, jobspec.FieldJob: str, jobspec.FieldWriteAhead: boolean})},
	jobspec.ActAccept500: {required: recGame},
	jobspec.ActRetryAccept: {required: recWith(recGame, map[string]recKind{
		jobspec.FieldJob: str, jobspec.FieldWriteAhead: boolean})},
	jobspec.ActRetriggerAccept: {required: recWith(recGame, map[string]recKind{
		jobspec.FieldJob: str, jobspec.FieldWriteAhead: boolean})},
	jobspec.ActDraftAccept: {required: recWith(recGame, map[string]recKind{
		jobspec.FieldJob: str, jobspec.FieldAgain: boolean})},
	jobspec.ActUseAccept: {required: recGame,
		optional: map[string]recKind{jobspec.FieldJob: str, jobspec.FieldWriteAhead: boolean}},
	jobspec.ActUseAcceptFails: {required: recWith(recGame, map[string]recKind{jobspec.FieldKind: str})},
	jobspec.ActSwipeSwitch: {required: recWith(recGame, map[string]recKind{
		jobspec.FieldSwipe: integer, jobspec.FieldOffersRetrigger: boolean})},
	jobspec.ActRemoveLastMessage: {required: recWith(recGame, map[string]recKind{jobspec.FieldOffersRetrigger: boolean})},
	jobspec.ActEditClearDock:     {required: recGame},
	jobspec.ActSaveGameSettings:  {required: recWith(recGame, map[string]recKind{jobspec.FieldToggle: boolean})},
	jobspec.ActStartRun:          {required: recWith(recGame, map[string]recKind{jobspec.FieldBudget: integer})},
	jobspec.ActStop:              {required: recGame},
	jobspec.ActStopFails:         {required: recGame},
	jobspec.ActSwitchGame:        {required: recGame},
	jobspec.ActResetGame:         {required: recWith(recGame, map[string]recKind{jobspec.FieldInto: str})},
	jobspec.ActRemoveGame:        {required: recGame},

	jobspec.ActWriteOk: {required: recJobOnly},
	jobspec.ActWriteFails: {required: recWith(recJobOnly, map[string]recKind{jobspec.FieldKind: str}),
		optional: map[string]recKind{jobspec.FieldLineSaved: boolean}},
	jobspec.ActQuantifyOk: {required: recWith(recJobOnly, map[string]recKind{
		jobspec.FieldFires: boolean, jobspec.FieldDegraded: boolean, jobspec.FieldCheckFailed: boolean})},
	jobspec.ActQuantifyFails: {required: recWith(recJobOnly, map[string]recKind{jobspec.FieldKind: str}),
		optional: map[string]recKind{jobspec.FieldLineSaved: boolean}},
	jobspec.ActEventOk:        {required: recJobOnly},
	jobspec.ActEventFails:     {required: recJobOnly, optional: map[string]recKind{jobspec.FieldLineSaved: boolean}},
	jobspec.ActOptionsDone:    {required: recWith(recJobOnly, map[string]recKind{jobspec.FieldOK: boolean}), optional: map[string]recKind{jobspec.FieldLineSaved: boolean}},
	jobspec.ActOptionsMissing: {required: recJobOnly, optional: map[string]recKind{jobspec.FieldLineSaved: boolean}},
	jobspec.ActWriteAheadDone: {required: recWith(recJobOnly, map[string]recKind{jobspec.FieldOK: boolean}), optional: map[string]recKind{jobspec.FieldLineSaved: boolean}},
	jobspec.ActPanic:          {required: recJobOnly, optional: map[string]recKind{jobspec.FieldLineSaved: boolean}},
	jobspec.ActLateAnswer:     {required: recJobOnly},

	jobspec.ActRunNext: {required: recWith(recGame, map[string]recKind{
		jobspec.FieldJob: str, jobspec.FieldWriteAhead: boolean})},
	jobspec.ActRunAcceptFails: {required: recGame},
	jobspec.ActRunRelease:     {required: recGame},
}

func recCheck(name string, fields observe.Fields, harness bool) string {
	sh, ok := recShapes[name]
	if !ok {
		return fmt.Sprintf("%q is not a step of the model", name)
	}
	if sh.harness != harness {
		if harness {
			return fmt.Sprintf("%q is a step of the engine, not of the page", name)
		}
		return fmt.Sprintf("%q is a step of the page: the engine does not report it", name)
	}
	for key, want := range sh.required {
		v, ok := fields[key]
		if !ok {
			return fmt.Sprintf("%s: the field %q is missing", name, key)
		}
		if !recTyped(v, want) {
			return fmt.Sprintf("%s: the field %q is %T", name, key, v)
		}
	}
	for key, v := range fields {
		want, ok := sh.required[key]
		if !ok {
			want, ok = sh.optional[key]
		}
		if !ok {
			return fmt.Sprintf("%s: the field %q is not defined", name, key)
		}
		if !recTyped(v, want) {
			return fmt.Sprintf("%s: the field %q is %T", name, key, v)
		}
	}
	return ""
}

func recTyped(v any, k recKind) bool {
	switch k {
	case str:
		switch v.(type) {
		case string, jobspec.GameID:
			return true
		}
	case boolean:
		_, ok := v.(bool)
		return ok
	case integer:
		switch v.(type) {
		case int, int64, int32, uint, uint64, float64:
			return true
		}
	case strList:
		switch v.(type) {
		case []string, []jobspec.GameID, []any:
			return true
		}
	case boolList:
		switch v.(type) {
		case []bool, []any:
			return true
		}
	}
	return false
}
