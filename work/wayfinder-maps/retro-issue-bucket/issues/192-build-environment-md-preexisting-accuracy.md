# Build: fix pre-existing accuracy errors in `ENVIRONMENT.md` and `chronicler-ui-investigator/ENVIRONMENT.md`

Type: build (AFK)
Status: open
Blocked by: —

## Question

Fix the pre-existing accuracy errors in `ENVIRONMENT.md` (and the container-only wording in `.agents/skills/chronicler-ui-investigator/ENVIRONMENT.md`) that the `wsl-build-slots` document review flagged outside the diff.

## Context

Source: `/retro` 2026-12-15 of the `wsl-build-slots` build (document reviewer `d283f5a5`, step 45).

- **known** `ENVIRONMENT.md:4` states `"Each number names the date and the machine of its measurement."`, while measurements at `ENVIRONMENT.md:92,95` (`344 s` against `728 s`), `:101-102` (`84 % hits`), `:106` (`~117 s` C build), and `:136-137` (Typical gate cost table) omit dates. (`ENVIRONMENT.md:17` adds `"Every measurement in this file dated before 2026-12-15 is from minipc."`, leaving undated rows uncovered.)
- **known** `ENVIRONMENT.md:65-66` (`Why the build works this way` — `Test runs outside the build slot`) states `"A test run uses 3 threads on the 3-CPU quota, so a compile that overlaps it runs slower."` as a machine-neutral fact, whereas `wsl` has 8 hardware threads and no 3-CPU quota (`ENVIRONMENT.md:14,31-33`).
- **known** `.agents/skills/chronicler-ui-investigator/ENVIRONMENT.md:3,10` says `"from this container"` and `"A Docker container"` (`minipc`) while line `146` links root `ENVIRONMENT.md § Machines` (which covers both `minipc` and `wsl`).

## Done when

1. `ENVIRONMENT.md:4` and `:17` accurately describe dated and undated `minipc` measurements (for example, noting that dated measurements name their date and machine and measurements before `2026-12-15` or undated pre-split numbers are from `minipc`).
2. `ENVIRONMENT.md` `Test runs outside the build slot` qualifies the `3-CPU quota` clause so it applies to `minipc` rather than both machines.
3. `.agents/skills/chronicler-ui-investigator/ENVIRONMENT.md` states clearly that its container setup is `minipc` (or notes how `wsl` differs where relevant).
4. `python build.py vale` and `python scripts/validate_docs.py` pass.
