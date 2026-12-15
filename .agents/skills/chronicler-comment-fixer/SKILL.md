---
name: chronicler-comment-fixer
description: Remove AI-slop and restating comments from repo Rust, Python, JavaScript/TypeScript, HTML and CSS files.
disable-model-invocation: true
---

# Run the pass

## 1. Find the comments

Pick the finder mode that matches the request. Its output is the scope. The pass cleans whole files, not a diff: every comment in each listed file is in scope, including lines this change did not write.

```bash
# Mode 1: Uncommitted and untracked files (most common, after coding)
python .agents/skills/chronicler-comment-fixer/scripts/comment_finder.py --uncommitted

# Mode 2: Full codebase scan: Rust, Python, JavaScript (.js, .mjs, .ts), HTML and CSS (skips *.min.js)
python .agents/skills/chronicler-comment-fixer/scripts/comment_finder.py --all

# Mode 3: Specific file or glob
python .agents/skills/chronicler-comment-fixer/scripts/comment_finder.py --pattern "src/foo.rs"
python .agents/skills/chronicler-comment-fixer/scripts/comment_finder.py --pattern "src/**/*.rs"
python .agents/skills/chronicler-comment-fixer/scripts/comment_finder.py --pattern "assets/*.css"
python .agents/skills/chronicler-comment-fixer/scripts/comment_finder.py --files src/foo.rs scripts/bar.py

# Mode 4: Files changed on this branch since it left main (or a named base), plus uncommitted and untracked files
python .agents/skills/chronicler-comment-fixer/scripts/comment_finder.py --branch
python .agents/skills/chronicler-comment-fixer/scripts/comment_finder.py --branch develop
```

The script prints `path:line - comment_text`. A line with a change word (`renamed`, `became`, `stays`, `no longer`, `used to`, `was changed`) ends in `[change-word: ...]`; judge each flagged line against `CODING_STANDARDS.md` (comments never reference the task). Spec tag lines of the form `// [docs/specs/<spec>.md] SCENARIO: N.N` are not listed; the header counts them as `Skipped SCENARIO: N`.

## 2. Classify every line, then act

Classify **every** comment line the finder returns, not a sample. A comment that passes both parts of the KEEP test below is kept or rewritten. Delete the rest.

Start with the densest files: a high comment-to-code ratio, or a ratio that jumped against the file's previous version. The KEEP test still decides each line.

Delete whole comment blocks. When you delete a head line, delete its continuation lines with it, or you leave an orphaned `///` that `cargo check` accepts and `clippy` rejects.

Report `classified N, kept K, rewritten R, deleted D`.

## 3. Verify

Re-run the finder with the same mode and confirm the count dropped by at least D. Then run only the `build.py` checks that cover the file types you edited:

- **`.rs`:** `python build.py clippy` (catches orphaned doc comments, formatting, and the Rust and asset guardrails).
- **`.py`:** `python build.py docstrings` and `python build.py py-tests` (pass the matching dotted test module names when clear, else run the whole `py-tests` step).
- **`assets/*.js` or `assets/*.html` (when no `.rs` changed):** `python build.py guardrails`.
- **`.ts` under `.pi/extensions/`:** `python build.py pi-tests`.
- **Other `.mjs` or `.ts`:** the finder re-run is the only check.
- **`.css` only:** the finder re-run is the only check.

# The KEEP test

Keep a comment only when **both** hold:

1. **Non-obvious.** It names a hidden constraint or a behaviour that would surprise a reader. Not a restatement of what the next line does. Not a reason a reader can derive.
2. **Not carried by the code.** The reason is not already recoverable from a symbol name, a type, a field, a function name, a test name, or an assertion message. If renaming the symbol would make the comment redundant, rename the symbol and delete the comment. The symbol must carry the reason, not only the subject or the mechanism. For each reason deleted on this part, including a reason sentence cut inside a rewrite, quote the symbol and the words of the reason it carries. If no words can be quoted, keep the comment.

If either part fails, delete. If the reason is real but the code could carry it:

- **In the file you judge:** a rename or a visibility or `cfg` gate. Make the change, delete the comment, and report a rewrite.
- **Across files, or a design call:** delete the comment and raise a reshape flag.

The default is delete. A comment that survives on a technicality is noise. The survivors are rare: an invariant with no symbol for it, a browser or OS behaviour that would surprise, an ordering constraint, a hidden coupling.

Worked examples:

