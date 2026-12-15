# Render Option text like story text, and start the Options label with a capital

Type: build
Status: resolved
Blocked by: —

## Question

Can the Options dock show the Option text with the same Markdown that the story log uses, and start its label with a capital letter?

## Context

Source: the [review report](../assets/review-2026-12-14/report.md), the small finding about Options and the Options label.

- **The dock (known, code verified 2026-12-14).** The template in `src/adapters/driving/http/templates.rs:73` (`div.options-strip`) prints `{{ option }}` inside `button.option-btn`, as plain text. The model's `*Mrs. R.*` shows its asterisks ([768 px](../assets/review-2026-12-14/50-game-768.png)).
- **The story log (known).** It renders the same mark as italics through `markdown_to_html` (`src/adapters/driving/http/utils/view_models.rs:22`), called from `src/adapters/driving/http/view_models.rs:185`. That function drops images, keeps only web links and escapes the rest.
- **The Action must stay raw (known).** `useOption` and `editOption` (`assets/dashboard-action-area.js:444` and `:453`) read `btn.textContent`, so the asterisks go into the Action. With rendered HTML, `textContent` would lose them. Keep the raw text in a `data-` attribute, or read it another way, so that the Action is the Option's raw text. Add a test that the sent Action is raw.
- **Open (inferred).** The renderer produces block tags (`<p>`). A `button` must hold inline content, so the build needs the inline form of the render, or a strip of the paragraph tags. Links must not render inside a button.
- **The label (known).** The text is "options — pick one, or type your own" (`templates.rs:73`). No CSS transform changes its case (`.options-label`, `assets/styles.css:902`). Start it with a capital: "Options — pick one, or type your own". The Options spec scenarios 24.6, 24.29 and 24.30 name the dock (`docs/specs/options.md`). No spec or test names the label text (checked 2026-12-14 with a search for "pick one"), so the build adds the label to the dock scenario that fits best.
- **Build rules.** Test first. Edit the spec of the dock. Run `python build.py browser`. End with `/simple-after-plan`.

Done when:

- An Option with `*Mrs. R.*` shows italics and no asterisks.
- Picking it or editing it sends the raw text.
- The label starts with a capital.
- The specs and tests match.

## Answer

Yes. The dock renders each Option with `markdown_to_inline_html`, which shares its sanitising events with `markdown_to_html` (the story log's renderer), so the escaping is the same. The label reads "Options — pick one, or type your own".

- **Inline render, not a paragraph strip.** Stripping the `<p>` tags alone would not do: a `button` must hold inline content, and the renderer also makes headings, lists and quotes. So the inline form keeps emphasis, strong text, strikethrough, code and the curly-quote tags, turns every block end, hard break and rule into one space, lets a link give way to its words, and leaves nothing for an image.
- **The Action stays raw.** Each Option button carries `data-raw-text`, and `useOption` and `editOption` read `btn.dataset.rawText` instead of `textContent`. `announceOptions` still reads the shown text.
- Specs and tests: Scenario 24.1 and the new 24.34 of `docs/specs/options.md`, Scenarios 26.3 and 26.7 of `docs/specs/browser_options.md`, and the unit tests of `markdown_to_inline_html` (an exception in `tests/STRATEGY.md`).
