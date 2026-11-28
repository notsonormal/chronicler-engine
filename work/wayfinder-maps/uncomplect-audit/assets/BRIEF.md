# Brief: uncomplect audit of one area

You audit one area of the Chronicler Engine codebase with the `uncomplect` skill.
Another agent audits each other area. A lead agent merges the area reports into one report.

## Rules of the work

- Read-only. Do not edit any file under `src/`, `tests/`, `docs/`, `assets/` or `scripts/`.
- Do not compile, build or test. Do not run `build.py` or `cargo`.
- Write exactly one file: the output file that your task names. Write it with a bash heredoc.
- Audit the working tree as it is now. It has uncommitted changes. That is expected.
- Read first: `.agents/skills/uncomplect/SKILL.md` (the method), `CONTEXT.md` (the domain words),
  and the docs that your task names. Use the words of `CONTEXT.md` in your report.
- Read every production file of your scope in full (a production file is a `.rs` file that does not end in `_tests.rs`).
  Read a test file only when you need it to confirm a behaviour.
- Some design decisions are written down with their reason in `docs/diataxis/explanation/`.
  Examples: `Storage` has no port trait, the busy state is in memory only, one process and one SQLite file.
  Do not report such a decision as a finding unless you can show, from the code, that its stated reason fails.
  If you disagree with a written decision, quote the reason and say what fact defeats it.

## What counts as a finding

A finding is a braid: two concerns that can change independently and are woven together in the code,
so that one cannot change without the other. Each finding must name all of these:

1. The fact it rests on: file path, symbol, and a short quote of the code (line numbers are welcome in this scratch report).
2. The behaviour that a fix must keep.
3. The separation move: the smallest change that separates the two concerns.
4. What the move deletes: states, flags, special cases, functions, modules, duplicated rules. If the move deletes nothing, drop the finding.
5. The fence: what stops the braid from coming back. Prefer a type or API that makes the braid impossible to write.
   Next, an `arch-lint.toml` rule or a row in `tests/infrastructure/guardrails/`. Last, a written rule.
   Check first which fence exists today (`arch-lint.toml`, `tests/infrastructure/guardrails/`).
6. Severity (high, medium, low) by change amplification, cognitive load and risk of a wrong state. Not by line count.
7. Epistemic status: known (you read the code that proves it), inferred, or guessed.

Do not report: style, names, comments, formatting, test style, doc wording, line counts.
Do not propose an effect-system or framework migration. Plain Rust is the baseline.
Do not pad. At most 10 findings, ranked by severity. Four strong findings beat ten weak ones.
Where the code is already separated on a braid that the skill names, say so in one line with the evidence. No praise.

## The lenses to apply (from the skill)

- Hickey: value mixed with time, identity mixed with changing state, behaviour mixed with storage or transport,
  behaviour mixed with the interface that reaches it, policy mixed with mechanism, current truth mixed with historical facts,
  lifecycle state mixed with domain data, retry policy mixed with business failure, one generic status that hides distinct facts.
- Ousterhout: is each interface deep? Which callers carry knowledge that the module should hide? Which error can be defined out of existence?
- Young: can the unit be rewritten in about a week from its contracts and tests? What dependency, hidden invariant or shared state blocks that?
  Does the unit own its config, storage and infrastructure, so that a removal removes all of them?
- DDD: which aggregate owns each invariant? Does a read model decide something that only the aggregate may decide? Does a term hide several meanings?
- Typed effects: is the pure core pure? Are expected failures typed and separate from defects? Is a retry limited to typed transient failures?
  Are provider calls outside database transactions?
- Lifecycle: is there an implicit state machine (flags, optional fields, status strings) where modes change which events are legal?
  Or an explicit machine where a plain function is enough?
- Agent-sized context: does each concern have one named place? Are there two ways to do the same thing? Can a narrow edit in one file keep the system correct?

## Output file format

Write Markdown with these sections, in this order:

1. `# Uncomplect audit: <area>`
2. `## Verdict`: two or three sentences. State how braided the area is and name the one braid that matters most.
3. `## Findings`: one `### F<n>. <title>` per finding, ranked. Under each: **Braid**, **Evidence**, **Behaviour to keep**,
   **Separation move**, **Deletes**, **Fence** (today, and proposed), **Severity**, **Status**.
4. `## Design it twice`: for the top finding only. Sketch two materially different interfaces in Rust signatures.
   Compare caller burden, hidden knowledge, failure semantics and what each deletes. Choose one.
5. `## Already separated`: one line each, with the evidence.
6. `## Rewrite horizon`: could a new implementation of this area be written in about a week from its contracts, tests and specs? What blocks it?
7. `## Unknowns`: known unknowns, and what you suspect but did not verify.
8. `## Coverage`: the files you read in full, and the files of your scope that you did not read.

Write in short plain sentences. One idea per sentence. Active voice.

## What to return to the lead

Return the path of your output file, and one line for each finding: its title, severity and status.
