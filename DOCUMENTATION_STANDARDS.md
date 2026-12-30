# Documentation Standards

Write docs in Simplified Technical English: short sentences, active voice, and one idea per sentence.

## Where a fact lives

Put each fact in one layer: the first row that matches.

| A fact that is… | Lives in |
| --- | --- |
| The order of steps between concurrent parts that a model in `models/` covers | `models/*/spec.md`, with its generated diagrams in `docs/diagrams/` |
| An invariant: an always-true relation between named parts, such as what owns what, what makes what current, or which part is a singleton | `docs/reference/` |
| Any other behaviour that a client observes: an event rule ("when X, then Y"), a response, or a property of the page | `docs/specs/` |
| Why the system is that way, and the tradeoff | `docs/explanation/` |
| What one package owns, or the reason for one value or line | A package comment, or a comment beside the code |
| Everything finer: a rule inside one part, edge cases, values, copy text, markup, and implementation steps | Code and tests |

A scenario can pin one consequence of an invariant. The invariant itself still lives in `docs/reference/`.
A doc on another subject may restate a fact in one sentence when its reader needs it.

## Invariance test and direction of edits

Test every `docs/reference/` sentence: it must stay true through the next fix, field rename, constant change, restyle, or copy edit in its area.
Reference states the fact. Explanation gives only the reason and the tradeoff: the design chose X over Y because Z.

Edit a doc in `docs/reference/` or `docs/explanation/` when a change adds, removes, renames, or alters a part, an invariant, or a reason that the doc states.
A doc that needs an edit for most changes in its area copies the code. Rewrite it.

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
