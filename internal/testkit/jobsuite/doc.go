// Package jobsuite tests the Job engine and the busy state. `Run` and `Rapid` take only a
// `Constructor`, so the same scenarios and random sequences test any `Engine` implementation.
//
// Each scenario drives one `Engine` inside a `testing/synctest` bubble over `jobsteps` and
// `memstore`: its `jobspec.Store` is wrapped only to inject store failures and pause points,
// and its `StoryMemory` is used directly. Test doubles supply the `Model`, the `Clock`, and
// the page Action box. The suite records each step reported to the `Observer` and checks the
// logs with TLC against `models/d1/Trace.tla` at the end of `Run` and `Rapid`: a refused log
// fails the test. A scenario whose setup or fault leaves the TLA+ model is marked untraced, and
// TLC skips its log.
//
// Because the suite writes through `jobsteps` and `memstore`, a green run exercises the Game
// rules alongside the busy-state checks and TLA+ trace checks.
package jobsuite
