# Look at the rendered page in the after-plan pass

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

Add a step to `/simple-after-plan` that looks at the rendered dashboard when a branch changes what the dashboard shows, so a branch reaches `main` only after someone has looked at its pages.

## Context

Found by the visual check of the integration branch at `0bb2f439` (2026-12-17, `/chronicler-ui-investigator`, shots in the git-ignored `tmp/ui-review-cpe/`). Every gate step and every review had passed.

- **Known.** The visual check found [23](23-build-one-hidden-rule.md), [24](24-build-reveal-a-new-selection.md) and [25](25-build-dialog-opens-at-its-top.md), and four small faults (a read-only Key styled as editable, a Remove button past the edge at 375 px, the raw hash of an upload as its path, cut file names). The branch had passed the full gate, a document review, two code reviews and a spec review.
- **Known: why no step caught them.** The browser tests check the page state that a spec names, and the specs say what each ticket must do, not what the person sees. The steps of `.agents/skills/simple-after-plan/SKILL.md` review text: docs, code and specs. None of them opens the page. This map's Notes name `/chronicler-ui-investigator` for "the visual check of a build", but no step or ticket ran it.
- **Owner (2026-12-17).** More browser tests have costs, so the cure is not a test per finding. Fix the cause of each fault so it cannot come back.

## Wiring

- In `.agents/skills/simple-after-plan/SKILL.md`, a review step: when the scope changes `assets/` or HTML templates, run `/chronicler-ui-investigator` over the changed screens, with the review's other subagents. Its findings are verified and fixed like theirs.
- Once per effort, not once per slice: Slice mode leaves it to the effort's last pass.

## Answer

- Step 2 of `.agents/skills/simple-after-plan/SKILL.md` runs `/chronicler-ui-investigator` in a `strong-reviewer` subagent when the scope changes `assets/` or a template under `src/adapters/driving/http/`. The brief names the changed screens, their specs and the three widths. Slice mode leaves it to the effort's last pass.
- The visual check ran again on a probe server with 23 to 25 built. The Headshot grid shows only after "Pick existing…". A Character copy into the folded Death Flag World opened that World, the copy's item was visible, and the pane and the dialog opened at their top. Of the four small faults from the first check, one is fixed and three stay, each with a reason:
  - Fixed: at 375 px the Remove button of a portrait slot went 4 px past the slot's edge. The slot's title row and its buttons now wrap (`assets/worlds.css`). At 1280 px they stay on one row.
  - The read-only Key field looks like the editable Name field, and the Name hint about the key shows on edit. This is a style choice of the shared card form, not a defect of this map. I don't know which look the owner wants.
  - A portrait slot shows the raw `/images/<hash>` path of an upload, and the picker cuts long file names. Both show what is stored. A readable name for an upload would need a new stored field.

## Done when

1. The skill has the step, and `python build.py clippy` passes (Vale checks the skill text).
2. The visual check runs again on this branch after 23 to 25, and its findings are fixed or listed with a reason.
