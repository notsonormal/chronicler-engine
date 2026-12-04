# Task: record the known low-value and equivalent survivors as accepted

Type: task (AFK)
Status: open
Blocked by: —

## Question

`.config/mutation.toml` has no `[[accepted]]` entry, so every full run lists the same 26 low-value and equivalent survivors (scout table in [ticket 20](./20-research-redundant-tests.md)'s run, categories from [asset 11](../assets/11-full-mutation-run.md)). Give each an `[[accepted]]` entry with its reason, or an `[[exclude]]` where a whole function is test plumbing (`job_tasks.rs`, `pause.rs`).

## Done when

- `mutants status` of the ticket 20 run's survivors, filtered through the new config, lists only the dead-code rows of ticket 26 (or nothing, once 26 lands).
- The `sections.rs:28` `+=` to `*=` timeout gets no entry: it is a hang, and ticket 11 counted it caught.
