package jobs

import (
	"context"
	"errors"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/observe"
)

func (e *Engine) Stop(ctx context.Context, ref jobspec.GameRef) jobspec.Reply {
	const r = jobspec.RequestStop
	e.mu.Lock()
	defer e.mu.Unlock()
	g, rep := e.begin(ctx, ref, r)
	if rep != nil {
		return *rep
	}
	dock, derr := e.store.Dock(ctx, g.id)
	if derr != nil {
		return e.stopFails(g, dockUnread)
	}
	err := e.store.Update(ctx, g.id, func(tx jobspec.Tx) error {
		if err := tx.SetFailure(ctx, g.id, nil); err != nil {
			return err
		}
		// R19: the dock shows the previous set again, with no Options failure.
		return tx.SetDock(ctx, g.id, jobspec.Dock{Offered: dock.Offered})
	})
	if err != nil {
		return e.stopFails(g, notSavedLine)
	}
	wasBusy := g.busy()
	e.kill(g, "stop")
	e.report(jobspec.ActStop, gameF(g))
	if wasBusy {
		e.reportGameLife(observe.ActStop, observe.Fields{observe.FieldGame: g.id.String()})
	}
	return e.answer()
}

func (e *Engine) Reset(ctx context.Context, ref jobspec.GameRef) (jobspec.Reply, jobspec.GameID) {
	const r = jobspec.RequestReset
	e.mu.Lock()
	defer e.mu.Unlock()
	g, rep := e.begin(ctx, ref, r)
	if rep != nil {
		return *rep, 0
	}
	into, err := e.store.Reset(ctx, g.id)
	if err != nil {
		if errors.Is(err, jobspec.ErrNotFound) {
			return e.invalid(r, "Game not found"), 0
		}
		return e.notSaved(r, err), 0
	}
	e.kill(g, "reset")
	g.gone = true
	e.forget(g)
	intoState := e.state(into)
	g.resetInto = intoState
	e.report(jobspec.ActResetGame, observe.Fields{jobspec.FieldGame: g.id.String(), jobspec.FieldInto: into.String()})
	e.reportGameLife(observe.ActReset, observe.Fields{observe.FieldGame: g.id.String(), observe.FieldInto: into.String()})
	return e.answer(), into
}

// SwitchGame sets the stored initial Game pointer to an existing Game. Running Jobs go on (R23c, R30).
func (e *Engine) SwitchGame(ctx context.Context, game jobspec.GameID) jobspec.Reply {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.store.SetActive(ctx, game); err != nil {
		if errors.Is(err, jobspec.ErrNotFound) {
			return e.refuse(400, jobspec.ReasonInvalid, "The Game was not switched: Game not found")
		}
		return e.refuse(500, jobspec.ReasonFailed, "The Game was not switched.", errText(err))
	}
	e.bump()
	e.report(jobspec.ActSwitchGame, observe.Fields{jobspec.FieldGame: game.String()})
	e.reportGameLife(observe.ActSwitch, observe.Fields{observe.FieldGame: game.String()})
	return e.answer()
}

// RemoveGame deletes a stored Game unless it is open in requester; its Jobs and run end (R26, R30).
func (e *Engine) RemoveGame(ctx context.Context, requester jobspec.GameRef, game jobspec.GameID) jobspec.Reply {
	e.mu.Lock()
	defer e.mu.Unlock()
	if requester.Kind == jobspec.NamesGame && requester.Game == game {
		name := game.String()
		if s, err := e.store.Settings(ctx, game); err == nil && s.Name != "" {
			name = s.Name
		}
		e.reportGameLife(observe.ActDeleteActiveRefused, observe.Fields{observe.FieldGame: game.String()})
		return e.refuse(400, jobspec.ReasonInvalid, jobspec.DeleteActiveLead+name+jobspec.DeleteActiveTail)
	}
	if err := e.store.Delete(ctx, game); err != nil {
		if errors.Is(err, jobspec.ErrNotFound) {
			e.reportGameLife(observe.ActDeleteUnknown, observe.Fields{observe.FieldGame: game.String()})
			return e.answer()
		}
		return e.refuse(500, jobspec.ReasonFailed, "The Game was not deleted.", errText(err))
	}
	if g, had := e.games[game]; had {
		e.kill(g, "delete")
		g.gone = true
		e.forget(g)
	}
	e.report(jobspec.ActRemoveGame, observe.Fields{jobspec.FieldGame: game.String()})
	e.reportGameLife(observe.ActDelete, observe.Fields{observe.FieldGame: game.String()})
	return e.answer()
}

// Runs fn under e.mu and emits Create while holding e.mu, serializing creation with every other
// request (reset.md I.1).
func (e *Engine) HoldGameCreate(fn func() (jobspec.GameID, error)) (jobspec.GameID, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	id, err := fn()
	if err != nil {
		return 0, err
	}
	e.reportGameLife(observe.ActCreate, observe.Fields{observe.FieldGame: id.String()})
	return id, nil
}

// HoldGameExport runs fn under e.mu when id is not busy; if a Job or Autoplay run holds id, it
// returns busy=true without invoking fn.
func (e *Engine) HoldGameExport(id jobspec.GameID, fn func() error) (busy bool, err error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if g := e.games[id]; g != nil && g.busy() {
		return true, nil
	}
	return false, fn()
}
