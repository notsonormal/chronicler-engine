# Agent System

An **Agent** is an LLM helper that runs at a fixed Hook of a Job and gives one kind of result. Four Agents exist:

- **Quantifier** (`internal/application/quantifier`): which Characters are present, and where the Persona moved.
- **Objective check** (`internal/application/objectivecheck`): which Objectives the story shows as done, each with a quote.
- **Options Agent** (`internal/application/options`): pickable next Actions for the Options dock.
- **Story memory writer** (`internal/application/memory`): Memory entries and Card changes for the Messages that leave the history. Its calls run with reasoning off.

The Quantifier, the Objective check and the Options Agent run only when the engine settings enable them (`settings.Settings.Agents`). The Story memory writer always runs.

No Agent holds a store. `jobsteps.Steps` gives each call the prompt blocks that the Prompt System reference lists for it, and `jobs.Engine` commits the results.

## Hooks

- **Before the narration**: the Story memory writer, before a Narration, an Impersonate, a Retry of either and a Draft call. The entries and Card changes of a Narration, an Impersonate and a Retry commit together with the new Swipe; those of a Draft call commit at once onto the active Swipe. The **write ahead** runs the same writer at the end of a Job that saved text with no failure.
- **After the narration**: the Quantifier and, after a Narration or an event Narration, the Objective check, both at once. Their results go together to the pure Game rules (`rules.Apply`).
- **At the end of the Job**: the Options Agent, after a Narration when the Game asks for it, or for `/options`. It writes to the Options dock record of the Game, which is separate from the story.

The Quantifier, the Objective check and the Story memory writer are **State writers**. When the model call of one fails, the Job keeps that part of the previous state and continues. When the Job cannot read a record that it needs, the Job fails with the failure line that names the record, also with the Quantifier disabled. A disabled or failed Quantifier gives the fallback reading: the same Characters present and no movement. The Game rules still run with it, so a Trigger can still fire and the Narration still counts for each current Objective.

## Retries

`calls.Recorder.Complete` retries transient provider failures and empty answers of every model call. For the Agents, the caller adds one more try after any other failure, such as an answer that cannot be read, a timeout, a network error or HTTP 500: `calls.CompleteAndRead` for the Quantifier, the Objective check and Options, and the Job engine for the Story memory writer. Neither outer try runs after a missing API key, a canceled Job, or a transient failure that the inner retries already gave up on.

In a Job, one `calls.Recorder.Complete` call writes one `llm_messages` row, whatever its inner retries, and only while the Job is live. A missing API key writes no row.

## Role health

Each Agent has its own Role, so its failure shows as its own and not as a failure of the Narrator. A disabled Agent, and a Quantifier prompt that leaves no room for an answer, leave the health of the Role as it was.

## Document References

- [Agent System Design](../explanation/agent-system.md): the reasons for the Hooks, the slots and the two extraction calls.
- [Prompt System Reference](prompt-system.md): the prompt blocks of each call.
- [Game Flow Reference](game-flow.md): the Game rules that take the results.
