# Real Rewrites: does a small request change only a few words?

The owner asked whether marking the changes (variant B, "Compare") is useful. That depends on one fact: does a small request change only a few words, while a large request changes almost everything? This probe answers it with real model calls. Every S3, S1 and S2 case is in [real-rewrites.html](real-rewrites.html), with the changes marked as in variant B. A toggle on each case marks the changes against the original or against the previous Draft.

## Method

- **Game.** Game 2 of `db/eval08_second.db`, Redmist Estate, 93 Messages. The prompts come from its stored `llm_messages`.
- **Messages.**
  - The opening Narration #2: the World's text, 93 words.
  - The mid-story Narration #75: 217 words.
  - The last Input #94: 162 words, an `ImpersonateInput`.
- **Context.** A Draft prompt is the Retry prompt of the Message. The closing block goes at the end of its last user message.
  - For #75 the prompt is exact. It is the stored request of `llm_messages` 145, the narrator call that wrote #75, with the System preset.
  - For #94 the prompt is exact. It is the stored request of `llm_messages` 185, which wrote #94.
  - Call 185 is an Impersonate call. Its log row says agent `narrator`, because Impersonate uses the Narration Connection. Its system message is the Impersonate preset's role ("You are writing the next message as the player character, Julian."). Its prompt ends with the Impersonate `output_format`. So #94 already uses the Impersonate preset, and I rebuilt nothing.
  - For #2 the prompt is approximated, because no call wrote the opening. I rebuilt it from call 181. It has the same system message and character layers, an empty history line, the Front Gates Room and Carla's block. Then come the System preset's writing_style and output_format.
  - The stored prompts hold no `<PlayerInput>` or `<Guide>` block, so I removed nothing.
- **The closing block.** It is the block of `assets/spec/rewrite.md`, section "Decisions of the owner", "The closing block".
  - The kind is "a Narration" for #2 and #75. For #94 it is "an Input of Julian, written as Julian". Julian is the Persona.
  - **S1**: the earlier spec block, ending its instruction with "Change how it is told, as the player asks."
  - **S2**: S1 plus "Keep every sentence that the request does not touch, word for word." on its own line.
  - **S3**: middle-ground wording. It replaces that instruction with "Change only what the request asks for, and keep the rest word for word. A request about the whole text, such as a new tone or style, may change every sentence."
  - The text of all three is at the end of the HTML.
- **Runs.** 3 Messages × 8 requests per wording = 24 cases per wording, one sample each.
- **Follow-ups.** Two comments, both on S1 Drafts. `<Chat>` holds the request, its shown Draft and the comment.
  - #75 "Make it shorter." → "Good, but put back Carla's "Then we do it properly.""
  - #2 noir → "Good, but put back her line about working together so that nothing compromises his safety."
- **Earlier runs.** W1 and W2 are my own wording from the first run. It was written before the spec held the block. They stay in the summary for comparison, and the HTML shows only their numbers.
- **Measures.** `difflib.SequenceMatcher` on the words of the text, split on spaces. A word with new punctuation counts as changed, for example "bridge" against "bridge,". This raises "new" a little for every case.
  - **kept**: the matched words ÷ the words of the original.
  - **new**: the unmatched words of the Draft ÷ the words of the Draft.

## Model

`deepseek-v4.1-flash` on OpenCode Go, the Narration Connection of the Game. Settings as in the stored requests: `reasoning_effort: low`, `max_tokens: 2048`, `stream: false`, no temperature set.

The S1/S2 run made 51 calls ($0.072). The earlier W1/W2 run made 51 calls ($0.083). The S3 run made 24 calls ($0.035) with no failures. That is 126 calls in total.

One call was cut off: `mid-r6-S2` (noir). Reasoning used 1844 of the 2048 tokens, and the text stopped mid-sentence (`finish_reason: length`). The resend succeeded, and the HTML marks the case.

## Summary

Median over the 3 Messages and the requests of each size (n = 9, 9 and 6 cases per wording):

