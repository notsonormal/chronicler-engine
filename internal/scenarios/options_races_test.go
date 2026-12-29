package scenarios_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

// [docs/specs/options.md] SCENARIO: 25
func TestActionAcceptedDuringOptionsDropsLateOptionsBehindNewerNarration(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(alwaysOnSeed))
	firstOptGate := make(chan struct{})
	a.Model.Queue("narration", mock.Reply{Text: "First."}, mock.Reply{Text: "Second."})
	a.Model.Queue("options",
		mock.Reply{Gate: firstOptGate, Text: setA},
		mock.Reply{Text: setB},
	)

	a.Act("look")
	waitOptionsCalls(a, 1)

	if rec := a.Post("/action", harness.Command("listen")); rec.Code != 200 {
		t.Fatalf("second POST /action = %d %s", rec.Code, rec.Body)
	}
	a.WaitFor(func() bool {
		d := currentDock(t, a)
		return len(d.Offered) > 0 && d.Offered[0] == "Open the gate"
	})

	close(firstOptGate)
	a.Done()

	d := currentDock(t, a)
	if !slices.Equal(d.Offered, setBItems) || d.Failure != nil {
		t.Fatalf("dock = %+v, want %v with no failure", d, setBItems)
	}
}

// [docs/specs/options.md] SCENARIO: 26
func TestLateOptionsFailureBehindNewerNarrationLeavesNewerDockUntouched(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(alwaysOnSeed))
	firstOptGate := make(chan struct{})
	a.Model.Queue("narration", mock.Reply{Text: "First."}, mock.Reply{Text: "Second."})
	a.Model.Queue("options",
		mock.Reply{Gate: firstOptGate, Text: "unparseable"},
		mock.Reply{Text: setB},
		mock.Reply{Text: "still unparseable"},
	)

	a.Act("look")
	waitOptionsCalls(a, 1)

	if rec := a.Post("/action", harness.Command("listen")); rec.Code != 200 {
		t.Fatalf("second POST /action = %d %s", rec.Code, rec.Body)
	}
	a.WaitFor(func() bool {
		d := currentDock(t, a)
		return len(d.Offered) > 0 && d.Offered[0] == "Open the gate"
	})

	close(firstOptGate)
	a.Done()

	d := currentDock(t, a)
	if d.Failure != nil || !slices.Equal(d.Offered, setBItems) {
		t.Fatalf("dock = %+v, want %v with no failure", d, setBItems)
	}
}

// [docs/specs/options.md] SCENARIO: 33
func TestLateOptionsShowUntilNewerNarrationSavesAndNewerSetDropsThem(t *testing.T) {
	t.Parallel()
	t.Run("late set A shows until newer Narration saves, then set B replaces it", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t, harness.WithSeed(alwaysOnSeed))
		firstOptGate := make(chan struct{})
		secondNarrGate := make(chan struct{})
		secondOptGate := make(chan struct{})
		a.Model.Queue("narration",
			mock.Reply{Text: "First."},
			mock.Reply{Gate: secondNarrGate, Text: "Second."},
		)
		a.Model.Queue("options",
			mock.Reply{Gate: firstOptGate, Text: setA},
			mock.Reply{Gate: secondOptGate, Text: setB},
		)

		a.Act("look")
		waitOptionsCalls(a, 1)
		if rec := a.Post("/action", harness.Command("listen")); rec.Code != 200 {
			t.Fatalf("second POST /action = %d %s", rec.Code, rec.Body)
		}
		waitNarrationCalls(a, 2)

		close(firstOptGate)
		a.WaitFor(func() bool {
			d := currentDock(t, a)
			return len(d.Offered) > 0 && d.Offered[0] == "Search the desk"
		})
		if dock := a.Screen("options-dock"); strings.Contains(dock, "options-strip") {
			t.Fatalf("dock rendered late set A while second Job held Send: %s", dock)
		}

		close(secondNarrGate)
		waitOptionsCalls(a, 2)
		if dock := a.Screen("options-dock"); strings.Contains(dock, "options-strip") {
			t.Fatalf("dock kept late set A after second Narration saved: %s", dock)
		}

		close(secondOptGate)
		a.Done()
		if d := currentDock(t, a); !slices.Equal(d.Offered, setBItems) {
			t.Fatalf("dock = %v, want %v", d.Offered, setBItems)
		}
		if dock := a.Screen("options-dock"); !strings.Contains(dock, "Open the gate") {
			t.Fatalf("dock after second Options = %s, want set B", dock)
		}
	})

	for _, lateFail := range []bool{false, true} {
		name := "late answer behind /options"
		if lateFail {
			name = "late failure behind /options"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := harness.New(t, harness.WithSeed(alwaysOnSeed))
			firstOptGate := make(chan struct{})
			a.Model.Queue("narration", mock.Reply{Text: "First."})
			if lateFail {
				a.Model.Queue("options",
					mock.Reply{Gate: firstOptGate, Text: "unparseable"},
					mock.Reply{Text: setC},
					mock.Reply{Text: "still unparseable"},
				)
			} else {
				a.Model.Queue("options",
					mock.Reply{Gate: firstOptGate, Text: setA},
					mock.Reply{Text: setC},
				)
			}

			a.Act("look")
			waitOptionsCalls(a, 1)
			if rec := a.Post("/action", harness.Command("/options")); rec.Code != 200 {
				t.Fatalf("/options = %d %s", rec.Code, rec.Body)
			}
			a.WaitFor(func() bool {
				d := currentDock(t, a)
				return len(d.Offered) > 0 && d.Offered[0] == "Set C One"
			})

			close(firstOptGate)
			a.Done()
			d := currentDock(t, a)
			if !slices.Equal(d.Offered, setCItems) || d.Failure != nil {
				t.Fatalf("dock = %+v, want %v with no failure", d, setCItems)
			}
		})
	}
}

