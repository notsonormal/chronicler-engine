package jobsuite

import (
	"fmt"
	"sync"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/observe"
)

// actionBox is the Action box of the page for each Game. In the product the page alone keeps it
// (R28), so this double follows the rule of `models/d1/JobBusy.tla` from the steps that the engine
// reports: an Action leaves the box, and comes back when its Job ends with nothing saved.
type actionBox struct {
	next observe.Observer
	mu   sync.Mutex
	text map[string]string      // by Game
	sent map[string]sentFromBox // by Job, until its text is saved
}

type sentFromBox struct{ game, text string }

func newActionBox(next observe.Observer) *actionBox {
	return &actionBox{next: next, text: map[string]string{}, sent: map[string]sentFromBox{}}
}

// Step is the observer of the engine. The engine reports each step under its lock.
func (b *actionBox) Step(name string, f observe.Fields) {
	b.next.Step(name, f)
	b.mu.Lock()
	defer b.mu.Unlock()
	game, job := fmt.Sprint(f[jobspec.FieldGame]), fmt.Sprint(f[jobspec.FieldJob])
	switch name {
	case jobspec.ActSendAccept:
		if b.text[game] != "" {
			b.sent[job] = sentFromBox{game, b.text[game]}
			b.text[game] = ""
		}
	case jobspec.ActWriteOk:
		delete(b.sent, job)
	case jobspec.ActOptionsDone:
		if f[jobspec.FieldOK] == true {
			delete(b.sent, job)
		}
		b.giveBack(job)
	case jobspec.ActWriteFails, jobspec.ActOptionsMissing, jobspec.ActPanic:
		b.giveBack(job)
	case jobspec.ActStop:
		for id, s := range b.sent {
			if s.game == game {
				b.giveBack(id)
			}
		}
	}
}

func (b *actionBox) giveBack(job string) {
	if s, ok := b.sent[job]; ok && b.text[s.game] == "" {
		b.text[s.game] = s.text
	}
	delete(b.sent, job)
}

func (b *actionBox) typed(game jobspec.GameID, text string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.text[game.String()] = text
}

func (b *actionBox) empty(game jobspec.GameID) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.text[game.String()] == ""
}
