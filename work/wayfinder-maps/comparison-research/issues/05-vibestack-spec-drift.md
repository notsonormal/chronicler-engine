# Research: catch spec drift under a model rule, from the VibeStack comparison

Type: research (AFK)
Status: resolved
Blocked by: —

## Question

The vault page `comparisons/chronicler-engine-vs-vibestack.md` ("Take", idea 1) says: VibeStack fingerprints each rule's prose, its formal half and the definitions it uses, and lists every rule whose fingerprint moved until a person accepts it. `verify-gate` hashes only the code side. If someone edits a `docs/specs/` sentence that a TLA+ rule quotes, nothing warns. Is that true at HEAD, how would a "spec moved under rule X" warning work here, and what would it cost?

## Context

- **Start from the vault.** The page, `entities/vibestack.md`, and `raw/research-sessions/2026-11-28-vibestack/` (its `SPEC.md` has the fingerprint and `spec/lock.json` rules). Record the vault commit. For a VibeStack fact the vault does not hold, the second reading in [the VibeStack pack](../assets/research-vibestack.md) is at a newer commit.
- **Check the claim against HEAD.** Read `.agents/skills/verify-gate/SKILL.md`, its model, `coverage.toml`, and `scripts/verify_coverage.py`. Find how each TLA+ rule quotes its spec sentence today, how many rules do, and whether any check already reads those quotes.
- **The earlier decision.** [Decide the role of the statechart skill](../../../_closed/statechart-models/issues/04-decide-the-role-of-the-statechart-skill.md) rejected "a validator that pairs invariants with scenario ids". The page argues this idea is narrower: it detects drift and does not enforce pairing. Test that argument against the ticket's own words and reasons.
- **The design space.** At least: extend `verify_coverage.py` to hash the quoted sentences; a warning or a failure in `build.py`; how a person records that a moved sentence was checked; what happens when a scenario is renumbered or moved. Say which shape fits how `build.py` already treats the stale-model warning.
- **Wider use.** Say whether the same check could cover other places that quote a spec sentence, for example `// [docs/specs/...] SCENARIO:` tags (which `validate_feature_spec.py` already checks by number, not by text). Report it, do not design it.
- **Do not decide.** Give a recommendation, labelled as one.

## Output

`assets/research-vibestack-spec-drift.md`: the claim check against HEAD, the count of quoted sentences, the design options with their cost, how the idea stands against ticket 04 of the statechart map, and a recommendation. Then a short list of questions for the owner.

## Answer

**The page's claim holds at HEAD, and the gap is still open** (known, `1fa05a1c`). `verify-gate` hashes 53 Rust functions and no spec text. Nothing reads the quotes: `check.py` names no `docs/specs/` path, and `verify_coverage.py` reads only Rust. The page's numbers moved: the model is 742 lines with 43 actions, not 691 and 34.

**The drift is not hypothetical.** `RunEndReasons` quotes "a model whose story memory writer call fails", and `story_memory.md` 46.5 now says "fails on both tries". Nothing warned. That is the second instance: the first, at 41.27, only a document review found.

**The count.** 17 rules carry 28 quoted fragments over 20 scenarios in 10 files. 22 fragments are exact, 5 elide with `...`, 7 span two comment lines, 1 holds an inner quote, and 2 rules cite no scenario number. So ticket 105's "the quotes have one form" is false at HEAD.

**A text search costs one warning, and it is true.** Splitting each fragment on `...` and searching the cited file reports exactly the `story_memory.md` drift and nothing else. That shape also survives a renumber, which a scenario-block hash does not.

**Against ticket 04.** I agree that the idea is narrower than the rejected pairing validator: it asserts no coverage and adds no id to a doc. I disagree that this settles it: 04's fog line says "No validator" without separating drift from pairing, so the check needs a reopening, not an exemption. It is consistent with 04's Q5, which chose a warning for the code side.

**Recommendation (not a decision).** Adopt the text search as a warning, recorded by `record`, inside `scripts/verify_coverage.py`. Reject the block hash first. Answer ticket 105 first, because it already asks this question.

[the pack](../assets/research-vibestack-spec-drift.md)