// [docs/specs/options.md] SCENARIO: 32
func TestSaveAfterSendFreesKeepsStartedJobSettingsAndToggle(t *testing.T) {
	t.Parallel()
	t.Run("always-on Job keeps starting toggle and Author's Note", func(t *testing.T) {
		t.Parallel()
		r := newDashRig(t, alwaysOnSeed)
		ctx := context.Background()
		err := r.store.Update(ctx, r.game, func(tx ports.GameTx) error {
			g, err := tx.Game()
			if err != nil {
				return err
			}
			g.Settings.AuthorsNote = "Keep the room cold."
			return tx.UpdateGameSettings(g.DisplayName, g.Settings)
		})
		if err != nil {
			t.Fatal(err)
		}
		g, err := r.store.Game(ctx, r.game)
		if err != nil {
			t.Fatal(err)
		}

		// Pause inside Options before m.base.Options reads live stored Game settings,
		// so the test fails if Options uses live g.Settings instead of call.Settings.
		optHold := r.model.hold(jobspec.RoleOptions)
		t.Cleanup(optHold.closeRelease)
		r.mock.Queue("options", mock.Reply{Text: setA})

		r.act("look")
		<-optHold.started

		form := settingsFormValues(g)
		form.Del("options_always_on")
		form.Set("authors_note", "Make the room warm.")
		if rec := r.post("/games/"+r.game.String()+"/settings", form); rec.Code != 200 {
			t.Fatalf("POST settings after Send freed = %d %s", rec.Code, rec.Body)
		}
		updated, err := r.store.Game(ctx, r.game)
		if err != nil {
			t.Fatal(err)
		}
		if updated.Settings.AuthorsNote != "Make the room warm." || updated.Settings.OptionsAlwaysOn {
			t.Fatalf("stored settings did not update before Options ran: %+v", updated.Settings)
		}

		optHold.closeRelease()
		r.obs.waitIdle(ctx, r.engine, r.jid)

		var optPrompts []string
		for _, req := range r.mock.Requests() {
			if mock.KindOf(req) != "options" {
				continue
			}
			var parts []string
			for _, m := range req.Messages {
				parts = append(parts, m.Text)
			}
			optPrompts = append(optPrompts, strings.Join(parts, "\n"))
		}
		if len(optPrompts) != 1 || !strings.Contains(optPrompts[0], "Keep the room cold.") || strings.Contains(optPrompts[0], "Make the room warm.") {
			t.Fatalf("options prompts = %v", optPrompts)
		}
		if dock := r.screen("options-dock"); !strings.Contains(dock, "Search the desk") {
			t.Errorf("dock = %s", dock)
		}

		r.act("listen")
		r.obs.waitIdle(ctx, r.engine, r.jid)
		optCount := 0
		for _, req := range r.mock.Requests() {
			if mock.KindOf(req) == "options" {
				optCount++
			}
		}
		if optCount != 1 {
			t.Errorf("options calls after toggle off = %d, want 1", optCount)
		}
		if dock := r.screen("options-dock"); strings.Contains(dock, "options-strip") {
			t.Errorf("dock after toggle off = %s", dock)
		}
	})

	t.Run("toggle-off Job ignores enabling toggle before write-ahead", func(t *testing.T) {
		t.Parallel()
		r := newDashRig(t)
		ctx := context.Background()
		g, err := r.store.Game(ctx, r.game)
		if err != nil {
			t.Fatal(err)
		}
		r.memory.waDue = true
		qHold := r.model.hold(jobspec.RoleQuantifier)
		memHold := r.model.hold(jobspec.RoleStoryMemory)
		t.Cleanup(func() {
			qHold.closeRelease()
			memHold.closeRelease()
		})

		r.act("look")
		<-qHold.started
		qHold.closeRelease()
		<-memHold.started

		form := settingsFormValues(g)
		form.Set("options_always_on", "true")
		if rec := r.post("/games/"+r.game.String()+"/settings", form); rec.Code != 200 {
			t.Fatalf("POST settings = %d %s", rec.Code, rec.Body)
		}

		memHold.closeRelease()
		r.obs.waitIdle(ctx, r.engine, r.jid)

		for _, req := range r.mock.Requests() {
			if mock.KindOf(req) == "options" {
				t.Fatalf("unexpected options call on Job started with toggle off: %+v", req)
			}
		}
	})
}
