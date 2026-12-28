// Package jobspec is the fixed interface of the Job and the busy state. Callers depend on it, and
// only wiring names the package that implements it.
//
// A design is a package with `func New(Deps) Engine` (see Constructor). It meets the
// requirements R1 to R43 of the spec of the Job, the busy state and the failure line
// (models/d1/spec.md). This package holds interfaces, plain data, constants and nothing
// else: the only methods are the two Error methods of ReadError and CallError.
//
// # What a design decides
//
// How a Job runs, what holds a Game, how Send frees early, how a stopped Job is told from a
// live one, and how the revision moves (R41 to R43). Everything that this package fixes is on
// the outside: what a person can ask (Engine), what the engine may use (Store, Model, Clock) and
// what it reports so that a model checker can follow it (Observer, in observer.go).
//
// # The ports
//
// Store keeps the Games. One Update is one atomic commit of one Game: a design makes one Update
// for the change of Game state that one model action makes, so the writes that the spec says
// happen in one step stand together (R5). Model makes one call for each Role. Clock gives the
// time. Observer reports each model action for trace validation.
//
// # Words
//
// A Game, a Message, an Action, a Swipe, a Draft, a Job, a Step, a run, the busy state, the dock,
// the pending row and the failure line mean what the spec says. A "run" is an Autoplay run.
//
// # Concurrency
//
// Every method of Engine is safe for concurrent use. A Store and a Model are safe for concurrent
// use too. A request returns when it is accepted or refused: the work of an accepted Job goes on
// in the background. A Job uses its own context, not the context of the request (the request
// ends with its answer, R2, R30).
package jobspec
