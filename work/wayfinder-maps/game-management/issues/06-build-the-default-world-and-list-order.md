# Build the default World and the list order

Type: task
Status: resolved
Blocked by: —

## Question

Build it: the World and Persona lists have a fixed order, and the New Game dialog chooses the World of the active Game first.

## Context

- Decided in [Choose the default World of the New Game dialog](05-choose-the-default-world.md): the World of the active Game first, then the others by name; Personas by name. Its answer names the code (`list_worlds` and `list_personas` have no `ORDER BY`; the `--world` fallback takes the first World).
- Test first, with a spec scenario and its test. A test must fail on the old order: seed the Worlds so that read order and name order differ.
- Ends with `/simple-after-plan`.
