package mock_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
)

func narration(input string) ports.ModelRequest {
	return ports.ModelRequest{Messages: []ports.Message{{Role: ports.RoleUser, Text: "<PlayerInput>\n" + input + "\n</PlayerInput>"}}}
}

func quantifierRequest(present string) ports.ModelRequest {
	return ports.ModelRequest{Messages: []ports.Message{
		{Role: ports.RoleSystem, Text: "<AvailableRooms></AvailableRooms>"},
		{Role: ports.RoleUser, Text: "<PreviousCharactersPresent>\n" + present + "</PreviousCharactersPresent>"},
	}}
}

func TestTheDefaultNarrationRepeatsThePlayerInput(t *testing.T) {
	t.Parallel()
	reply, err := mock.New().Complete(context.Background(), narration("look"))
	if err != nil || reply.Text != "[MockNarration] look" {
		t.Fatalf("%q %v", reply.Text, err)
	}
}

func TestTheDefaultQuantifierKeepsTheCharactersThatWerePresent(t *testing.T) {
	t.Parallel()
	reply, _ := mock.New().Complete(context.Background(), quantifierRequest(`  <Character id="ann" name="Ann">x</Character>`+"\n"))
	if !strings.Contains(reply.Text, `"characters_present":["ann"]`) {
		t.Fatal(reply.Text)
	}
}

func TestQueuedRepliesComeInOrderPerKindAndErrorsAreReturned(t *testing.T) {
	t.Parallel()
	boom := errors.New("boom")
	m := mock.New().Queue("narration", mock.Reply{Text: "one"}, mock.Reply{Err: boom})
	if r, _ := m.Complete(context.Background(), narration("x")); r.Text != "one" {
		t.Fatal(r.Text)
	}
	if _, err := m.Complete(context.Background(), narration("x")); !errors.Is(err, boom) {
		t.Fatal(err)
	}
	if len(m.Requests()) != 2 {
		t.Fatal("requests are recorded")
	}
}

