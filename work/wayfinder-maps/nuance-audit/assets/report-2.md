# Nuance audit of the whole repository: report

Date: 2026-11-22. Source: `snapshot-2/`, a copy of the repository at git HEAD dad238e1.
This audit changed no code, doc, rule or skill. Every file it wrote is under `~/.local/share/chronicler-evidence/nuance-audit/nuance-audit/`.

## 1. Result

The repository has 44 places where an agent has two or more defensible ways to do a
recurring job, and where nothing that the build checks chooses between them. I call
each place a site. 14 sites are high priority, 24 are medium and 6 are low.

All 44 sites are in `sites-2.md`, in priority order. Each one has the task, the readings,
the rule that exists today, the result of a wrong choice, the evidence, and options.
The line "Intended reading" is empty in each one. Only you can fill it.

Three statements about how sure this is:

- **Known**: every evidence line. A script checked 193 cited lines against the snapshot.
- **Checked by a second reader**: the 17 sites that I first ranked high. A second agent
  got one task per site, with none of my readings, and could read only the snapshot. It
  found two or more ways and no enforced rule for 14 of the 17. I moved the other 3 to
  medium (section 4).
- **Inferred**: what an agent will do at a site. No reading was tested with a repeat probe.

## 2. The high-priority sites

| Site | The choice | Result of a wrong choice |
|---|---|---|
| N01 | A value that is absent or does not parse: use a default, or refuse | Silent. The narrator mode is defaulted in the World handler and refused in the Games handler |
| N02 | Old stored data: keep it readable, migrate it, or wipe it | Silent. The written rule says "no backward compatibility", and 11 migration steps backfill old rows |
| N03 | A refusal or an error: which type, which conversion, which answer helper | Mostly silent. Seven answer helpers and six conversions |
| N04 | A new `.expect()`: how to switch off the panic rule | The build fails until some mix of five forms passes |
| N05 | A new preset type, Role or Agent | Silent. The new type is missing from six hand-written lists |
| N06 | A seed at boot: the record exists, or the file is malformed | Silent. `ENVIRONMENT.md` states one policy and the code has several |
| N07 | A new unit test: the legacy file accepts it | Silent. The guardrail checks file names, not test counts |
| N08 | The fake model of a test | Silent. The lenient fake answers a call that the test did not script |
| N09 | New HTML: a template or a `format!` string, and how to escape | Silent. A `format!` site with no escape call compiles and passes |
| N11 | A handler for the active Game: which route group | Silent. A route outside the group skips the stale-Game check |
| N12 | A storage write: inside the transaction unit, or a single statement | Silent. The `games` table is written both ways |
| N13 | A model call: recorded or not, retried or not, what a bad answer becomes | Silent. One retry loop swallows its error and the other returns it |
| N14 | "If the new pattern is an improvement, update the older code" | Silent. A partial update adds one more form to a site |
| N15 | A commit: wait for approval, or commit as the skill says | `AGENTS.md` and `simple-after-plan` say opposite things |

## 3. What causes the sites

Five causes explain most of the 44 sites. A decision on a cause settles several sites.

1. **Two forms of one job, and no rule.** This is the largest group: N01, N03, N09, N10,
   N12, N13, N18, N19, N21, N22, N24, N25, N34, N41, N42 and N43. Each new change copies
   the nearest form, so the split grows.
2. **A written rule that the code or the check does not follow.** N02, N06, N08, N19, N20,
   N23, N28 and N38. An agent that reads the doc and an agent that reads the code get
   different answers. In each case one of the two must change.
3. **Two rule texts that disagree.** N14, N15, N29, N30, N31 and N36. All of them are
   between `AGENTS.md` or `tests/STRATEGY.md` and a skill.
4. **A list that the compiler or a check does not hold.** N05, N07, N10, N16, N26 and N32.
   A hand-written list, a list of file names, or a list of exemptions that nothing checks
   for stale entries.
