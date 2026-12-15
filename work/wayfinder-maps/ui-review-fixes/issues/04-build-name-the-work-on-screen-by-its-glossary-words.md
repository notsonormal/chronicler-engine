# Name the /impersonate status and the Story memory Role by their glossary words

Type: build
Status: claimed
Blocked by: —

## Question

Can the status line and the LLM Messages tab use the glossary words for an Impersonate Input and for the Story memory Role?

## Context

Source: the [review report](../assets/review-2026-12-14/report.md), findings "The status reads 'Generating narration…' while /impersonate writes the player's Input" and the small finding about "MEMORY". The report says "Input" and not "Action": `/impersonate` is an Action, and what it writes is an Impersonate Input (`CONTEXT.md`, **Input** and **Impersonate**).

- **(a) The status (known, code verified 2026-12-14).** `Kind::step` (`src/domain/model/agent.rs:67`) maps `Self::Narration | Self::Impersonate` to `Step::Narrating`. `step_label` (`src/adapters/driving/http/layout/handlers/endpoints.rs:56`) turns it into "Generating narration…". Autoplay builds its label from the same function (`busy_answer`, line 67), so its Impersonate step reads "Autoplay: cycle 1/2 Generating narration…" ([impersonate](../assets/review-2026-12-14/16-impersonate.png), [Autoplay](../assets/review-2026-12-14/17-autoplay.png)).
- **Specs that name the label (known).** `docs/specs/dashboard.md` (line 22 and the table near line 79, row "Impersonate"), `docs/specs/browser_dashboard.md:30` and `docs/specs/autoplay.md` (lines 148, 161, 209 to 213).
- **The glossary (known).** `CONTEXT.md`, **Step**, lists the Steps: writing the story memory, narrating, writing a Draft, quantifying, generating an event, making Options, and writing ahead. It has no Step for an Impersonate Input. A new Step changes that entry. Go through `/domain-modeling`.
- **(e) The Role name (known).** The LLM Messages header prints `{{ msg.agent_name }}` (`src/adapters/driving/http/templates.rs:147`, CSS `text-transform: uppercase` at `assets/styles.css:2499`). The value is the stored `agent_name`: `Role::agent_name` gives "memory" for `Role::StoryMemory` (`src/domain/model/agent.rs:45`), and `LlmMessageRowView` copies it (`src/adapters/driving/http/view_models.rs:263`). The banner and the badge say "Story memory" through `role_label` (`src/adapters/driving/http/builders/headers.rs:19`), and `LlmMessage` kind labels say it too (`src/domain/model/llm_message.rs:50`). The same stored name also feeds the record dialog title (`templates.rs:187`), an `aria-label` (`templates.rs:152`) and the provider session header (`src/adapters/driven/llm/providers/chat_completions.rs:112`). Do not change the stored value or the header. Change only the text that the player reads. `tests/http/llm_messages.rs:617` holds stored "memory" rows. See [LLM Messages](../assets/review-2026-12-14/34-llm-messages-bottom.png).
- **Build rules.** Use glossary words. If no glossary word fits the Impersonate status, stop and ask the owner. Test first: change the spec rows, then the test, then the code. Run `python build.py browser`. End with `/simple-after-plan`.

Done when:

- The status of an Impersonate Job and of its Autoplay Step names the Impersonate Input.
- The LLM Messages tab shows "Story memory" for that Role. The other Role names stay as the glossary names them.
- The specs and tests match.
- `CONTEXT.md` has the new Step, if one was added.
