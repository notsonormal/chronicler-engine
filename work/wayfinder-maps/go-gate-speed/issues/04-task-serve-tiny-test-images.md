# Task: serve tiny test images with the real sizes

Type: task
Status: claimed
Blocked by: 01, 12

## Question

Does it cut the browser step to serve tiny, valid images with each original's pixel size, instead of the 41 MB of real images in `data/images/`?

## Context

- Read the map's [Notes](../map.md#notes) first: branch, measuring and Answer rules.
- The plan is step 1 of go-port [ticket 36](../../go-port/issues/36-build-cut-browser-chromium-and-harness-overhead.md): a mirror of `data/images/` in `tmp/browser-images/`, made once in `tests/browser/support/global-setup.ts`, with valid solid-colour PNG and JPEG files of the same width and height. `tests/browser/support/engine.ts` links the mirror instead of `data/images`. Go still serves the files through its real `/data/images/` route.
- Ticket 36 lists the failure modes: a broken image header, and the tests that read image size or decoding (`story_log.spec.ts` near lines 864–1015, `characters.spec.ts`, `personas.spec.ts`). Do not stub images with `page.route`: it adds a round trip to Node per request and hides real serving bugs.
- Label: same coverage, unless a test checks the image bytes.

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules, including Chromium's CPU time before and after.

## Comments

- 2026-12-22 (coordinator): parked until the owner rules on Lightpanda. With the split suite of [ticket 12](12-task-try-other-browser-tools-on-real-tests.md), Chromium uses about 39 CPU-seconds of the browser step in place of 257 [K], and Lightpanda does not draw the pictures [I]. If he accepts it, close this ticket without work, unless a small trial looks worth it. If he refuses it, this ticket is open again.
