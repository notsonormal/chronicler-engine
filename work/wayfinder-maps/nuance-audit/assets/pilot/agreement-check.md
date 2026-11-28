# Agreement check

A second agent classified a sample of 30 blocks and did not see my classes. This file gives the result. `PLAN.md`, phase 3, defines the check.

## What ran

- **The sample.** `scripts/agreement.py sample` drew 30 of the 202 blocks with the fixed seed 20261112. It took a fixed number from each large family, so that the 30 arch-lint lines did not fill the sample: 2 arch-lint lines, 3 `expect_used` attributes, 2 JSON column comments, 1 lint reason of `src/lib.rs`, 3 migration comments, and 19 of the other blocks.
- **The agent.** One run of the `judge-opus` role. It got `agreement-brief.md` and `agreement-sample.txt`. It could read `snapshot/src/` and the repository outside `tmp/`. It did not get `classification.md`, `sites.md` or this conversation.
- **The two questions.** For each block: which of the six classes. And for a block of the class `OUR-CODE` or `SUPPRESSION`: does an agent have one defensible action at this place, or more than one.
- **The answers.** `agreement-answers.tsv`. `scripts/agreement.py compare` prints the numbers below.

One run of one model is one data point. It shows where the class tests have more than one reading. It does not measure how often a second reader agrees.

## Question 1: the class

The second agent gave the same class for **26 of 30** blocks. It was on the same side of the line "counts as nuance" for **27 of 30**.

The four differences:

| Block | My class | Second agent | What the block is | Result |
|---|---|---|---|---|
| P004 | `EXTERNAL` | `OUR-CODE` | A comment in the chat-completions provider: only the `content` field is the answer, and the reasoning fields are not | I changed mine. The fields are the provider's. The choice to refuse an answer that has only reasoning text is ours |
| P048 | `OUR-CODE` | `RESTATES` | A comment above the filter that drops unknown Character ids in the Quantifier orchestration | I changed mine. The comment says what the filter does. The second filter is still support for site S10, but the comment is not a marker |
| P075 | `OUR-CODE` | `MACHINE` | The three header lines of `src/lib.rs` | I changed mine. Line 1 is a `[DOC: ...]` anchor, which `scripts/validate_docs.py` reads |
| D038 | `SUPPRESSION` | `OUR-CODE` | A doc comment that gives the reason for one `.expect()` in a fixture | I changed mine. The arch-lint line next to it is the suppression. The doc comment is a reason |

All four went to the second agent's class. `scripts/classify.py` has the new classes, each with the note "Changed after the agreement check". `scripts/agreement.py` keeps my first classes in `FIRST_PASS`, so `compare` still reports the first pass.

What the four differences show about the class tests:

- **A block with two parts.** P004 has an external fact and a choice of ours. P075 has one machine line and two prose lines. The test "one class for each block" has no rule for this. I applied "the part that carries a decision wins" in one case and not in the other.
- **The line between `RESTATES` and `OUR-CODE`.** P048 repeats the code, and it also states a domain rule. Both are true. The rule I adopted during the classification ("a claim that the code's own names and body give back is `RESTATES`") decides it, and I did not apply the rule here.
- **A reason next to a suppression.** D038 is a reason for a suppression. It is not the suppression.

## Question 2: one action or more than one

This question tests the sites, not the classes. A site claims that an agent has more than one defensible action.

The second agent classed 22 of the 30 blocks as `OUR-CODE` or `SUPPRESSION`, and answered the question for those.

| My value for the block | Second agent: more than one | Second agent: one |
|---|---|---|
| S01 | A011, A017, A022, A023, P093, P113 | A008 |
| S02 | P100 | D038 |
| S04 | H002 | |
| S17 | H005 | |
| S20 | A005 | |
| S06 | | P042 |
| S08 | | P035 |
| S15 | | D013 |
| S18 | | P056 |
| S21 | | T004, T012 |
| S22 | | P070 |
| S23 | | D016 |
| No site, class not nuance | P004 | |
| No site, value `one` | | D029 |

**For the 20 blocks that I gave a site, the second agent saw more than one action for 10, and one action for 10.**

How I read this:

- **Five sites have a second reader behind them:** S01, S02, S04, S17 and S20. For each, the second agent named the same alternatives that `sites.md` has, in its own words.
- **Seven sites do not:** S06, S08, S15, S18, S21, S22 and S23. For each sampled block of these sites, the second agent saw one action.
- **The agent did open other files, so the short view is not the whole reason.** It said that it answered "more than one" only when other code or docs show a second way, and it named files outside the sample for S01, S02 and S17. In each of the seven sites, the second reading is in another file. For example, P042 is the checkbox rule of the World form, and the other two meanings are in the preset handlers. I do not know whether the agent searched for a second way at these blocks and found none, or did not search. So "one" can mean "one, as far as I looked". It can also mean that my second reading is one that no agent would choose. The check cannot tell these apart.
- **This is the limit that the plan named** (`PLAN.md`, section 10, "A reading that I invent"). An agent that edits the World form sees what the second agent saw. Whether it then writes a fourth checkbox meaning in a new form is a question for a repeat probe.
- **One block went the other way.** For P004, the second agent saw two actions: use only `content`, or fall back to the reasoning text as another engine in `docs/external_applications/` does. I had the block as `EXTERNAL` with no site. It is now `OUR-CODE` with the value `rule`. It is a candidate site that I did not write up.

## What the second agent said about the definitions

The agent listed the tests that it found unclear. These are its points, and each one is a place where the class tests have more than one reading.

- **`SUPPRESSION` against `MACHINE`.** An `arch-lint: allow` comment switches a rule off, and a tool reads it. Both tests fit. The brief does not say which one wins. The agent chose `SUPPRESSION`, as I did.
- **The second question.** The brief does not say whether the comment under review is part of what the codebase shows. If it is, almost every `OUR-CODE` block has one action, because the comment states the rule. The agent left the comment out, and answered "more than one" only when other code or docs show a second way. This is the stricter reading, and it is the one that fits the definition of a nuance site.
- **`SUPPRESSION`: the attribute, or also its reason.** P100 is only a reason comment, and A008 is only an attribute. The brief does not say whether the reason belongs to the class. This is the cause of the difference at D038.
- **`MACHINE`: what "required" means.** `scripts/validate_docs.py` checks that a `[DOC: ...]` anchor names a real file. It does not require the anchor of `src/lib.rs` to be there. So the agent was not sure of `MACHINE` for P075, and named `RESTATES` as its second choice. I took its class, and the class of this block is the least sure of the 202.

The agent also named the blocks where it was least sure: P075, P048, T004, T012, P004, P042, P093, P113 and P100. Three of the four differences are in this list. So the differences are at blocks that are hard for both readers, and not at blocks that one reader got wrong.

## What I did not change

- I did not remove the seven sites. The second agent judged single blocks, and a site is a claim about several places together.
- I did not run the check a second time after my changes. A second run with the same brief would test the same definitions.

## Open

- The class tests need a rule for a block with two parts, if the method runs again. They also need the three rules that the second agent asked for: which class wins for a suppression that a tool reads, whether a reason belongs to its suppression, and what "required" means.
- The second question needs a different sample for a fair test of a site: show the agent the task ("add a checkbox to a new form"), not the comment.
