# Fix removed `#screen-error` selector in `chronicler-ui-investigator` skill

Type: build (AFK)
Status: open
Blocked by: —

## Question

Should `.agents/skills/chronicler-ui-investigator/SKILL.md` replace the removed `#screen-error` selector with the live dashboard error surfaces?

## Context

Source: `/retro` 2026-12-21 of the `new-worlds` integration after-plan pass (`9c2dc486-dfcb-40e0-8c44-da98a8340bdf`, UI investigator `4b88b599-ceda-48cc-84c6-16c02adbc46a`).

- **known** `.agents/skills/chronicler-ui-investigator/SKILL.md:49` and `:107` say `#screen-error` shows the failure of the last screen ask or load.
- **known** `grep -rn "screen-error" .agents/ src/ assets/ docs/` matches only those two lines in `SKILL.md`.
- **known** Live screen-load and dashboard error surfaces are `#notice` (`assets/dashboard-errors.js:203-232`, written by `reportScreenError` at `assets/dashboard-screen.js:284-308`), `#failure-banner` (`assets/index.html:126-132`), and `#status-error-announcer` (`assets/index.html:361`).

## Done when

1. `.agents/skills/chronicler-ui-investigator/SKILL.md:49` and `:107` name the live screen error surfaces instead of `#screen-error`.
2. `grep -rn "screen-error" .agents/ src/ assets/ docs/` returns no matches.
3. Document review and `python build.py validate-docs` pass.
