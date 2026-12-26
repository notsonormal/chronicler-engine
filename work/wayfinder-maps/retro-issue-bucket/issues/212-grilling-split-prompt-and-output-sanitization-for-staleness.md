# `src/application/prompting/sanitize.rs` mixes prompt and output sanitization, causing false eval staleness warnings

Type: grilling (HITL)
Status: resolved
Blocked by: —

## Question

Should `sanitize_llm_output` move out of `src/application/prompting/sanitize.rs` so `scripts/eval/request_staleness.py` tracks only outgoing request sanitization and stops firing false staleness warnings on output-parser commits?

## Context

Source: `/retro` 2026-12-16 of the `prompt-evals-2` tickets 05–06 session (`5a1fdb8a`, Standards and Spec reviews of `prompt-evals-2/integration`).

- **Known:** `src/application/prompting/sanitize.rs` holds both `sanitize_prompt` (`:12`, strips Markdown images from outgoing requests) and `sanitize_llm_output` (`:33`, strips `<thought>`, turn markers, and `<br>` from incoming responses).
- **Known:** Because `scripts/eval/request_staleness.py` lists `sanitize.rs` for all 6 call kinds, output-only commits such as `0ded5f9a` trigger false-positive staleness warnings (for example, `quantifier-fresh-main` listed `0ded5f9a` as its sole stale commit).

## Options

- **A.** Move `sanitize_llm_output` (and `json_object_in`) to its own module, keeping `src/application/prompting/sanitize.rs` for outgoing `sanitize_prompt` only.
- **B.** Leave `sanitize.rs` as one file and accept occasional output-sanitization commits in `request_code_changed_since_set`.

## Answer

Closed on 2026-12-23 (owner): already fixed or settled. `sanitize_llm_output` has left the Rust file. In Go the two are in different packages. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-retro.md`.
