# Architecture

Four principles shape the code of Chronicler Engine. Use them to judge where the code is heading.

**When the code and a principle disagree, suspect the code.** Report the disagreement and leave this file as it is. A principle changes only when the owner of the project says so, before the code changes, in a commit that changes nothing else.

The principles are in order of risk. No automated check covers the first two in full, so they depend on the reader most.

## 1. Single writer

The Job engine is the only writer of a saved Game. The player and the model propose a change. The engine checks each change and saves it, one at a time.

Two writers can undo each other's work, and the player loses part of the story.

Signs of drift:

- A handler or a service saves part of a Game by itself.
- An answer from a model changes the state of a Game, and no code of the engine checked it.
- The tests run one version of a change, and the product runs another.

## 2. Single source of truth

Each fact and each rule has one home, and everything else asks that home. Saved state is read from storage. A rule lives in the core, and the stores, the handlers and the browser take its answer.

A rule that is written twice can hold the same fault twice, and then every test passes.

Signs of drift:

- A copy of saved state that some code must keep in step.
- The same rule in each store, in two handlers, or in Go and in JavaScript.
- A new input that must be added in two places to work.

## 3. Deep modules

Each module hides a lot of work behind a small interface. A new feature goes into the module that owns its idea, or gets a module of its own.

A reader can then change one idea in one place, without reading the rest.

Signs of drift:

- A module that mostly passes calls on.
- One file that every new feature makes longer.
- A small feature that needs an edit in many modules.

## 4. Hexagonal architecture

`internal/domain` and `internal/application` are the core. HTTP is a driving adapter: it calls the application. Storage, model providers and the text check are driven adapters: the application calls them through its ports.

The core can then be tested in memory, and an adapter can be replaced alone.

`internal/guardrails` enforces the import rules. Signs of drift that imports do not show:

- A type of the core that has the shape of a form, a table or a provider's answer.
- A rule of the game that lives in an adapter.
- A guardrail that was loosened so that a change could pass.

## Where the detail lives

The package comment says what a package owns: `go doc ./internal/<path>`. [README.md](README.md) lists the documents by topic.