| Wording | Request size | Median kept | Median new | Kept range | New range | n |
|---|---|---|---|---|---|---|
| S3 (middle-ground wording) | small | 96% | 5% | 56%–100% | 0%–28% | 9 |
| S3 (middle-ground wording) | medium | 67% | 53% | 5%–91% | 13%–95% | 9 |
| S3 (middle-ground wording) | large | 58% | 46% | 22%–73% | 31%–76% | 6 |
| S1 (earlier spec block) | small | 72% | 24% | 15%–100% | 1%–91% | 9 |
| S1 (earlier spec block) | medium | 51% | 57% | 11%–85% | 9%–90% | 9 |
| S1 (earlier spec block) | large | 50% | 43% | 19%–73% | 22%–86% | 6 |
| S2 (the owner's block + the keep line) | small | 90% | 10% | 40%–100% | 0%–53% | 9 |
| S2 (the owner's block + the keep line) | medium | 79% | 43% | 40%–100% | 0%–68% | 9 |
| S2 (the owner's block + the keep line) | large | 77% | 24% | 56%–88% | 19%–33% | 6 |
| W1 (my earlier wording) | small | 87% | 8% | 33%–100% | 0%–58% | 9 |
| W1 (my earlier wording) | medium | 56% | 48% | 6%–96% | 14%–96% | 9 |
| W1 (my earlier wording) | large | 46% | 60% | 27%–60% | 30%–83% | 6 |
| W2 (my earlier wording + the keep line) | small | 92% | 7% | 57%–100% | 0%–26% | 9 |
| W2 (my earlier wording + the keep line) | medium | 77% | 33% | 40%–100% | 0%–67% | 9 |
| W2 (my earlier wording + the keep line) | large | 81% | 24% | 18%–96% | 15%–74% | 6 |

Follow-up comments, the new Draft against the previous Draft and against the original:

| Follow-up | Wording | Against the previous Draft | Against the original |
|---|---|---|---|
| #75 shorter, then "put back …" | S1 | kept 96%, new 15% | kept 50%, new 22% |
| #2 noir, then "put back …" | S1 | kept 99%, new 14% | kept 27%, new 77% |
| #75 shorter, then "put back …" | W1 | kept 94%, new 5% | kept 56%, new 15% |
| #2 noir, then "put back …" | W1 | kept 98%, new 12% | kept 28%, new 73% |

## What the numbers show

1. With S3, the model fits the change to the request. Small edits keep a median 96% of the text (5% new). On the opening, "Cut the last sentence." kept 87% and cut only the end. Adding a weather detail kept 100%. Large requests still rewrite the text: noir kept 22% of the opening, and a darker tone kept 27%.
2. With S1, even a small request often restyles the whole text. A small request keeps a median 72% of the words, against 87% with W1. On the opening, "Cut the last sentence." kept 15%. The model cut the sentence but also told the whole scene again, in past tense and 60 words longer. Inferred cause: the block's "Change how it is told, as the player asks." invites a new telling.
3. With S2, the size of the change follows the request less. A small request keeps 90% and a medium one 79%. A large one keeps 77%, with a narrow range of 56%–88%. The keep line holds most of the text in place, even for a new tone.
4. A comment changes little of the Draft it revises: 96–99% of the previous Draft is kept. So marks against the previous Draft show the fix plainly, and marks against the original show the whole drift (27–50% kept).

## The opening and the Game's tense

The opening Narration and the Game's settings use different tenses:

- **The opening Narration #2** is the World's text. It is in present tense and third person: "Carla approaches Julian with a piercing gaze."
- **The Game's settings** in `games` are `narrative_tense: past` and `narrative_perspective: second`.

So a Draft of the opening that follows the prompt moves it to past tense. On the opening, "Make the dialogue a little colder." kept only 33% with W1, and 32% with S1. The model moved the World's present tense into the Game's past tense. With S1, five of the eight opening Drafts kept less than 30%. This is a property of the World's text, not of the rewrite. It lowers every opening number with S1 and W1.

## Verdict

On 2026-12-12, the owner accepted S3 for the closing block and picked look A ("Chat") with a "Show changes" toggle on each Draft. Plain text stays the default for large rewrites, while the toggle highlights small edits and follow-up comments cleanly.
