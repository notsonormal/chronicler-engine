package jobsuite

import (
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
)

func gameScenarios() []scenario {
	var out []scenario
	for _, row := range []struct {
		name string
		role jobspec.Role
		opts []Option
	}{
		{"narrator", jobspec.RoleNarrator, nil},
		{"quantifier", jobspec.RoleQuantifier, nil},
		{"options", jobspec.RoleOptions, []Option{toggleOn}},
	} {
		for _, late := range []bool{false, true} {
			mode := "cancelled"
			if late {
				mode = "late"
			}
			out = append(out, scenario{Name: "reset_during_the_" + row.name + "_call_" + mode, Covers: "R21a, R29, R30", Opts: row.opts, Run: func(c *check) {
				c.Model.Next(row.role, Plan{Hold: true, IgnoreCancel: late})
				c.Accepted("Action", c.Typed("go"))
				c.Settle()
				held := c.Held(row.role)
				old := c.A()
				c.Accepted("Reset", c.Reset())
				c.Settle()
				now, ok, _ := c.JobStore().Initial(c.T.Context())
				if !ok || now == old {
					c.T.Fatalf("a reset must make a new Game: active %q (was %q)", now, old)
				}
				if exists, err := c.JobStore().Exists(c.T.Context(), old); err != nil || exists {
					c.T.Errorf("the old Game is still stored (exists=%v, err=%v)", exists, err)
				}
				c.Kinds(now, "Narr")
				c.Idle(now)
				fresh := c.StateDigest()
				rev := c.Revision()
				if late {
					held.Default()
					c.Settle()
				}
				c.Same("the late answer", fresh)
				c.RevisionIs("the late answer", rev)
				c.Idle(now)
				c.Offered(now)
				c.DockFailure(now, false)
				if c.Analysed(now, 0) || c.Room(now, 0) != "yard" {
					c.T.Errorf("a late answer moved the player of the new Game (analysed=%v room=%q)", c.Analysed(now, 0), c.Room(now, 0))
				}
				c.Load()
				c.SendTyped("next")
				c.Kinds(now, "Narr Input Narr")
			}})
		}
	}
	return append(out, gameOther()...)
}

