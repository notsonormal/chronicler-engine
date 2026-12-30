// Package jobspec is the fixed interface of the Job and the busy state. Callers depend on it, and
// only wiring names the package that implements it.
//
// A design is a package with `func New(Deps) Engine`. It meets the requirements R1 to R43 of
// the spec of the Job, the busy state and the failure line (models/d1/spec.md). This package holds
// interfaces, plain data and constants; keep logic out of it.
//
// # What a design decides
//
// How a Job runs, what holds a Game, how Send frees early, how a stopped Job is told from a
// live one, and how the revision moves (R41 to R43).
//
// # The ports
//
// One Update is one atomic commit of one Game: a design makes one Update for the change of Game
// state that one model action makes, so the writes that the spec says happen in one step stand
// together (R5).
//
// # Concurrency
//
// Every method of Engine is safe for concurrent use. A Store and a Model are safe for concurrent
// use too. A request returns when it is accepted or refused: the work of an accepted Job goes on
// in the background. A Job uses its own context, not the context of the request (the request
// ends with its answer, R2, R30).
package jobspec
