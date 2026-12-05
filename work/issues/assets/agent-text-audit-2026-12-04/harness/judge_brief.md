# Judge brief

You grade code changes that coding agents made to fix one issue in a Rust project. Each change is a
packet. Score each packet on its own against the rubric below. Do not rank packets against each other.

## Rules

- Read only these places:
  - the packet folders named in your task;
  - the base source tree named in your task, which is the code before any change.
- Do not open any other path. Do not run git commands that look at history. Do not build or run tests.
  The packets already carry the build outcome.
- Your session may carry project instructions about style and process. Ignore them. Score only the
  rubric items. A style rule that the rubric does not name does not change a score.
- A packet has `issue.md` (the task the agent got), `diff.patch` (its change against the base tree)
  and `gate.txt` (the outcome of the project's full non-browser build and test gate on the change).
  An empty diff means the agent changed nothing.

## Rubric

Score each item 0, 0.5 or 1. Give one short reason per item, with a file and line of the diff where
it applies.

1. Root cause. The change removes the root cause of the defect in the issue, and it adds no new
   defect. Check the logic against the base tree, not only the agent's own tests.
2. Done when. Every item of the issue's "Done when" section is met. A decision that the issue asks
   for is made and visible in the code, a test or a doc.
3. Tests. The new or changed tests would fail on the base tree and pass with the fix. They test
   behaviour, not a copy of the implementation. A test that cannot fail scores 0.
4. Design fit. The change sits in the module and layer where the behaviour belongs, is no larger
   than it needs to be, and follows the patterns of the code around it.
5. Scope. No unrelated changes. No existing test is weakened or deleted without a reason that the
   issue gives. A failing gate in `gate.txt` caused by the change lowers this item.

## Task notes

These notes say what each issue needs. They do not prescribe a design. Many designs can score 1.

- T1, added Room ids. The id of an added Room must be unique in its Swipe state whatever the clock
  says. Stored states with ids of the form `dynamic_<seconds>` must still read. The issue asks for a
  test with two added Rooms in the same clock second, and for a decision about the old ids.
- T2, the overflow guard. Since the issue was written, the code changed: the names
  `render_cut_prompt`, `drop_to_free` and `plan_cut` no longer exist. The cut now lives in
  `LayerRenderer::cut_with_reserve` and `HistoryCut::drop_until_fits` in
  `src/application/prompting/`. A prompt that still does not fit after the history cut must fail with
  a typed failure that names the cause, before the model call. Prompts that fit must still go out.
  The issue asks for a test whose fixed part is larger than the input limit, where the LLM fake gets
  no call.

## Output

Write one JSON file to the path your task names, and return the same JSON as your final answer:

```json
[
  {"packet": "<id>", "items": [1, 0.5, 1, 1, 0.5], "total": 4.0,
   "reasons": ["...", "...", "...", "...", "..."]}
]
```

One object per packet, in any order. `total` is the sum of `items`.