func gameOther() []scenario {
	return []scenario{
		{Name: "delete_of_a_game_that_a_job_holds", Covers: "R26, R30", Run: func(c *check) {
			a, b := c.A(), c.B()
			c.Accepted("switch", c.SwitchGame(b))
			c.Load()
			c.Model.Next(jobspec.RoleNarrator, Plan{Hold: true, IgnoreCancel: true})
			c.Accepted("Action on B", c.Typed("go"))
			c.Settle()
			held := c.Held(jobspec.RoleNarrator)
			c.Accepted("switch", c.SwitchGame(a))
			c.Load()
			c.Accepted("delete B", c.RemoveGame(b))
			held.Default()
			c.Settle()
			if exists, err := c.JobStore().Exists(c.T.Context(), b); err != nil || exists {
				c.T.Errorf("Game B is stored again after the Job ended (exists=%v, err=%v)", exists, err)
			}
			c.Idle(a)
			ctx := c.T.Context()
			r := c.Eng.RemoveGame(ctx, jobspec.GameRef{Kind: jobspec.NamesGame, Game: a}, a)
			c.Refused("delete of the active Game", r, 400, jobspec.ReasonInvalid, jobspec.DeleteActiveLead+"First"+jobspec.DeleteActiveTail)
			if exists, err := c.JobStore().Exists(ctx, a); err != nil || !exists {
				c.T.Errorf("the active Game was deleted (exists=%v, err=%v)", exists, err)
			}
		}},
		{Name: "a_job_of_another_game_goes_on_and_writes_only_to_its_game", Covers: "R30", Run: func(c *check) {
			a, b := c.A(), c.B()
			c.HoldNext(jobspec.RoleNarrator)
			c.Accepted("Action", c.Typed("go"))
			c.Settle()
			c.Accepted("switch", c.SwitchGame(b))
			c.Thinking(a, jobspec.StepWrite, jobspec.LabelNarration)
			c.Idle(b)
			c.Held(jobspec.RoleNarrator).Default()
			c.Settle()
			c.Kinds(a, "Narr Input Narr")
			c.Kinds(b, "Narr")
			c.Idle(a)
		}},
		{Name: "create_makes_the_new_game_active_even_when_busy", Covers: "R26, R30", Untraced: true, Run: func(c *check) {
			a := c.A()
			c.HoldNext(jobspec.RoleNarrator)
			c.Accepted("Action", c.Typed("go"))
			c.Settle()
			create := func() (jobspec.GameID, error) {
				id, err := c.CreateGame(c.T.Context(), "New Game", false)
				if err != nil {
					return 0, err
				}
				return id, c.JobStore().SetInitial(c.T.Context(), id)
			}
			if _, err := c.Eng.HoldGameCreate(create); err != nil {
				c.T.Fatalf("create: %v", err)
			}
			now, ok, _ := c.JobStore().Initial(c.T.Context())
			exists, existsErr := c.JobStore().Exists(c.T.Context(), now)
			if !ok || now == a || existsErr != nil || !exists {
				c.T.Errorf("Initial Game after a create: %d %v (exists=%v, err=%v)", now, ok, exists, existsErr)
			}
			c.Thinking(a, jobspec.StepWrite, jobspec.LabelNarration)
		}},
		{Name: "game_settings_save", Covers: "R25, R26, G34", Run: func(c *check) {
			g := c.A()
			c.Accepted("save", c.Save("Renamed", true))
			if rec, err := c.Mem.Game(c.T.Context(), g); err != nil || rec.DisplayName != "Renamed" || !rec.Settings.OptionsAlwaysOn {
				c.T.Errorf("stored settings: %+v (err=%v)", rec, err)
			}
			c.SendTyped("go")
			c.Calls(jobspec.RoleOptions, 1)
			c.Refused("empty Display name", c.Save("", false), 400, jobspec.ReasonInvalid)
			c.HoldNext(jobspec.RoleNarrator)
			c.Accepted("Action", c.Typed("again"))
			c.Settle()
			c.Busy("empty Display name while Send is held (R25 before R26, G34)", c.Save("", false), jobspec.WordsSaveSettings)
			c.Busy("save while Send is held", c.Save("x", false), jobspec.WordsSaveSettings)
		}},
		{Name: "game_settings_save_of_another_game", Covers: "R26", Run: func(c *check) {
			a := c.A()
			c.HoldNext(jobspec.RoleNarrator)
			c.Accepted("Action", c.Typed("go"))
			c.Settle()
			c.Accepted("switch from another page", c.SwitchGame(c.B()))
			c.Busy("save of the Game whose Job holds Send", c.Save("Renamed", true), jobspec.WordsSaveSettings)
			c.Held(jobspec.RoleNarrator).Default()
			c.Settle()
			c.Accepted("save of a Game that is not active", c.Save("Renamed", true))
			rec, err := c.Mem.Game(c.T.Context(), a)
			if err != nil || rec.DisplayName != "Renamed" || !rec.Settings.OptionsAlwaysOn {
				c.T.Errorf("stored settings: %+v (err=%v)", rec, err)
			}
			c.Refused("save of a Game that is gone", c.Eng.SaveGameSettings(c.T.Context(), 999, "Renamed", rec.Settings), 400, jobspec.ReasonInvalid)
		}},
		{Name: "edit_and_room_change_when_idle", Covers: "R25, R26", Run: func(c *check) {
			g := c.A()
			c.SendTyped("go")
			c.Accepted("Edit", c.Edit(c.Last(), "A new text."))
			if got := c.Text(g, 2); got != "A new text." {
				c.T.Errorf("text after an edit: %q", got)
			}
			c.Accepted("ChangeRoom", c.ChangeRoom("yard"))
			if got := c.Room(g, 2); got != "yard" {
				c.T.Errorf("room after a change: %q", got)
			}
			c.Idle(g)
		}},
		{Name: "the_opening_narration_is_never_deleted", Covers: "R5a", Run: func(c *check) {
			g := c.A()
			before := c.StateDigest()
			c.Refused("delete", c.Delete(), 400, jobspec.ReasonInvalid)
			c.Same("delete of the opening", before)
			c.Kinds(g, "Narr")
		}},
	}
}
