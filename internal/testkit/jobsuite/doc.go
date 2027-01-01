// Package jobsuite tests the Job engine and the busy state. `Run` and `Rapid` take a
// `Constructor` and a TLC gate function, so the same scenarios and random sequences test any
// `Engine` implementation.
//
// Both scenarios and random sequences drive one `Engine` inside a `testing/synctest` bubble
// over `jobsteps` and `memstore`, so a green run also runs the Game rules. The harness uses
// `jobsteps`'s `StoryMemory` directly. It wraps `jobsteps`'s `jobspec.Store` only to inject
// store failures and park calls on a hang timeout. Test doubles supply the `Model`, the
// `Clock`, and the page Action box. The suite records each step reported to the `Observer` and
// checks the logs with TLC against `models/d1/Trace.tla` at the end of `Run` and `Rapid`. A
// refused log fails the test. A scenario whose setup or fault leaves the TLA+ model is marked
// untraced, and TLC skips its log.
package jobsuite
