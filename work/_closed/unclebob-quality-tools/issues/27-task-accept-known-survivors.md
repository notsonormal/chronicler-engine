# Task: record the known low-value and equivalent survivors as accepted

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

`.config/mutation.toml` has no `[[accepted]]` entry, so every full run lists the same 26 low-value and equivalent survivors (scout table in [ticket 20](./20-research-redundant-tests.md)'s run, categories from [asset 11](../assets/11-full-mutation-run.md)). Give each an `[[accepted]]` entry with its reason, or an `[[exclude]]` where a whole function is test plumbing (`job_tasks.rs`, `pause.rs`).

## Done when

- `mutants status` of the ticket 20 run's survivors, filtered through the new config, lists only the dead-code rows of ticket 26 (or nothing, once 26 lands).
- The `sections.rs:28` `+=` to `*=` timeout gets no entry: it is a hang, and ticket 11 counted it caught.

## Answer

2026-12-05: committed as `21ee22a1` (with ticket 26). `.config/mutation.toml` has 3 `[[exclude]]` and 17 `[[accepted]]` entries, each with a code-checked reason. Through the new config the ticket 20 survivors reduce to the 12 dead-code rows of ticket 26, now deleted. `function` is optional on `[[accepted]]` for the three mutants in a `const _` block. `sections.rs:28` has no entry.