| Comment | Verdict |
|---|---|
| `/// The newest recorded attempt per agent, oldest-first.` on `newest_message_per_agent` | Carried by the name |
| `/// The display showed "Ready".` on `StatusOutcome::ready` | Carried by the field name |
| `// Lock the other entries' Edit controls so a second showEditForm cannot open a competing editor` on `lockOtherEditButtons()` | Carried by the name; the mechanism is visible in the body |
| `/// A cloneable handle to the scripted story-log shape.` on `StubStoryLogHandle` | Carried by the name |
| `// Options is mode-agnostic: its edit form carries no Allowed Modes flags.` above an `if preset_type == Options { String::new() }` branch | The branch shows it |
| `// Called from the save handler once the form posts.` | Narration of the call graph |
| `/// This function parses the request body.` | Restates the code |
| `//! This module provides helpers for X.` | "This module..." lead, no contract |
| `// Then we write the result back.` | Narration |
| `// === Helpers ===` | Separator with no reason |
| `/// Handles the request robustly.` | Praise, no contract |
| `# This function builds the report.` | Restates the code |
| `// TODO: fix this later` | Placeholder with no owner |
| `/// Render the header through the shipped HeaderTemplate, plus the out-of-band banner...` | "Render..." lead plus body restatement |
| `// The read goes before the remove, so a failed read leaves the Job running.` above a `?` | KEEP: the `?` shows the early return, not that the order is a rule |

# Rewrite a survivor

Rewriting is for comments that pass the KEEP test but carry more than their reason. Run the test on the reason alone first: if nothing non-obvious is left once the restatement is cut, delete. Rewriting never rescues a comment that fails.

A rewrite keeps the reason and cuts everything else: restatement of the code, narration, a negative frame, a "This function..." lead. It is shorter than the original, usually one line.

```rust
// Here we sort the entries before saving them. We sort by timestamp
// because the snapshot loader assumes ascending order and will
// silently drop out-of-order rows.
```

Rewrite to `// The snapshot loader silently drops rows that arrive out of timestamp order.`

# Negative framing

Delete a comment that defines the code by what it is not, or disclaims what the code does not do. `// Not the same as the cache key` and `// This path does not validate` state the negative and add nothing. A negative statement that names a hidden constraint is judged by the KEEP test like any other comment; if it passes, rewrite it as the positive constraint.

# Carve-outs

Eight comment classes are machine-enforced. Keep them:

- DOC anchors: `//! [DOC: ...]`.
- Semantic enum-variant docs in `src/` only. The `check_enum_variant_docs` guardrail (`tests/infrastructure/guardrails/enums.rs`) requires them, and `/// [TRIVIAL_ENUM]` above the enum opts out. `/// This variant represents the cancelled state.` is slop; `/// Generation cancelled by user; partial artifacts discarded.` is the semantic form.
- Feature-spec tags: `// [docs/specs/<spec>.md] SCENARIO: N.N`.
- Python module docstrings under `scripts/`. `scripts/check_python_docstrings.py` requires them.
- Guardrail rule text: the first `///` line of each `pub fn check_*` in `tests/infrastructure/guardrails/`. `check_guardrail_checks_documented` requires it.
- Sleep reasons (src): a `//` comment on the line above each `sleep(` call in `src/**/*_tests.rs`. The `sleep has a reason (src)` rule uses `check_sleep_has_reason`.
- Sleep reasons (tests): a `//` comment on the line above each `sleep(` call in `tests/`, except `tests/llm/` and `tests/test_utils/`. The `sleep has a reason (tests)` rule uses `check_sleep_has_reason`.
- Deny rationales: a `//` comment on the line above each lint in the `#![deny(...)]` block of `src/lib.rs`. The `guardrails_clippy_denies_have_rationales` rule uses `check_clippy_deny_rationales`.

The anchor rules live in `tests/infrastructure/guardrails/structure.rs` and `scripts/validate_docs.py`. Do not restate them here.

# Reshape flags

A comment written to defend a workaround or an unclear name shows the shape the code wants. Deleting the comment is half the fix. While judging each line, ask what made the comment necessary, and log the minimal code change that removes the reason.

```rust
// has to clone the whole roster because callers mutate the result; fine for now
pub fn roster(&self) -> Vec<Npc> { self.npcs.clone() }
```

Report: DELETE the comment. Reshape flag (OFFERED): `roster.rs:Session::roster - return &[Npc] and fix the two mutating callers`.

Reshape flags are proposals. An approved flag leaves this skill and runs as normal gated production work.

# Output format

```
Status: [PASS] or [FAIL]
Counts: classified N, kept K, rewritten R, deleted D

# Inconsistencies Found:
- (bullet points, each with a severity)

Severity levels:
- AI_SLOP: verbose "What" comments, generic praise, narration
- NOISE: a "why" comment the code already carries (fails KEEP part 2)
- STYLE: missing doc anchors, unanchored workarounds

# Actionable Fixes:
  FILE:LINES - Severity - Description
  Old: (snippet)
  New: (rewritten snippet, or empty for a delete)

# RESHAPE FLAGS: (OFFERED, FAIL reports only)
  FILE:SYMBOL - minimal shape change that removes the comment's reason

# DELETED REASONS:
  FILE:LINE - the deleted comment, in full - the KEEP part it fails
    (part 2: the symbol and the quoted words of the reason it carries)
  (every deleted comment or rewrite-cut sentence that states a why)
```
