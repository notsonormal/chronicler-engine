# Prototype: the fresh-agent test and its before run

Type: prototype
Status: open
Blocked by: 01

## Question

What is the fresh-agent test for the concepts of the first pass, and what does an agent do before the change?

The test (map Notes: the outside check): a new agent session gets a task that touches the concept. The task text uses plain words and does not name the concept. We read whether the plan of the agent follows the concept. For the storage position, an example of a sign is a plan that adds a storage trait.

Draft the design and work through it with the owner (`/prototype`):

- The task text for each concept. It must be a task that an owner would give, and it must leave the choice open.
- What the session gets: the repo as it is, with no added brief.
- Which model runs it. The model that does most of the implementation work is the useful one.
- How many runs. One run is inside the noise. The memory test of this repo needs 3 runs for the same reason.
- What the agent may do: a plan only, with no edits.
- What we read from a plan, written down before the runs: the signs that it follows the concept, and the signs that it follows the opposite. Record also whether the agent opened the reference doc that the source file names on its first line.

Then make the before runs on the code as it is, before [Task: the first concept pass](07-task-first-concept-pass.md) changes anything.

## Done when

The owner has reacted to the design. The design and the before runs are assets (`assets/fresh-agent-test.md`, and the raw plans in `assets/local-only/`). The asset states the commit of the before runs.
