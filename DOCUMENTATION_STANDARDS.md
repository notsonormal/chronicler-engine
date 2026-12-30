# Documentation Standards

Write docs in Simplified Technical English: short sentences, active voice, and one idea per sentence.

## The default is no doc

The code is the documentation. The code, its tests, and the specs are the complete record. A fact that a reader can find in one place there needs no doc. Most changes need no edit in `docs/reference/` or `docs/explanation/`.

For anything beyond a spec scenario, try these in order:

1. Make the code say it, with a better name, a type, or a test.
2. Put a reason that belongs to one place in a comment at that place.
3. Write a doc only for the bigger picture: an invariant or the reason behind a design that a reader cannot see in any one place in the code.

Keep these out of `docs/reference/` and `docs/explanation/`:

- a list of modules, types, fields, functions, routes, or settings
- a walk through how the code works
- a section for each component, control, or step of a flow
- a summary of a spec, a test, or another doc
- the history of a change

When you edit or review one of these docs, cut first. Delete each sentence that a reader can find in one place in the code, the tests, or the specs, even when it is accurate. Delete a doc that has nothing left.

## Where a fact lives

Put each fact that needs a home in one layer: the first row that matches.

| A fact that is… | Lives in |
| --- | --- |
| The order of steps between concurrent parts that a model in `models/` covers | `models/*/spec.md`, with its generated diagrams in `docs/diagrams/` |
| An invariant that no one place in the code shows: an always-true relation between named parts, such as what owns what, what makes what current, or which part is a singleton | `docs/reference/` |
| Any other behaviour that a client observes: an event rule ("when X, then Y"), a response, or a state of the page | `docs/specs/` |
| What one package owns, or the reason for one value or line | A package comment, or a comment beside the code |
| Why the system is that way, and the tradeoff | `docs/explanation/` |
| Everything finer: a rule inside one part, edge cases, values, copy text, markup, and implementation steps | Code and tests |

A scenario or a test can pin one consequence of an invariant or of a model's order. The invariant or the order still lives in its own layer.
A doc on another subject may restate a fact in one sentence when its reader needs it.

## Invariance test and direction of edits

Test every `docs/reference/` sentence: it must stay true through the next fix, field rename, constant change, restyle, or copy edit in its area.
Reference states the fact. Explanation gives only the reason and the tradeoff: the design chose X over Y because Z.

When a change makes a sentence in `docs/reference/` or `docs/explanation/` false, delete the sentence. Rewrite it only if it still earns its place under "The default is no doc".
A doc that needs an edit for most changes in its area copies the code. Cut the part that copies.

## Seam names and mechanics leaks

In `docs/reference/` and `docs/explanation/`, keep a name when a reader would grep for it to find the contract: a port, an exported type or function that carries the contract, a route, a prompt block, or a lock in a stated lock order. Examples are `ports.Store`, `GameBound`, and `<StoryMemory>`.
Drop a name that only labels mechanics: a struct field, a constant, a DOM id, a JS variable, a hand-kept count, or an internal helper.

## Positive statements and document references

In `docs/reference/` and `docs/explanation/`, state what a thing is and what it does.
Turn a negative constraint into the positive rule behind it, and keep its full force: "the model cannot change the Game" becomes "only the engine changes the Game".

Put links to other docs in `## Document References` at the bottom.
List only the paired Reference or Explanation doc of the same subject, and any doc that the body hands a point to. The specs stay unlinked.

## Spec contract

`docs/specs/*.md` holds only Gherkin scenarios that a client observes, in `CONTEXT.md` vocabulary.
A spec file holds a title, an optional `Endpoints:` list (`Endpoint: browser DOM.` in a `browser_*` spec), an optional one-line `See also:` link to `docs/reference/`, headings, `gherkin` blocks, and their `Examples:` tables.

State a rule that many routes or screens share once, in the spec that owns it:

- `screen.md`: shared HTTP responses, such as the busy, gone, and stale `409`, the cross-site `403`, and the `400` when no Game exists.
- `browser_screen.md`: shared behaviour of the page.
- `browser_dashboard.md`: how the page reports a client error.
