# The two slowest integration tests read the whole story again for each Message

Source: the ambition audit of 2026-11-28, track 01 (the timings of one integration run, taken while other agents were building)

## The defect

Two tests of `tests/http/story_memory.rs` are the slowest of the integration tier:

| Test | Time |
|---|---|
| `test_a_cut_over_one_call_makes_several_writer_calls_before_the_narration` | 16.16 s |
| `test_one_cut_writes_at_most_one_history_space` | 3.48 s |

The third slowest test of the tier took 1.36 s, and the tier's 1,754 tests summed to 180.8 s.

Both tests call the helper `cut_tokens_of` (`tests/http/story_memory.rs:504`) once for each Message id (lines 476, 539, 540 and 546). Each call reads the whole story through `story_of`, about 400 Messages, to find one Message. So the work grows with the square of the story length (known). A test on the same story that does not call the helper took 0.53 s.

## The fix

Read the story once in each test, and look up the token count of each id in a map. The assertions and the scenario tags stay as they are.

## Done when

- The two tests each take under 2 s on an idle machine, and their assertions are unchanged.
- `python build.py integration` passes.

## Comments

- 2026-11-29 (coordinator): the Harper text checker tests (8 unit tests and 3 HTTP tests, 0.57 to 0.78 s each) are not part of this issue. nextest runs each test in its own process, so a checker shared by the tests of one binary saves nothing. The cost is the first use of Harper in each process (inferred). Only fewer tests that call Harper would save it.
- 2026-11-29 (closed): the story of the second test has 2,000 Messages, not 400. Each read cost 0.3 to 0.4 s, and the test read it six times. A new `StoryRead` holds one read of the story, and each test now reads it once, after its action. The first test went from 16.16 s to 0.75 s. The second went from 3.69 s to 1.6 s alone, and 2.6 s with the rest of its file. The machine was loaded (load average 4 on 4 CPUs), so no idle-machine time exists. `python build.py integration` passed: 1,757 tests.
