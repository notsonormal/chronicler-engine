// Package revision holds the revision of what the screen shows. The browser polls the
// stamp and asks for the screen again when it moves.
package revision

import (
	"crypto/rand"
	"fmt"
	"sync"

	"github.com/notsonormal/chronicler-engine/internal/application/observe"
)

// Ledger counts the changes of one server run. The server id tells a restarted server
// from a long-running one, so a counter that starts again at zero is not taken for old.
// One mutex orders counter updates with optional Model 2 observer reports so traces
// match the linearizable order of bumps and reads.
type Ledger struct {
	server   string
	mu       sync.Mutex
	n        uint32
	storyN   uint32
	stateVer uint32
	reqSeq   uint64
	obs      observe.Observer
}

// New starts a Ledger at revision 0. obs receives the Model 2 steps for trace validation, nil for
// none; it must not block and must not call back into the Ledger.
func New(obs observe.Observer) *Ledger {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic("revision: no random bytes: " + err.Error())
	}
	b[6] = b[6]&0x0f | 0x40 // version 4
	b[8] = b[8]&0x3f | 0x80
	return &Ledger{obs: obs, server: fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])}
}

func (l *Ledger) Commit(step string, fields observe.Fields) {
	l.mu.Lock()
	l.stateVer++
	l.n++
	if l.obs != nil {
		l.obs.Step(step, fields)
		l.obs.Step(observe.ActBump, observe.Fields{observe.FieldRev: l.n})
	}
	l.mu.Unlock()
}

func (l *Ledger) BumpData() {
	l.Commit(observe.ActCommitData, observe.Fields{observe.FieldGame: "", observe.FieldBumps: 1})
}

func (l *Ledger) BumpStory() {
	l.mu.Lock()
	l.storyN++
	l.mu.Unlock()
}

func (l *Ledger) StoryVersion() (server string, storyRev uint32) {
	l.mu.Lock()
	n := l.storyN
	l.mu.Unlock()
	return l.server, n
}

func (l *Ledger) Revision() uint32 {
	l.mu.Lock()
	n := l.n
	l.mu.Unlock()
	return n
}

// Stamp is `<server>:<revision>`, the value of the X-Revision header.
func (l *Ledger) Stamp() string {
	l.mu.Lock()
	n := l.n
	l.mu.Unlock()
	return fmt.Sprintf("%s:%d", l.server, n)
}

func (l *Ledger) Changes() (server string, rev uint32) {
	l.mu.Lock()
	n := l.n
	if l.obs != nil {
		l.obs.Step(observe.ActChanges, observe.Fields{observe.FieldRev: n})
	}
	l.mu.Unlock()
	return l.server, n
}

func (l *Ledger) StampScreen() (req, stamp string, rev uint32) {
	l.mu.Lock()
	n := l.n
	if l.obs != nil {
		l.reqSeq++
		req = fmt.Sprintf("r%d", l.reqSeq)
		l.obs.Step(observe.ActScreenBegin, observe.Fields{
			observe.FieldReq: req,
			observe.FieldRev: n,
		})
	}
	l.mu.Unlock()
	return req, fmt.Sprintf("%s:%d", l.server, n), n
}

func (l *Ledger) ScreenSnapshot(req, game string, busy, pending bool) uint32 {
	l.mu.Lock()
	v := l.stateVer
	if l.obs != nil {
		l.obs.Step(observe.ActScreenSnapshot, observe.Fields{
			observe.FieldReq:     req,
			observe.FieldGame:    game,
			observe.FieldDataVer: v,
			observe.FieldBusy:    busy,
			observe.FieldPending: pending,
		})
	}
	l.mu.Unlock()
	return v
}

func (l *Ledger) ScreenRespond(req string, stamp uint32, game string, dataVer uint32, busy, pending bool) {
	l.mu.Lock()
	if l.obs != nil {
		l.obs.Step(observe.ActScreenRespond, observe.Fields{
			observe.FieldReq:     req,
			observe.FieldStamp:   stamp,
			observe.FieldGame:    game,
			observe.FieldDataVer: dataVer,
			observe.FieldBusy:    busy,
			observe.FieldPending: pending,
		})
	}
	l.mu.Unlock()
}

// A failed GET /screen answer: req is empty for a 400 and set for a 500.
func (l *Ledger) ScreenFail(req string, status int) {
	l.mu.Lock()
	if l.obs != nil {
		l.obs.Step(observe.ActScreenFail, observe.Fields{
			observe.FieldReq:    req,
			observe.FieldStatus: status,
			observe.FieldRev:    l.n,
		})
	}
	l.mu.Unlock()
}

func (l *Ledger) StampPost(dialog bool) string {
	l.mu.Lock()
	n := l.n
	if l.obs != nil {
		l.obs.Step(observe.ActPostStamp, observe.Fields{
			observe.FieldRev:    n,
			observe.FieldDialog: dialog,
		})
	}
	l.mu.Unlock()
	return fmt.Sprintf("%s:%d", l.server, n)
}

func (l *Ledger) StaleRefused(named string) {
	l.mu.Lock()
	if l.obs != nil {
		l.obs.Step(observe.ActStaleRefused, observe.Fields{
			observe.FieldGame: named,
			observe.FieldRev:  l.n,
		})
	}
	l.mu.Unlock()
}

func (l *Ledger) WriteRejected(status int) {
	l.mu.Lock()
	if l.obs != nil {
		l.obs.Step(observe.ActWriteRejected, observe.Fields{
			observe.FieldStatus: status,
			observe.FieldRev:    l.n,
		})
	}
	l.mu.Unlock()
}
