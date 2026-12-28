package tlc

import (
	"encoding/json"
	"io"
	"sync"

	"github.com/notsonormal/chronicler-engine/internal/application/observe"
)

// Log writes the steps that it is told of. It is safe for concurrent use.
type Log struct {
	mu  sync.Mutex
	out io.Writer
	err error
}

var _ observe.Observer = (*Log)(nil)

// NewLog returns a Log that writes to out.
func NewLog(out io.Writer) *Log { return &Log{out: out} }

type line struct {
	Step   string         `json:"step"`
	Fields observe.Fields `json:"fields"`
}

// Step writes one line. A write error is kept for Err, so that the code under test is not
// told of it.
func (l *Log) Step(name string, fields observe.Fields) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.err != nil {
		return
	}
	if fields == nil {
		fields = observe.Fields{}
	}
	data, err := json.Marshal(line{Step: name, Fields: fields})
	if err == nil {
		_, err = l.out.Write(append(data, '\n'))
	}
	l.err = err
}

// Err is the first error of a Step, or nil. A test checks it at the end.
func (l *Log) Err() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.err
}
