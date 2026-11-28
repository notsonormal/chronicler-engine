# Candidates from the prose searches (searches 2, 3, 4, 5 and 7)

Source: `snapshot-2/` at git HEAD dad238e1. Paths are relative to the snapshot.
Status of each candidate: **known** means I read the cited lines; **inferred** means I
reason from counts or from a search that found nothing.

Each candidate has an id `R<n>`. The merge step turns candidates into sites.

## Search 2: a written rule that the code does not follow

### R01. "No backward compatibility" against the stored-data code (known)
- Rule: `CODING_STANDARDS.md:5` "Do not preserve backward compatibility unless the user asks for it."
- Code: the migrations in `src/adapters/driven/storage/utils/plumbing.rs`, and the serde renames for old stored keys in `src/domain/model/state/swipe_state.rs`.
- Same rule doc, `CODING_STANDARDS.md:9`: "Mark fields a legacy poster may omit with `#[serde(default)]`". This sentence asks for compatibility with an old client.
- Pilot site: S05.

### R02. The two-line header rule against `lib.rs`, `main.rs` and `mod.rs` (known)
- Rule: `CODING_STANDARDS.md:13` "Every file in `src/` (excluding `*_tests.rs` unit tests and `src/test_support/*.rs`)".
- Guardrail: `tests/infrastructure/guardrails/structure.rs` exempts `lib.rs`, `main.rs` and `test_support/`. `scripts/validate_docs.py` also exempts `mod.rs`.
- The rule doc and the two tools give three different lists of exceptions.

### R03. `test_support` is excluded and included in the same rule (known)
- `CODING_STANDARDS.md:13` excludes `src/test_support/*.rs` from the rule.
- `CODING_STANDARDS.md:15` says line 2 is "required for `src/test_support/*.rs` too".
- `CODING_STANDARDS.md:16` holds a stray sentence: "Function-level anchors removed."

### R04. "Names map 1-to-1 with concepts in the docs" against the glossary (known)
- Rule: `CODING_STANDARDS.md:7`.
- Code: see R20 to R24. The code names several concepts with a word that `CONTEXT.md` lists under "avoid".

### R05. The boot seed rule in `ENVIRONMENT.md` against the World seed (known)
- Rule: `ENVIRONMENT.md:99` "The boot copies a data file into the DB only when its record is missing. So an edit of a World, Character, Persona or default prompt preset file reaches a new DB only."
- Code: `src/adapters/driven/storage/worlds.rs:217` writes a World with `ON CONFLICT(key) DO UPDATE`. Characters and personas use `INSERT OR IGNORE` (`characters.rs:63`, `personas.rs:62`). The settings row uses `OnlyIfAbsent` (`settings.rs:65`).
- The doc states one policy. The code has one policy for each kind of record.
- Pilot site: S09.

### R06. The fake for each test tier (known, partly settled since the pilot)
- Rule: `tests/STRATEGY.md:15` now says unit tests use "`ScriptedModel`, or `MockBackend` in legacy files".
- The rule now names both fakes. It depends on "the legacy list", so an agent must find that list to know which fake a file uses.
- Pilot site: S17.

### R07. Eleven rules in `tests/STRATEGY.md` marked "review-only" (known)
- 12 lines of `tests/STRATEGY.md` carry "review-only". Line 5 defines the term, and 11 lines mark a rule. No build step holds these rules.
- The 11 rules, by line: 50 a seam test calls only the entry point of its box; 63 a `domain/model/` function is pure; 123 which behaviour goes at tier 1 and which in a unit test; 141 a scenario uses glossary terms and names no Rust identifier; 146 a scenario names markup only by `id` or `class`; 152 a spec covers each answer of a route; 163 one behaviour has one test in one tier; 195 where a UI test goes; 216 a stub-tier test asserts the client, not a canned fragment; 229 wait on a settle helper, not on `networkidle`; 248 `run_without_convergence` only with a reason.
- Each is a rule that only prose holds. The doc is honest about it, which is better than a silent gap. Each is still a place where an agent can go either way and no step fails.

### R08. The 80% coverage rule against "diagnostic only" (known)
- `.agents/skills/chronicler-after-plan-workflow/SKILL.md:19` "try to keep it at 80% minimum for all files".
- `.agents/skills/test-police/SKILL.md:17` reports "each changed production file under 80%".
- `tests/STRATEGY.md:76` "The coverage percentage is a diagnostic only."
- Also search 3: two rules pull in different directions.

