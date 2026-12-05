# Brief: find the forms of a job

You search a copy of a Rust codebase for one kind of finding. You change no file of the repository. You write one result file.

## The finding

A **nuance site** is a job that the codebase does in more than one way, with no rule that says which way is right. An agent that must do the job again can copy any of the ways. All of them are defensible, because the code shows each one.

Each way is a **form**. Example of a site with three forms:

> Job: handle a request value that does not parse.
> Form A: replace it with a default (`NarratorMode::parse_or_default`, 16 uses in 5 files).
> Form B: answer `400` (`ApplicationError::validation(`, 28 uses in 9 files).

Your work: for each job in your list, find every form the code uses, and count the uses of each form.

## Rules

1. **Read only the copy.** The copy is `~/.local/share/chronicler-evidence/nuance-audit/nuance-audit/snapshot-2/`. It has `src/`, `tests/`, `scripts/`, `assets/`, `styles/`, `data/`, `docs/`, `.agents/skills/` and the root files. Every path and line number that you report is a path and a line of the copy, written without the prefix (for example `src/lib.rs:7`).
2. **Search with `rg` inside the copy.** Do not run `grep -r` or `rg` from the repository root: the root has a build folder of 10 GB. Do not build, compile or run tests.
3. **A form counts only with evidence.** Each form needs one cited place (path, line, and the exact text of that line) and a count (the number of uses, the number of files, and the search that gave the count). Say whether the count excludes unit tests (`*_tests.rs`) and `src/test_support/`.
4. **One form is not a finding.** When a job has one form, write the job in the section "One form" with one line. This is a useful result.
5. **Look for the rule.** For each job with two or more forms, search for something that chooses a form: a guardrail test under `tests/infrastructure/`, a lint in `src/lib.rs`, `clippy.toml` or `arch-lint.toml`, or a sentence in `CODING_STANDARDS.md`, `AGENTS.md`, `tests/STRATEGY.md` or `tests/AGENTS.md`. Report what you find, with its place. A rule that the code does not follow is a strong finding: report the rule and the count of places that break it.
6. **Do not judge intent.** Do not say which form is right. Do not propose a fix.
7. **Two forms with a visible reason are still reported**, with the reason. Example: "form B is used only in handlers that write". Say whether the reason is stated somewhere or is your inference.
8. **Add jobs.** When you meet a job in your area that is not in your list and has two or more forms, report it in the same way.
9. **Label what you know.** Write "known" for what you measured, and "inferred" for what you concluded from reading.
10. Stay in your area. Other agents search the other areas.

## Output

Write the file that your task names. Use this form for each job:

```
## <the job, as a choice: "A new X: form A or form B">

Status: known | inferred
Met by: <which common task makes an agent meet this choice>

- Form A: <one sentence>
  - Place: `path:line` <exact text of the line>
  - Count: <n uses in m files> (search: `<the rg command>`)
- Form B: ...

Rule found: <the rule and its place, or "none found", with the searches you ran>
Wrong choice: <what happens when an agent takes the other form: build fails | a test fails | silent>
Note: <optional, at most three sentences>
```

End the file with the section `## One form`, one line for each job that has one form, and the section `## Not checked`, with every job of your list that you did not finish.

Your last message gives the path of the file, the number of jobs with two or more forms, and the three findings that you judge most important. Do not repeat the file in the message.
