# Measure what a long story log costs the server and the browser

Type: task
Status: open
Blocked by: —

## Question

How long does one load of the story log take, on the server and in the browser, when it holds 50, 200, 1,000 and 5,000 Messages? And how often does a turn load it?

## Context

- This is Q1 of [Plan: How the player reads earlier Messages of a long story](../../../issues/pending/23-story-log-earlier-messages-investigation-plan.md). The limit of 50 was set on 2026-10-20 for a poll that rendered the whole story every 2 seconds. That poll is gone (see the map's Notes).
- **How the screen updates today (known, 2026-12-15).** `assets/dashboard-screen.js` asks `GET /changes` every second. When the revision changed, it loads the shown screen parts with `GET /screen?parts=…`. The `story-log` part renders in `render_story_log_part` (`src/adapters/driving/http/screen/handlers/parts.rs`). `STORY_WINDOW_SIZE` (`src/application/games/view_query.rs`) sets how many Messages it reads.
- **Unknown.** Whether every revision change renders the story log, including the status steps of a Job ("Generating narration…", "Quantifying…").

## Method

- Seed a probe DB with one Game per size. Raise `STORY_WINDOW_SIZE` in a scratch build, not on a branch.
- Measure: the server time of `GET /screen?parts=story-log`, the size of its answer, and the browser time from the answer to the settled DOM (a Chrome DevTools performance trace). Also count the story log loads of one ordinary turn.
- Use the probe rules of the map's Notes.

Done when the answer has a table of the numbers per size, the load count of one turn, and the size above which a load gets slow enough to notice (inferred from the numbers, with its reason). Link the raw numbers as an asset of this map.