func TestAGateHoldsACallUntilItOpensOrTheContextEnds(t *testing.T) {
	t.Parallel()
	gate := make(chan struct{})
	m := mock.New().Queue("narration", mock.Reply{Text: "held", Gate: gate}, mock.Reply{Text: "x", Gate: make(chan struct{})})
	done := make(chan string)
	go func() { r, _ := m.Complete(context.Background(), narration("x")); done <- r.Text }()
	<-m.Started()
	close(gate)
	if got := <-done; got != "held" {
		t.Fatal(got)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := m.Complete(ctx, narration("x")); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestAScriptFileQueuesRepliesWithDelaysAndFailures(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "script.json")
	script := `{"narration":[{"text":"slow","delay_ms":1},{"status":401,"body":"no"}]}`
	if err := os.WriteFile(path, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	m, err := mock.FromFile(path)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	if r, _ := m.Complete(context.Background(), narration("x")); r.Text != "slow" || time.Since(start) < time.Millisecond {
		t.Fatal(r.Text)
	}
	_, err = m.Complete(context.Background(), narration("x"))
	var model *ports.ModelError
	if !errors.As(err, &model) || model.Status != 401 {
		t.Fatal(err)
	}
	if _, err := mock.FromFile(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Fatal("a missing script is an error")
	}
}

func TestObservingACallMeansItsReplyIsAlreadyConsumed(t *testing.T) {
	t.Parallel()
	const rounds = 200
	for range rounds {
		m := mock.New()
		ctx1, cancel1 := context.WithCancel(context.Background())
		done1 := make(chan ports.ModelReply, 1)
		go func() {
			r, _ := m.Complete(ctx1, narration("first"))
			done1 <- r
		}()
		<-m.Started()
		// Queue after Started fires: the first call already popped from the empty queue.
		m.Queue("narration", mock.Reply{Text: "second"})
		cancel1()
		r1 := <-done1
		if r1.Text != "[MockNarration] first" {
			t.Fatalf("first call stole later reply: got %q", r1.Text)
		}
		r2, err := m.Complete(context.Background(), narration("second"))
		if err != nil || r2.Text != "second" {
			t.Fatalf("second call = (%q, %v), want (\"second\", nil)", r2.Text, err)
		}
	}
	for range rounds {
		m := mock.New()
		gate := make(chan struct{})
		m.Queue("narration", mock.Reply{Text: "held", Gate: gate})
		ctx1, cancel1 := context.WithCancel(context.Background())
		done1 := make(chan struct{}, 1)
		go func() {
			_, _ = m.Complete(ctx1, narration("first"))
			done1 <- struct{}{}
		}()
		for len(m.Requests()) == 0 {
			runtime.Gosched()
		}
		// Queue after Requests observes call 1: the held reply is already consumed.
		m.Queue("narration", mock.Reply{Text: "next"})
		cancel1()
		close(gate)
		r2, err := m.Complete(context.Background(), narration("second"))
		<-done1
		if err != nil || r2.Text != "next" {
			t.Fatalf("second call = (%q, %v), want (\"next\", nil)", r2.Text, err)
		}
	}
}

func callAsync(ctx context.Context, m *mock.Model) <-chan string {
	done := make(chan string, 1)
	go func() {
		r, err := m.Complete(ctx, narration("x"))
		if err != nil {
			done <- err.Error()
			return
		}
		done <- r.Text
	}()
	return done
}

func TestAHeldReplyOfAScriptWaitsForItsRelease(t *testing.T) {
	path := filepath.Join(t.TempDir(), "script.json")
	script := `{"narration":[{"text":"first","hold":true},{"text":"second","hold":true}]}`
	if err := os.WriteFile(path, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	synctest.Test(t, func(t *testing.T) {
		m, err := mock.FromFile(path)
		if err != nil {
			t.Fatal(err)
		}
		first := callAsync(context.Background(), m)
		synctest.Wait()
		second := callAsync(context.Background(), m)
		synctest.Wait()
		if len(first) != 0 || len(second) != 0 {
			t.Fatal("a held call answered before its release")
		}
		if err := m.Release(context.Background(), "narration"); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		if len(first) != 1 || len(second) != 0 {
			t.Fatal("a release lets the oldest held call answer, and no other")
		}
		if err := m.Release(context.Background(), "narration"); err != nil {
			t.Fatal(err)
		}
		if got := []string{<-first, <-second}; got[0] != "first" || got[1] != "second" {
			t.Fatal(got)
		}
	})
}

func TestAReleaseThatComesBeforeItsCallWaitsForIt(t *testing.T) {
	t.Parallel()
	m := mock.New().Queue("narration", mock.Reply{Text: "held", Hold: true})
	released := make(chan error, 1)
	go func() { released <- m.Release(context.Background(), "narration") }()
	got := <-callAsync(context.Background(), m)
	if err := <-released; err != nil || got != "held" {
		t.Fatalf("(%q, %v)", got, err)
	}
}

func TestAReleaseFailsWhenNoCallOfItsKindIsHeld(t *testing.T) {
	t.Parallel()
	m := mock.New().Queue("narration", mock.Reply{Text: "held", Hold: true})
	ctx, cancel := context.WithCancel(context.Background())
	done := callAsync(ctx, m)
	<-m.Started()

	ended, end := context.WithCancel(context.Background())
	end()
	if err := m.Release(ended, "quantifier"); err == nil || !strings.Contains(err.Error(), "no held quantifier call") {
		t.Fatalf("a release of another kind: %v", err)
	}
	cancel()
	// The stopped call is not released in place of a call that still waits.
	if err := m.Release(ended, "narration"); !errors.Is(err, context.Canceled) {
		t.Fatalf("a release of a stopped call: %v", err)
	}
	if got := <-done; got != context.Canceled.Error() {
		t.Fatal(got)
	}
}