## Search 3: two rules that pull in different directions

### R09. "Do not commit" against "Then commit" (known)
- `AGENTS.md` Permissions: "Don't commit without explicit approval."
- `.agents/skills/simple-after-plan/SKILL.md:23` "Run the full gate once: `python build.py`. Then commit."
- `.agents/skills/correct/SKILL.md:26` "one commit each — or, where commits need approval, one proven patch each". This skill names the conflict and settles it. The other does not.

### R10. "Stop and recommend the refactor" against "update the older code to match" (known)
- `AGENTS.md:345` "If you cannot find an easy way to build it naturally, stop your work ahead of time. Say so, and recommend the refactor".
- `.agents/skills/chronicler-after-plan-workflow/SKILL.md:23` "consistent with any existing patterns or, if the new pattern is an improvement, that older code is updated to match".
- The second rule lets the agent decide that its new form is better. When the agent does not finish the update, the codebase has two forms. This rule is a direct source of search 1 findings.

### R11. "Be strict about scope" against "fix every failing test" (known)
- `AGENTS.md` delegation rules: "Be strict about the scope of the task."
- After-plan skills: "Failing tests should be fixed even if they are failing for reasons that seem unrelated to the recent changes."
- `AGENTS.md` "Your Responsibility": do not revert or delete unknown files, because other work runs at the same time. A test that fails from another agent's uncommitted work fits both rules.

### R12. "Do not change code during a review" against "fix each valid finding" (known)
- `AGENTS.md`: "during code reviews you should not make code changes to fix problems."
- `.agents/skills/simple-after-plan/SKILL.md:11` "Fix each valid finding".
- The likely intended reading: the review subagent does not edit, and the caller does. No sentence says this.

### R13. Comment rule: "rename rather than comment" against "comment the WHY" (known)
- `CODING_STANDARDS.md:18` has both sentences. The keep test does not separate our own code from code we cannot change.
- Pilot root cause. See reflection 81a31f691188.

### R14. Where a decision record lives (known)
- `.agents/skills/domain-modeling/SKILL.md` and `ADR-FORMAT.md`: ADRs live in `docs/adr/`.
- `.agents/skills/improve-codebase-architecture/SKILL.md:13` reads "ADRs in `docs/adr/`".
- The repository has no `docs/adr/`. `docs/AGENTS.md` gives the layers "where a fact lives" and names no ADR layer.
- Both skills are in `skills-lock.json` (source `mattpocock/skills`), so the text is upstream text.

### R15. The old `.scratch/` path (known)
- `.agents/skills/code-review/SKILL.md:29` looks for a spec under "`docs/`, `specs/`, or `.scratch/`".
- `docs/agents/issue-tracker.md:5` "Upstream skills and older records say `.scratch/`. In this repo, that means `work/`."
- The translation is a prose rule that an agent must have read. `code-review` is a locked upstream skill.

## Search 4: a judgement word with no test

All from `AGENTS.md` unless a file is named. Each is **known** (the words are in the text).

| Id | Words | Place | What the agent must judge |
|---|---|---|---|
| R16 | "cleanly, modularly, and with proper architecture", "naturally", "easy way" | `AGENTS.md:345` | When to stop and recommend a refactor |
| R17 | "substantial", "short task", "expensive" | `AGENTS.md:410-418` | When to delegate, and to which role |
| R18 | "when it matters" | `AGENTS.md:349` | When to label a statement known, inferred or guessed |
| R19 | "destructive git commands should be avoided in general" | `AGENTS.md:406` | Which git commands are destructive, and when the exception applies |
| R19a | "not totally off" | `AGENTS.md:424` | How deep the review of a delegate's diff goes |
| R19b | "non-obvious", "would surprise a reader" | `CODING_STANDARDS.md:18` | When a comment stays |
| R19c | "by a wide margin", "If two tiers fit, use the lower one" | `tests/STRATEGY.md:189` | When to split a browser runner, and which tier a test goes in |
| R19d | "if the new pattern is an improvement" | after-plan skills | See R10 |

## Search 5: one concept with two names, or one name for two concepts

Counts are whole-word matches in production `src/` files, measured before the snapshot
at the same HEAD. The merge step re-checks them.

### R20. "Scene" (known)
- `CONTEXT.md` avoids "Scene" for the Characters present.
- Code: `SceneState` in `src/domain/model/state/scene_state.rs`, held as the `scene` field of the Swipe state. 22 uses in 13 files.

