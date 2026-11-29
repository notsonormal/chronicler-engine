# Why the guardrails step takes 25–35 s

Source: scout session `d5fa9ac9-6e24-4ab4-afdc-f782a3cacba9`, 2026-11-29, at `bfe5da9a` with a dirty tree. The chief of staff checked the cited code of `walkers.rs`, `screen.rs` and `Cargo.toml` by reading it.

The step is about 5,200 debug-built `syn` parses and about 4,200 re-scans of the dashboard scripts. Nextest runs each test in its own process, so nothing is shared. One parse of `src/` costs about 4.5 ms per file × 332 files ≈ 1.5 s (measured). Full step on a shared box: 309 tests, 66.8 s summed, 33.4 s wall. The wall floor is the slowest test, 10.9 s.

| Test | Time (alone) | Parses | Cause |
|---|---|---|---|
| `guardrails_walker_call_site` | 10.86 s | 2,324 | `scan_row` (`walkers.rs:131`, parse at `:159`) parses every file again for each of 7 callees (`check_call_site_rows`, `walkers.rs:395`) |
| `arch_lint_check` | 4.60 s | 332 | one parse + about 30 preset rules of `arch-lint` |
| `guardrails_scripts_write_no_part` | 4.47 s | 0 | `resolves_to_part` (`screen.rs:313-331`) compiles 3 regexes and scans the whole script per identifier, 3 levels deep |
| `guardrails_inherent_impl_locality` | 1.70 s | 478 | parses every file twice |
| `guardrails_single_letter_vars` | 1.56 s | 332 | one full pass |
| `guardrails_enum_variant_docs_tests` | 1.53 s | 138 | one pass over `tests/` |
| `guardrails_nesting_depth_src` | 1.47 s | 332 | one full pass |
| `guardrails_enum_variant_docs` | 1.46 s | 332 | one full pass |
| `guardrails_no_ignored_tests_src` | 1.44 s | 332 | one full pass |
| `guardrails_sleep_has_reason_tests` | 1.38 s | 123 | one pass over `tests/` |
| the rest | < 0.5 s each | | reading files is cheap; only parsing costs |

## Fixes the scout ranked

1. Parse each file once in `check_call_site_rows` and run every callee on that one tree: 10.9 s → about 1.6 s.
2. One sweep test per tree that parses each file once and runs every full-tree `check_*` on it: about 21 s CPU → about 2 s. This also stops the growth: today each new full-tree rule adds about 1.5 s.
3. In `resolves_to_part`, compile the regexes once and index the declarations once per script: 4.5 s → about 0.2 s.
4. `[profile.dev.package.syn] opt-level = 3` after 1–3, as a safety net. The comment at `Cargo.toml:94-97` ("~3s per gate") is stale.
5. `arch_lint_check`: optimise the `arch-lint-*` crates, or drop the preset rules that the hand-written guardrails duplicate.

With 1–3 and 5, the scout estimates a wall time of about 4 s for the step (inferred).