5. **Test code that the tools treat as production code.** N04, N22 and N27.
   `src/test_support/` is behind a feature that is on by default, so both lint tools apply
   the production rules to it.

N14 is different from the others. The after-plan skills tell an agent to use a better
pattern when it judges that the pattern is an improvement, and to update the older code.
When the update is larger than the task, the result is a partial update. That is a way in
which cause 1 is made. I recommend that you decide N14 early.

## 4. The second reader

The check is in `second-reader-brief.md` and `second-reader-answers.md`.

- **14 of 17 held.** For N01 to N09 and N11 to N15, the reader found two or more ways
  with a cited place for each, found no enforced rule, and said that a wrong choice is
  silent.
- **3 did not hold as high.** I accept all three corrections.
  - **N10, a new column.** The reader found one way to add a column. It agreed that
    nothing static keeps the SQL lists and the positional reads equal, but a test fails
    when a test reads the column. My claim "silent" was too strong.
  - **N16, a shared element id.** I said that no test fails after a rename. That was
    wrong. The reader counted 49 uses in the browser tests, and they fail for a missed
    place in the page shell, the scripts and the server render. A missed place is silent
    only in the stylesheet and the docs.
  - **N17, a comment.** The reader read the two sentences of `CODING_STANDARDS.md:18` as
    one rule, not as two readings. The finding of the comment pilot stays: the keep test
    does not separate our own code from code that we cannot change.
- **The reader added facts that I did not have.**
  - For N11, a test pins the number of routes in the Game-bound group
    (`tests/http/screen.rs`). So a route that goes into the group is checked. A route
    that stays outside the group is still silent.
  - For N04, the reader did not find the `arch-lint` line comments. It found the
    file-level and item-level attributes and a third way, to return a `Result`.

One limit: the reader got my task wording. A task such as "decide what the handler does"
points at a choice. This check shows that the forms exist and that no rule chooses. It
does not show how often an agent takes each form.

## 5. The comment pilot

All 23 sites of the comment pilot are merged into the new list. Each new site names the
pilot sites that it holds, on its "Merges" line. The ten questions of the pilot are still
open in the Inbox thread "Nuance audit pilot is done". Each of them is now the "Intended
reading" line of a site in `sites-2.md`: N04, N02, N01, N03, N10, N09, N11, N01, N06 and
N25, in the order of the pilot's questions A to J. An answer in either place is enough.

## 6. What this audit did not do

- **No repeat probes and no session mining.** The plan left both for later.
- **`docs/specs/` and `docs/diataxis/` were not searched for conflicts.** A doc was read
  only when a search needed it.
- **`.pi/skills/impeccable/` is out of scope.** It is a third-party skill.
- **Some counts come from the search agents.** I checked again every count that the high
  sites use. One count is marked as not checked: about 800 tests in the legacy unit-test
  files. Counts in the medium and low sites are from the search agents unless an evidence
  line holds them.
- **The first search model failed six times.** I ran those searches again on another
  model. Every candidate file was written by a run that completed.

## 7. Recommended next step

1. **Fill the "Intended reading" line of the 14 high sites.** Start with N14, N02, N01
   and N04. N14 stops new forms. N02 and N04 remove the most code and comments. N01 is
   the site with the most places.
2. **Then choose a disposition for each answered site.** The order of preference from the
   thesis is: delete the forms that you did not intend, then enforce the intended form
   with a type or a guardrail, and write a rule sentence only when neither is possible.
3. **Run repeat probes on the medium sites before you work on them.** They have no second
   reader, so they are the least sure part of this report.

## 8. Files

| File | Content |
|---|---|
| `sites-2.md` | The 44 sites in full, in priority order |
| `sites-2/` | The same text in four parts: head, high, medium, low |
| `candidates/` | The raw results of the seven searches |
| `second-reader-brief.md`, `second-reader-answers.md` | The check of the high sites |
| `scripts/verify_sites2.py` | The evidence check. It passes on 193 lines |
| `PLAN-2.md` | The plan of this audit |
| `report.md`, `sites.md` | The comment pilot |