### R21. "Backend" (known)
- `CONTEXT.md` avoids "Backend" for Connection.
- Code: 259 uses in 41 files. The word names two things: the LLM provider (`LlmBackendType`, `MockBackend`) and the storage enum `Backend` (`with_backend_mut`).
- One name for two concepts, and both differ from the glossary term.

### R22. "NPC" and "trigger context" in stored keys (known)
- `CONTEXT.md` avoids "NPC" for Character and "Trigger context" for Event record.
- Code: serde names `npcs`, `npc_encounter_log`, `npc_id` and `trigger_context`.
- Joins R01: the old names stay because of stored data.

### R23. "role" has three meanings (known)
- `Role` enum: the kind of model call (the glossary Role).
- `PromptRole`: the role of a prompt part (system, user, assistant).
- `role`: a text field of a prompt preset.

### R24. "posture", "narrative", "stage", "step" (known for the counts, inferred for the effect)
- "posture": 70 uses in 17 files, with no glossary entry.
- "narrative": 241 uses in 74 files as a field prefix. The glossary avoids it as a name for Narration.
- "stage": 11 uses in `src/`. The glossary avoids it for Step and Hook.
- Pilot site S14 ("scenario" as a label against the glossary Scenario) belongs to this group.

### R25. Id shapes and "not set" (known, from the pilot's section 6)
- An id is the `GameId` type, a raw `u64` or a raw `i64`. A preset id is a `String`.
- "Not set" is an `Option` in some places and an empty string in others.

## Search 7: two skills for the same job

The repository has 42 skills. 15 are locked upstream skills (`skills-lock.json`).
28 carry `disable-model-invocation: true`, so only the user starts them.

### R26. Three after-plan skills (known)
- `chronicler-after-plan-workflow` (11 steps), `chronicler-after-plan-workflow-plus-review` (12 steps) and `simple-after-plan` (6 steps, plus a slice mode).
- The second says: "This is intentionally a copy of `.agents/skills/chronicler-after-plan-workflow/SKILL.md`." The two are kept equal by hand.
- They differ on the coverage step, the review step, the retro step and the commit (R08, R09).
- All three are user-started, so the user chooses. The nuance is in the copied steps, not in which skill starts.

### R27. Three review skills and `test-police` (known)
- `code-review`, `thermo-nuclear-code-quality-review` and `antipattern-checker` each review a diff.
- `chronicler-after-plan-workflow-plus-review` runs all three together, so the overlap is by design. Its step 12 tells the caller to remove duplicate findings.
- Only `code-review` and `antipattern-checker` can start without the user. A plain "review this" request fits both.

### R28. Three grilling skills (known) — not a site
- `grill-me` is one line: "Run a `/grilling` session." `grill-with-docs` adds `/domain-modeling`.
- One implementation with two thin entry points. I record it so the merge step does not look again.

### R29. Four writing standards (known for the one conflict below, inferred for the rest)
- `technical-writing` (129 lines), `unslop` (68), `writing-for-agents` (84) and `document-review` (135) each state rules for prose.
- The system prompt and `grilling` also ask for Simplified Technical English.
- One conflict found by search. Three of them ban the em dash: `unslop/SKILL.md:37` "Avoid em dashes entirely", `document-review/SKILL.md:95` "Periods, not em dashes", `technical-writing/SKILL.md:92` "Replace an em dash with a new sentence". `writing-for-agents/SKILL.md` is the standard for a skill file, and it uses an em dash in most of its paragraphs (lines 6, 14, 16, 24 and more). It is a locked upstream skill.
- `technical-writing/SKILL.md:25` says "Mix sentence lengths on purpose", and line 73 says to split a sentence longer than about 25 words. The vale step fails a sentence over 25 words. These fit together, but only the vale limit has a check.
- I did not read the four files in full. A full read can find more.

### R30. Two comment rules (known)
- `CODING_STANDARDS.md:18` and `.agents/skills/chronicler-comment-fixer/SKILL.md` each state a keep test for a comment.
- Both allow a comment for a surprise in our own code. See R13.

## Not checked

- `docs/specs/` and `docs/diataxis/` against the code. The plan leaves them out.
- Whether an agent does in fact act differently at any of these places. Every reading here is inferred.
- R29 needs a full read of four skills.
