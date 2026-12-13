# Unify screen busy reads and HTTP error answer policy

Type: task (AFK)
Status: open
Blocked by: —

## Question

Collapse two decision-free core Rust duplications from [the uncomplect audit](../../uncomplect-audit/assets/REPORT.md). First, unify repeated Busy reads during a screen load (U25). Second, unify scattered HTTP error wording and status policies (U10).

## Context

- **U25** ([uncomplect ticket 11](../../uncomplect-audit/issues/11-task-one-busy-read-for-each-screen-load.md)): one `GET /screen` load reads the busy registry up to six times across `busy_of_game`, `is_busy`, `autoplay_holds`, and `GameViewQuery::status`. It also reads the Game row several times.
- **U10** ([uncomplect report](../../uncomplect-audit/assets/REPORT.md)): `answer_for_error` takes `AnswerPolicy` at about 30 call sites, with most passing the same policy. `into_engine_error` repeats at 9 sites, and missing Games or LLM failures answer with inconsistent status codes and text across routes.
- Both findings are structural cleanups that require no product grilling. The remaining model-call and recorder findings (U4, U6, U7, and U15) stay in [uncomplect-audit](../../uncomplect-audit/map.md) behind its grilling tickets. U21's three hook traits stay out of scope per `hex-comparison` C-30.

## Scope

1. Verify U25 and U10 against current `main` (re-check line numbers and any changes from recent merges).
2. **U25:** Read busy state and the active Game snapshot once per `GET /screen` load into `ScreenView`. Pass that snapshot into every part renderer instead of re-querying the registry.
3. **U10:** Replace `AnswerPolicy` and duplicate error mappers (`into_engine_error`, `llm_error_string`, and ad-hoc not-found strings) with one typed `Refusal` and one exhaustive error mapper. Every route then maps one error kind to one status code and message.
4. Keep every player-visible wording contract in `docs/specs/` passing, or stop and ask before changing any spec wording.
5. After merging, mark [uncomplect ticket 11](../../uncomplect-audit/issues/11-task-one-busy-read-for-each-screen-load.md) resolved by this ticket.

## Done when

- One `/screen` load reads busy state once.
- `AnswerPolicy` and duplicate error mappers are gone, replaced by one exhaustive error-to-answer mapping.
- `python build.py --no-browser` passes cleanly (plus `/verify-gate` if any tracked gate file changes).
